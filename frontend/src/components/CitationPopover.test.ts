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

    expect(document.body.textContent).toContain('One sentence first.')
    const mark = document.body.querySelector('mark')
    expect(mark?.textContent).toBe(citation.quote)

    wrapper.unmount()
  })

  it('gives the passage its own scrollable region below the metadata', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const region = document.body.querySelector('[data-testid="citation-passage"]')
    const card = document.body.querySelector('[data-slot="popover-content"]')
    expect(region).toBeTruthy()
    expect(region!.className).toContain('overflow-y-auto')
    expect(region!.className).toContain('max-h-[')
    expect(region!.className).toContain('min-h-0')
    expect(card!.className).toContain('max-h-(--reka-popover-content-available-height)')
    expect(card!.className).toContain('overflow-hidden')
    expect(card!.textContent).toContain('River Notes')
    expect(card!.textContent).toContain('Public Domain Shelf')
    wrapper.unmount()
  })

  it('is frosted glass and twenty per cent wider', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-slot="popover-content"]')
    expect(card!.className).toContain('bg-popover/85')
    expect(card!.className).toContain('backdrop-blur-2xl')
    expect(card!.className).toContain('w-[28.8rem]')
    wrapper.unmount()
  })

  it('keeps the cited passage opaque and full width', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const region = document.body.querySelector('[data-testid="citation-passage"]')
    expect(region!.className).toContain('bg-popover')
    expect(region!.className.split(/\s+/)).not.toContain('bg-popover/85')
    expect(region!.className).not.toContain('backdrop-blur')
    expect(region!.className).toContain('-mx-4')
    wrapper.unmount()
  })

  it('drops the section path, the summary and the Reproducing line from its header', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: {
        citation: {
          ...citation,
          kind: 'book',
          summary: 'An abstract the popover used to print.',
          reproduced_work: 'Some Reproduced Book',
          reproduced_authors: ['Someone Else'],
          locator: { document_id: 42, section_path: ['Part I', 'Chapter 2'], char_start: 10, char_end: 60 },
        },
        label: '[5]',
      },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-slot="popover-content"]')
    expect(card!.textContent).not.toContain('Part I')
    expect(card!.textContent).not.toContain('Chapter 2')
    expect(card!.textContent).not.toContain('An abstract the popover used to print.')
    expect(card!.textContent).not.toContain('Reproducing')
    expect(card!.textContent).not.toContain('Some Reproduced Book')
    wrapper.unmount()
  })

  it('renders the shared item header above the passage, with nothing below it', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation: { ...citation, claim: 'The state is the product of society.' }, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-slot="popover-content"]')!
    const header = card.querySelector('[data-testid="item-header"]')
    const passage = card.querySelector('[data-testid="citation-passage"]')
    expect(header).toBeTruthy()
    expect(passage).toBeTruthy()
    expect(header!.compareDocumentPosition(passage!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(header!.textContent).toContain('River Notes')
    expect(header!.textContent).toContain('Cited for')
    expect(card.lastElementChild?.getAttribute('data-testid')).toBe('citation-passage')
    wrapper.unmount()
  })

  it('offers Show in Context, Show Full Screen, Show Original and Download Book in that order', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: {
        citation: {
          ...citation,
          kind: 'book',
          source_link: 'https://example.test/river.epub',
          source_url: 'https://example.test/river',
        },
        label: '[5]',
      },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const actions = [...document.body.querySelectorAll('[data-testid="citation-actions"] button, [data-testid="citation-actions"] a')]
    expect(actions.map((button) => button.getAttribute('aria-label'))).toEqual([
      'Show in context',
      'Show full screen',
      'Open the original page',
      'Download the book',
    ])
    wrapper.unmount()
  })

  it('resizes the passage window from a drag line on its bottom edge', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const handle = document.body.querySelector('[data-testid="citation-passage-grip"]')
    expect(handle).toBeTruthy()
    expect(handle!.getAttribute('role')).toBe('separator')
    const before = handle!.getAttribute('aria-valuenow')
    handle!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }))
    await flushPromises()
    expect(handle!.getAttribute('aria-valuenow')).not.toBe(before)
    wrapper.unmount()
  })

  it('closes once Show in Context or Show Full Screen opens something else', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const context = [...document.body.querySelectorAll('[data-testid="citation-actions"] button')]
      .find((button) => button.getAttribute('aria-label') === 'Show in context')
    context!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('open')).toHaveLength(1)
    expect(document.body.querySelector('[data-slot="popover-content"]')).toBeNull()
    wrapper.unmount()

    const second = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await second.get('button').trigger('click')
    await flushPromises()
    const full = [...document.body.querySelectorAll('[data-testid="citation-actions"] button')]
      .find((button) => button.getAttribute('aria-label') === 'Show full screen')
    full!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(second.emitted('fullscreen')).toHaveLength(1)
    expect(document.body.querySelector('[data-slot="popover-content"]')).toBeNull()
    second.unmount()
  })

  it('renders the claim and the publication line, and no chapter path', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: {
        citation: {
          ...citation,
          kind: 'book',
          claim: 'The state is the product of society.',
          locator: { document_id: 42, section_path: ['Part I', 'Chapter 2'], char_start: 10, char_end: 60 },
        },
        label: '[5]',
      },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-slot="popover-content"]')
    expect(card!.textContent).not.toContain('Part I')
    expect(card!.textContent).not.toContain('Chapter 2')
    const claim = document.body.querySelector('[data-testid="citation-claim"]')
    expect(claim?.textContent).toContain('The state is the product of society.')
    expect(card!.textContent).toContain('Public Domain Shelf')
    expect(card!.textContent).toContain('Book')
    expect(card!.textContent).not.toContain(' · book')
    wrapper.unmount()
  })

  it('falls back to surrounding text when the quote is not found verbatim', async () => {
    setToken('dev')
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
      document_id: 42,
      section: null,
      offset: 0,
      text: 'Unrelated opening sentence. Then something else entirely.',
      truncated: false,
      deep_link: '',
    }), { status: 200, headers: { 'Content-Type': 'application/json' } })))
    const wrapper = mount(CitationPopover, {
      props: { citation: { ...citation, quote: 'words that do not appear' }, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const region = document.body.querySelector('[data-testid="citation-passage"]')
    expect(region).toBeTruthy()
    expect(region!.textContent).toContain('Unrelated opening sentence.')
    wrapper.unmount()
  })

  it('renders separate paragraphs and splits a highlight across a paragraph break', async () => {
    setToken('dev')
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
      document_id: 42,
      section: null,
      offset: 0,
      text: 'First paragraph ends here. Second paragraph starts here and continues.',
      paragraph_starts: [0, 27],
      truncated: false,
      deep_link: '',
    }), { status: 200, headers: { 'Content-Type': 'application/json' } })))
    const wrapper = mount(CitationPopover, {
      props: {
        citation: { ...citation, quote: 'here. Second' },
        label: '[5]',
      },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const region = document.body.querySelector('[data-testid="citation-passage"]')
    const blocks = region?.querySelectorAll('blockquote p') ?? []
    expect(blocks.length).toBe(2)
    const marks = region?.querySelectorAll('mark') ?? []
    expect(marks.length).toBe(2)
    expect(marks[0]!.textContent).toBe('here. ')
    expect(marks[1]!.textContent).toBe('Second')
    wrapper.unmount()
  })
})
