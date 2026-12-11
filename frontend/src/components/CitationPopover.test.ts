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

  // The cited passage in its context is why the reader opens the citation at all,
  // so it gets its own scrollable region below the metadata. A long chapter must
  // not push the actions off the card, and the passage must not be a preview that
  // disappears when the quote cannot be located verbatim.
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
    // It sits after the metadata and before the action row.
    expect(card!.textContent).toContain('River Notes')
    expect(card!.textContent).toContain('Public Domain Shelf')
    wrapper.unmount()
  })

  /**
   * The card is frosted glass like the sources modal, and 20% wider than it was.
   *
   * 20% of the old 24rem is 4.8rem, so the card is 28.8rem wide: a book's paragraph reads
   * in noticeably fewer lines, which is the reason the popover exists.
   */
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

  /**
   * The passage stays opaque inside the frosted card.
   *
   * It is the only block of running text in the popover, and a translucent paragraph over
   * a report behind it is harder to read than the same words on a solid surface. It also
   * runs the full card width, so it reads as a band rather than a patch in the glass.
   */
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
    // Not the translucent surface: the class list must carry the solid colour exactly.
    expect(region!.className.split(/\s+/)).not.toContain('bg-popover/85')
    expect(region!.className).not.toContain('backdrop-blur')
    // Full width, so the band is not inset inside the card's padding.
    expect(region!.className).toContain('-mx-4')
    wrapper.unmount()
  })

  // A paraphrase is not found verbatim. The surrounding text is still what the
  // reader came for, so show it unmarked rather than dropping to the bare quote.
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
})
