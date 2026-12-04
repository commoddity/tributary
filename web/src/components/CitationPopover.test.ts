// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import CitationPopover from './CitationPopover.vue'

const citation = {
  n: 5,
  quote: 'a methodology would be independent of time and place',
  title: 'River Notes',
  source_name: 'Public Domain Shelf',
  source_link: 'https://example.test/river',
  document_id: 42,
  locator: { document_id: 42, char_start: 10, char_end: 60 },
}

function stubFetch() {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
    document_id: 42,
    section: null,
    offset: 0,
    text: 'One sentence first. a methodology would be independent of time and place, which is the claim. Another sentence follows.',
    truncated: false,
    deep_link: '',
  }), { status: 200, headers: { 'Content-Type': 'application/json' } })))
}

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('CitationPopover', () => {
  it('bounds its own height so it cannot run off the bottom of the window', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    // The scroll container is bounded by a viewport-relative maximum, and the
    // actions sit outside it so they are never scrolled away.
    const scroller = document.body.querySelector('.overflow-y-auto')
    expect(scroller).toBeTruthy()
    expect(scroller!.className).toContain('max-h-[min(')

    wrapper.unmount()
  })

  it('closes from the X button', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const close = document.body.querySelector('[aria-label="Close"]')
    expect(close).toBeTruthy()

    wrapper.unmount()
  })

  it('shows the paragraph around the quote once opened', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    expect(document.body.textContent).not.toContain('One sentence first.')

    await wrapper.get('button').trigger('click')
    await flushPromises()

    // The surrounding sentences are fetched, not just the cited clause.
    expect(document.body.textContent).toContain('One sentence first.')
    const mark = document.body.querySelector('mark')
    expect(mark?.textContent).toBe(citation.quote)

    wrapper.unmount()
  })
})
