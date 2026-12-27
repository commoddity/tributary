// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import { readerFullscreenOpen } from '@/composables/useReaderTab'
import { useSourcePane } from '@/composables/useSourcePane'
import ReaderFullscreen from './ReaderFullscreen.vue'

const documentJson = {
  id: 42,
  title: 'River Notes',
  kind: 'book',
  authors: ['A. Example'],
  source: { id: 'pg-1', name: 'Public Domain Shelf' },
  published_at: '1912-01-01T00:00:00Z',
  language: 'en',
  canonical_url: 'https://example.com/river',
  media_url: '',
  sections: [
    { ordinal: 0, path: ['Part I', 'Chapter 1'], title: 'Chapter 1' },
    { ordinal: 1, path: ['Part I', 'Chapter 2'], title: 'Chapter 2' },
  ],
}

const contentJson = {
  document_id: 42,
  section: ['Part I', 'Chapter 1'],
  offset: 0,
  text: 'First paragraph.\n\nSecond paragraph.',
  paragraph_starts: [0, 18],
  truncated: false,
}

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

function stubFetch() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      const target = String(url)
      if (target.includes('/content')) return jsonResponse(contentJson)
      if (target.includes('/v1/favourites')) return jsonResponse({ documents: [], total: 0, page: 1, per_page: 32 })
      return jsonResponse(documentJson)
    }),
  )
}

function open() {
  useSourcePane().open('/read/42?chunk_id=9&section=Part+I&section=Chapter+1')
  readerFullscreenOpen.value = true
}

function dialog(): HTMLElement | null {
  return document.body.querySelector('[data-testid="reader-fullscreen-dialog"]')
}

beforeEach(() => {
  setToken('dev')
  stubFetch()
  readerFullscreenOpen.value = false
  useSourcePane().close()
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
  readerFullscreenOpen.value = false
})

describe('ReaderFullscreen', () => {
  it('is a chat-width rounded panel over the blurred app, with no Read/Close row', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()

    const panel = dialog() as HTMLElement
    expect(panel).not.toBeNull()
    expect(panel.className).toContain('max-w-3xl')
    expect(panel.className).toContain('rounded-xl')
    expect(panel.className).toContain('border')
    expect(panel.className).toContain('h-[calc(100dvh-2rem)]')
    expect(panel.className).not.toContain('w-screen')
    expect(panel.className).not.toContain('rounded-none')

    const overlay = document.body.querySelector('[data-slot="dialog-overlay"]') as HTMLElement
    expect(overlay.className).toContain('backdrop-blur')

    expect(panel.textContent).toContain('River Notes')
    const row = [...panel.querySelectorAll('p')].find((p) => p.textContent?.trim() === 'Read')
    expect(row).toBeUndefined()
    wrapper.unmount()
  })

  it('shows the favourite beside the type badge and Show Original in the actions', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()

    const panel = dialog() as HTMLElement
    const titleRow = panel.querySelector('[data-header-row="title"]') as HTMLElement
    expect(titleRow.querySelector('[data-testid="item-header-favourite"]')).not.toBeNull()
    expect(titleRow.querySelector('[data-testid="item-header-kind"]')).not.toBeNull()
    const original = panel.querySelector('[data-testid="reader-original"]') as HTMLElement
    expect(original.textContent?.trim()).toBe('Show Original')
    expect(original.querySelector('svg')).not.toBeNull()
    wrapper.unmount()
  })

  it('opens with a READER strip in the display face', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()
    const strip = dialog()?.querySelector('[data-testid="reader-strip"]')
    expect(strip?.textContent?.trim()).toBe('Reader')
    expect(strip?.className).toContain('font-display')
    expect(strip?.className).toContain('uppercase')
    wrapper.unmount()
  })

  it('centres the close control in the strip, not floating at the panel edge', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()

    const panel = dialog() as HTMLElement
    const strip = panel.querySelector('[data-testid="reader-strip"]')
    const close = panel.querySelector('[data-testid="reader-fullscreen-close"]') as HTMLElement
    expect(strip).not.toBeNull()
    expect(close).not.toBeNull()
    expect(strip!.parentElement?.contains(close)).toBe(true)
    expect(close.className).toContain('size-6')
    expect(panel.querySelector('[data-slot="dialog-close"]')).toBeNull()
    wrapper.unmount()
  })

  it('closes the side panel as soon as it opens', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()
    expect(useSourcePane().location.value).toBeNull()
    expect(dialog()).not.toBeNull()
    wrapper.unmount()
  })

  it('closes from its X and from Escape', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()

    const close = document.body.querySelector('[data-testid="reader-fullscreen-close"]') as HTMLElement
    expect(close).toBeTruthy()
    close.click()
    await flushPromises()
    expect(dialog()).toBeNull()

    open()
    await flushPromises()
    expect(dialog()).not.toBeNull()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(dialog()).toBeNull()
    wrapper.unmount()
  })

  it('renders the shared item header and the chapter selector inside the panel', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()

    const panel = dialog() as HTMLElement
    expect(panel.querySelector('[data-testid="item-header"]')).toBeTruthy()
    expect(panel.querySelector('[data-testid="reader-chapter-nav"]')).toBeTruthy()
    const body = panel.querySelector('[data-testid="reader-fullscreen-body"]') as HTMLElement
    expect(body.className).not.toContain('overflow-y-auto')
    wrapper.unmount()
  })

  it('wraps passage text inside the full screen panel without a horizontal scroll', async () => {
    const wrapper = mount(ReaderFullscreen, { attachTo: document.body })
    open()
    await flushPromises()
    const panel = dialog() as HTMLElement
    expect(panel.className).toContain('overflow-hidden')
    const body = panel.querySelector('[data-testid="reader-fullscreen-body"]') as HTMLElement
    expect(body.className).toContain('min-w-0')
    expect(body.className).toContain('max-w-full')
    expect(body.className).toContain('overflow-x-hidden')
    const passage = panel.querySelector('[data-testid="reader-passage"]') as HTMLElement
    expect(passage.className).toContain('break-words')
    wrapper.unmount()
  })
})
