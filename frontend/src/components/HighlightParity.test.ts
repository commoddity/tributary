// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import CitationPopover from './CitationPopover.vue'
import ReaderPanel from './ReaderPanel.vue'

const TEXT = 'Opening alpha. Target sentence here. Middle beta. Target sentence here. Closing gamma.'
const PAGE_OFFSET = 100
const FIRST = TEXT.indexOf('Target sentence here.')
const SECOND = TEXT.indexOf('Target sentence here.', FIRST + 1)
const QUOTE = 'Target sentence here.'
const CHAR_START = PAGE_OFFSET + SECOND
const CHAR_END = CHAR_START + QUOTE.length

const citation = {
  n: 1,
  chunk_id: 9,
  quote: QUOTE,
  title: 'River Notes',
  document_id: 42,
  locator: {
    document_id: 42,
    section_path: ['Part I'],
    char_start: CHAR_START,
    char_end: CHAR_END,
  },
}

function afterMarkText(container: Element): string {
  const mark = container.querySelector('mark')
  if (!mark) return ''
  const walker = document.createTreeWalker(container, NodeFilter.SHOW_TEXT)
  let text = ''
  let node = walker.nextNode()
  while (node) {
    if (node.parentElement === mark) return text
    text += node.textContent ?? ''
    node = walker.nextNode()
  }
  return text
}

function stubDocumentFetch() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      const target = String(url)
      const parsed = new URL(target, 'http://local')
      if (parsed.pathname.endsWith('/content')) {
        return new Response(
          JSON.stringify({
            document_id: 42,
            section: ['Part I'],
            offset: PAGE_OFFSET,
            text: TEXT,
            truncated: false,
            deep_link: '',
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response(
        JSON.stringify({
          id: 42,
          title: 'River Notes',
          kind: 'book',
          authors: ['A. Example'],
          source: { id: 'pg-1', name: 'Public Domain Shelf' },
          language: 'en',
          canonical_url: 'https://example.com/river',
          media_url: '',
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }),
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('citation highlight parity', () => {
  it('highlights the same stored span in the popover and the reader', async () => {
    setToken('dev')
    stubDocumentFetch()

    const popover = mount(CitationPopover, {
      props: { citation, label: '[1]' },
      attachTo: document.body,
    })
    await popover.get('button').trigger('click')
    await flushPromises()
    const popoverRegion = document.body.querySelector('[data-testid="citation-passage"]')
    expect(popoverRegion).not.toBeNull()

    const reader = mount(ReaderPanel, {
      props: {
        documentId: 42,
        chunkId: 9,
        sectionPath: ['Part I'],
        charStart: CHAR_START,
        charEnd: CHAR_END,
        quote: QUOTE,
      },
    })
    await flushPromises()
    const readerRegion = reader.get('[data-testid="reader-passage"]').element

    const popoverMarks = popoverRegion!.querySelectorAll('mark')
    const readerMarks = readerRegion.querySelectorAll('mark')
    expect(popoverMarks).toHaveLength(1)
    expect(readerMarks).toHaveLength(1)
    expect(popoverMarks[0]!.textContent).toBe(QUOTE)
    expect(readerMarks[0]!.textContent).toBe(QUOTE)

    const popoverBefore = afterMarkText(popoverRegion!)
    const readerBefore = afterMarkText(readerRegion)
    expect(popoverBefore.endsWith('Middle beta. ')).toBe(true)
    expect(readerBefore.endsWith('Middle beta. ')).toBe(true)
    expect(readerBefore).toContain('Target sentence here.')
    expect(popoverBefore).toContain('Opening alpha.')

    popover.unmount()
    reader.unmount()
  })
})
