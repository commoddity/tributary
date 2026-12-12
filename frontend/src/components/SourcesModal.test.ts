// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import SourcesModal from './SourcesModal.vue'

const citations = [
  {
    n: 1,
    quote: 'a span',
    title: 'River Notes',
    source_name: 'Public Domain Shelf',
    authors: ['A. Writer'],
    published_at: '1912-01-01T00:00:00Z',
  },
  {
    n: 2,
    quote: 'another span',
    title: 'Second Book',
    source_name: 'Another Shelf',
  },
]

/**
 * mountModal mounts it attached to the body: the dialog renders through a portal, so
 * every query goes through `document`, not the wrapper's own tree.
 */
async function mountModal(open: boolean, props: Record<string, unknown> = {}) {
  const wrapper = mount(SourcesModal, {
    props: { citations, open, ...props },
    attachTo: document.body,
  })
  // The portal mounts on a tick, so a synchronous query sees nothing.
  await flushPromises()
  return wrapper
}

function modal(): HTMLElement | null {
  return document.body.querySelector('[data-testid="sources-modal"]')
}

/**
 * Each test's dialog is teleported into `document.body`, and a node left behind by an
 * earlier test still matches `querySelector` first — which made a test that passes alone
 * fail in the suite. Clearing the body between tests keeps every query pointing at the
 * dialog the test itself opened.
 */
afterEach(() => {
  document.body.innerHTML = ''
})

function overlay(): HTMLElement | null {
  return document.body.querySelector('[data-testid="sources-modal-overlay"]')
}

describe('SourcesModal', () => {
  it('lists the works when open and nothing when closed', async () => {
    const closed = await mountModal(false)
    expect(modal()).toBeNull()
    closed.unmount()

    const wrapper = await mountModal(true)
    expect(modal()?.textContent).toContain('River Notes')
    expect(modal()?.textContent).toContain('Second Book')
    wrapper.unmount()
  })

  // A book cited from three passages is one entry with three numbers: the reader wants
  // the book once and the places in it.
  it('lists a work once and shows every number that cites it', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'first', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
        { n: 2, quote: 'second', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
        { n: 3, quote: 'third', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
      ],
    })
    expect(document.body.querySelectorAll('[data-testid="source-work"]')).toHaveLength(1)
    const numbers = [...document.body.querySelectorAll('[data-testid="source-work-numbers"] button')]
    expect(numbers.map((button) => button.textContent?.trim())).toEqual(['[1]', '[2]', '[3]'])
    wrapper.unmount()
  })

  it('says how many works it is listing', async () => {
    const two = await mountModal(true)
    expect(modal()?.textContent).toContain('2 works')
    two.unmount()

    const one = await mountModal(true, { citations: [citations[0]] })
    expect(modal()?.textContent).toContain('1 work')
    one.unmount()
  })

  /**
   * The overlay is the centring container.
   *
   * The previous version relied on `top-1/2 left-1/2 -translate-*` on the card, which
   * left it sitting with its top-left corner at the middle of the screen when the
   * translate did not apply. Centring through the overlay's grid cannot fail that way.
   */
  it('centres the card through the overlay', async () => {
    const wrapper = await mountModal(true)
    expect(overlay()?.className).toContain('place-items-center')
    expect(overlay()?.className).toContain('inset-0')
    // The card itself must not carry the translate utilities that broke it.
    expect(modal()?.className).not.toContain('-translate-x-1/2')
    wrapper.unmount()
  })

  /**
   * Only the list scrolls, inside the card's height.
   *
   * A grid row sized to its content let a twenty-five-work list push the card past the
   * viewport, so the last entries were cut off with no scrollbar to reach them.
   */
  it('scrolls the list inside the card instead of overflowing it', async () => {
    const wrapper = await mountModal(true)
    // The card is bounded and a column, so a child can be told to scroll.
    expect(modal()?.className).toContain('max-h-[85vh]')
    expect(modal()?.className).toContain('flex-col')

    const list = document.body.querySelector<HTMLElement>('[data-testid="sources-modal-list"]')
    expect(list?.className).toContain('overflow-y-auto')
    // min-h-0 is what makes it work: without it the flex child grows to its content.
    expect(list?.className).toContain('min-h-0')
    wrapper.unmount()
  })

  it('is wide and reads as frosted glass', async () => {
    const wrapper = await mountModal(true)
    // Wide: most of the viewport, up to a readable measure.
    expect(modal()?.className).toContain('w-[min(90vw,64rem)]')
    // Frosted: a translucent surface plus a blur behind it.
    expect(modal()?.className).toContain('bg-popover/85')
    expect(modal()?.className).toContain('backdrop-blur-2xl')
    wrapper.unmount()
  })

  /**
   * A number opens the citation popover over the list; only "Show in context" leaves.
   *
   * Clicking a number used to close the modal and open the reading panel, which made
   * checking a source a round trip: the reader is usually deciding whether a work is
   * worth following, and a preview over the list answers that without losing their place.
   */
  it('opens a citation popover over the list without closing', async () => {
    const wrapper = await mountModal(true)
    const number = [...document.body.querySelectorAll<HTMLButtonElement>('[data-testid="source-work-numbers"] button')]
      .find((button) => button.textContent?.trim() === '[2]')
    number?.click()
    await flushPromises()

    // The popover is in the modal's subtree, so the dialog's focus trap and its
    // aria-hidden treatment of everything outside cannot fight it.
    const popover = document.body.querySelector('[data-slot="popover-content"]')
    expect(popover).not.toBeNull()
    expect(modal()?.contains(popover as Node)).toBe(true)
    expect(popover?.textContent).toContain('Second Book')

    // The modal is still open, and no passage has been opened.
    expect(wrapper.emitted('update:open')).toBeUndefined()
    expect(wrapper.emitted('open-source')).toBeUndefined()
    wrapper.unmount()
  })

  it('leaves for the reading panel only from Show in context', async () => {
    const wrapper = await mountModal(true)
    const number = [...document.body.querySelectorAll<HTMLButtonElement>('[data-testid="source-work-numbers"] button')]
      .find((button) => button.textContent?.trim() === '[2]')
    number?.click()
    await flushPromises()

    const expand = document.body.querySelector<HTMLButtonElement>(
      '[data-slot="popover-content"] button[aria-label="Show in context"]',
    )
    expect(expand).not.toBeNull()
    expand?.click()
    await flushPromises()

    expect(wrapper.emitted('open-source')?.[0]?.[0]).toMatchObject({ n: 2, title: 'Second Book' })
    // The reading panel opens beside the transcript, so a dialog left on top would
    // cover what the click asked to see.
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    wrapper.unmount()
  })

  it('closes from its own close control', async () => {
    const wrapper = await mountModal(true)
    const close = document.body.querySelector<HTMLButtonElement>('[data-testid="sources-modal-close"]')
    expect(close).not.toBeNull()
    close?.click()
    await flushPromises()
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    wrapper.unmount()
  })
})
