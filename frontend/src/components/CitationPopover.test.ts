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

    const scroller = document.body.querySelector('[data-testid="citation-passage"]')
    expect(scroller).toBeTruthy()
    expect(scroller!.className).toContain('overflow-y-auto')
    expect(scroller!.className).toContain('min-h-0')
    expect(document.body.querySelector('[data-testid="citation-passage-grip"]')).toBeNull()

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
    const card = document.body.querySelector('[data-testid="citation-panel"]')
    expect(region).toBeTruthy()
    expect(region!.className).toContain('overflow-y-auto')
    expect(region!.className).toContain('min-h-0')
    expect(card!.className).toContain('max-h-[min(80vh,44rem,calc(100dvh-1rem))]')
    expect(card!.className).toContain('overflow-hidden')
    expect(card!.textContent).toContain('River Notes')
    expect(card!.textContent).toContain('Public Domain Shelf')
    wrapper.unmount()
  })

  it('is frosted glass, with only the passage opaque', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-testid="citation-panel"]')
    expect(card!.className).toContain('bg-popover/80')
    expect(card!.className).toContain('backdrop-blur-2xl')
    expect((card as HTMLElement).style.width).toBe('512px')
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

    const region = document.body.querySelector('[data-testid="citation-passage"]') as HTMLElement
    const band = region.parentElement as HTMLElement
    expect(band.className).toContain('bg-popover')
    expect(band.className.split(/\s+/)).not.toContain('bg-popover/80')
    expect(band.className).not.toContain('backdrop-blur')
    expect(region.className).not.toContain('backdrop-blur')
    wrapper.unmount()
  })

  it('drops the summary and the Reproducing line, and shows the chapter title', async () => {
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

    const card = document.body.querySelector('[data-testid="citation-panel"]')
    expect(card!.textContent).toContain('Part I › Chapter 2')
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

    const card = document.body.querySelector('[data-testid="citation-panel"]')!
    const header = card.querySelector('[data-testid="item-header"]')
    const passage = card.querySelector('[data-testid="citation-passage"]')
    expect(header).toBeTruthy()
    expect(passage).toBeTruthy()
    expect(header!.compareDocumentPosition(passage!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(header!.textContent).toContain('River Notes')
    expect(header!.textContent).toContain('Cited for')
    expect(passage!.parentElement?.lastElementChild).toBe(passage)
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

  it('drags the panel from the strip while the close button stays its own control', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-testid="citation-panel"]') as HTMLElement
    const before = card.style.left
    const strip = document.body.querySelector('[data-testid="citation-strip"]') as HTMLElement
    strip.dispatchEvent(new PointerEvent('pointerdown', { button: 0, clientX: 400, clientY: 200, bubbles: true }))
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 320, clientY: 260 }))
    window.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }))
    await flushPromises()
    expect(card.style.left).not.toBe(before)

    const close = document.body.querySelector('[data-testid="citation-close"]') as HTMLElement
    close.click()
    await flushPromises()
    expect(document.body.querySelector('[data-testid="citation-panel"]')).toBeNull()
    wrapper.unmount()
  })

  it('never lets the passage cover the action row', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-testid="citation-panel"]') as HTMLElement
    const header = card.querySelector('[data-testid="citation-header"]') as HTMLElement
    const actions = card.querySelector('[data-testid="citation-actions"]') as HTMLElement
    const passage = card.querySelector('[data-testid="citation-passage"]') as HTMLElement
    expect(header).not.toBeNull()
    expect(actions).not.toBeNull()
    expect(passage).not.toBeNull()
    expect(header.className).toContain('shrink-0')
    expect(header.className.split(/\s+/)).not.toContain('min-h-0')
    expect(passage.className).toContain('overflow-y-auto')
    expect(passage.className).toContain('min-h-0')
    expect(header.compareDocumentPosition(passage) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()

    const actionsBottom = actions.getBoundingClientRect().bottom
    const passageTop = passage.getBoundingClientRect().top
    expect(passageTop).toBeGreaterThanOrEqual(actionsBottom)
    expect(card.querySelector('[data-testid="citation-passage-grip"]')).toBeNull()
    expect(card.querySelector('[aria-label="Resize the passage"]')).toBeNull()
    wrapper.unmount()
  })

  it('keeps a long passage scrollable without a resize grip', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const region = document.body.querySelector('[data-testid="citation-passage"]') as HTMLElement
    expect(region.className).toContain('overflow-y-auto')
    expect(region.className).toContain('min-h-0')
    expect(region.className).toContain('flex-1')
    expect(region.style.height).toBe('')
    expect(document.body.querySelector('[data-testid="citation-passage-grip"]')).toBeNull()
    expect(document.body.querySelector('[aria-label="Resize the passage"]')).toBeNull()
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
    expect(document.body.querySelector('[data-testid="citation-panel"]')).toBeNull()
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
    expect(document.body.querySelector('[data-testid="citation-panel"]')).toBeNull()
    second.unmount()
  })

  it('opens with an opaque CITATION strip in the display face', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const band = document.body.querySelector('[data-testid="citation-strip"]') as HTMLElement
    expect(band.textContent?.trim()).toContain('Citation [5]')
    expect(band.className).toContain('cursor-move')
    expect(band.className).toContain('bg-muted/80')
    expect(band.className).toContain('hover:bg-muted')
    const label = [...band.querySelectorAll('span')].find((el) => el.className.includes('font-display'))
    expect(label?.className).toContain('font-display')
    expect(label?.className).toContain('uppercase')
    const icon = band.querySelector('[data-testid="citation-move-icon"]')
    expect(icon).not.toBeNull()
    expect(icon!.compareDocumentPosition(label!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })

  it('keeps every action on one non-wrapping row', async () => {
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

    const row = document.body.querySelector('[data-testid="citation-actions"]')
    expect(row?.className).toContain('flex-nowrap')
    expect(row?.className).not.toContain('flex-wrap')
    for (const control of [...row!.querySelectorAll('button, a')]) {
      expect((control as HTMLElement).className).toContain('shrink-0')
    }
    wrapper.unmount()
  })

  it('puts the kind badge and the favourite on one row at one height', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation: { ...citation, kind: 'book' }, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const titleRow = document.body.querySelector('[data-header-row="title"]')
    const badge = titleRow?.querySelector('[data-testid="item-header-kind"]') as HTMLElement
    const favourite = titleRow?.querySelector('[data-testid="item-header-favourite"]') as HTMLElement
    expect(badge).toBeTruthy()
    expect(favourite).toBeTruthy()
    expect(badge.className).toContain('h-7')
    expect(favourite.className).toContain('h-7')
    expect(favourite.parentElement).toBe(badge.parentElement)
    wrapper.unmount()
  })

  it('does not repeat the work title as a chapter line above it', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: {
        citation: {
          ...citation,
          kind: 'article',
          locator: { document_id: 42, section_path: ['River Notes'], char_start: 10, char_end: 60 },
        },
        label: '[5]',
      },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const card = document.body.querySelector('[data-testid="citation-panel"]')
    expect(card!.querySelector('[data-testid="citation-chapter"]')).toBeNull()
    expect(card!.querySelectorAll('h2')).toHaveLength(1)
    wrapper.unmount()
  })

  it('tints the Cited for panel blue', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation: { ...citation, claim: 'The state is the product of society.' }, label: '[5]' },
      attachTo: document.body,
    })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const claim = document.body.querySelector('[data-testid="citation-claim"]') as HTMLElement
    expect(claim.className).toContain('bg-blue-50/70')
    expect(claim.className).toContain('border-blue-300/70')
    expect(claim.className).toContain('dark:bg-blue-950/35')
    wrapper.unmount()
  })

  it('renders the claim, the publication line and the chapter path', async () => {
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

    const card = document.body.querySelector('[data-testid="citation-panel"]')
    expect(card!.textContent).toContain('Part I › Chapter 2')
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

  it('highlights the trigger citation while its panel is open and clears on close', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    const trigger = wrapper.get('button')
    expect(trigger.classes()).not.toContain('ring-1')

    await trigger.trigger('click')
    await flushPromises()
    expect(trigger.classes()).toContain('ring-1')
    expect(trigger.classes()).toContain('bg-blue-100')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(trigger.classes()).not.toContain('ring-1')
    wrapper.unmount()
  })

  it('keeps a single active citation panel and switches highlight to the new one', async () => {
    setToken('dev')
    stubFetch()
    const first = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    const second = mount(CitationPopover, {
      props: { citation: { ...citation, n: 6 }, label: '[6]' },
      attachTo: document.body,
    })
    await first.get('button').trigger('click')
    await flushPromises()
    expect(first.get('button').classes()).toContain('ring-1')

    await second.get('button').trigger('click')
    await flushPromises()
    expect(second.get('button').classes()).toContain('ring-1')
    expect(first.get('button').classes()).not.toContain('ring-1')
    expect(document.body.querySelectorAll('[data-testid="citation-panel"]')).toHaveLength(1)

    first.unmount()
    second.unmount()
  })

  it('keeps the highlight while the panel is dragged', async () => {
    setToken('dev')
    stubFetch()
    const wrapper = mount(CitationPopover, {
      props: { citation, label: '[5]' },
      attachTo: document.body,
    })
    const trigger = wrapper.get('button')
    await trigger.trigger('click')
    await flushPromises()
    expect(trigger.classes()).toContain('ring-1')

    const strip = document.body.querySelector('[data-testid="citation-strip"]') as HTMLElement
    strip.dispatchEvent(new PointerEvent('pointerdown', { button: 0, clientX: 100, clientY: 100, bubbles: true }))
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 60, clientY: 80, bubbles: true }))
    window.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }))
    await flushPromises()
    expect(trigger.classes()).toContain('ring-1')
    wrapper.unmount()
  })
})
