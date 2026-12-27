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

  it('centres the card through the overlay', async () => {
    const wrapper = await mountModal(true)
    expect(overlay()?.className).toContain('place-items-center')
    expect(overlay()?.className).toContain('inset-0')
    expect(modal()?.className).not.toContain('-translate-x-1/2')
    wrapper.unmount()
  })

  it('scrolls the list inside the card instead of overflowing it', async () => {
    const wrapper = await mountModal(true)
    expect(modal()?.className).toContain('max-h-[85vh]')
    expect(modal()?.className).toContain('flex-col')

    const list = document.body.querySelector<HTMLElement>('[data-testid="sources-modal-list"]')
    expect(list?.className).toContain('overflow-y-auto')
    expect(list?.className).toContain('min-h-0')
    wrapper.unmount()
  })

  it('is wide and reads as frosted glass', async () => {
    const wrapper = await mountModal(true)
    expect(modal()?.className).toContain('w-[min(90vw,64rem)]')
    expect(modal()?.className).toContain('backdrop-blur-2xl')
    wrapper.unmount()
  })

  it('opens a citation popover over the list without closing', async () => {
    const wrapper = await mountModal(true)
    const number = [...document.body.querySelectorAll<HTMLButtonElement>('[data-testid="source-work-numbers"] button')]
      .find((button) => button.textContent?.trim() === '[2]')
    number?.click()
    await flushPromises()

    const popover = document.body.querySelector('[data-testid="citation-panel"]')
    expect(popover).not.toBeNull()
    expect(overlay()?.contains(popover as Node)).toBe(true)
    expect(popover?.textContent).toContain('Second Book')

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
      '[data-testid="citation-panel"] button[aria-label="Show in context"]',
    )
    expect(expand).not.toBeNull()
    expand?.click()
    await flushPromises()

    expect(wrapper.emitted('open-source')?.[0]?.[0]).toMatchObject({ n: 2, title: 'Second Book' })
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    wrapper.unmount()
  })

  it('groups Books above Articles while keeping citation order inside each group', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'First Essay', kind: 'article', authors: ['A'] },
        { n: 2, quote: 'b', title: 'First Book', kind: 'book', authors: ['B'] },
        { n: 3, quote: 'c', title: 'Second Essay', kind: 'article', authors: ['C'] },
        { n: 4, quote: 'd', title: 'Second Book', kind: 'book', authors: ['D'] },
      ],
    })
    const groups = [...document.body.querySelectorAll('[data-testid="sources-modal-group"]')]
    expect(groups.map((group) => group.getAttribute('data-kind'))).toEqual(['book', 'article'])
    const titles = [...document.body.querySelectorAll('[data-testid="work-card"]')]
      .map((card) => card.querySelector('[data-work-row="title"]')?.textContent?.trim() ?? '')
    expect(titles[0]).toContain('First Book')
    expect(titles[1]).toContain('Second Book')
    expect(titles[2]).toContain('First Essay')
    expect(titles[3]).toContain('Second Essay')
    wrapper.unmount()
  })

  it('is dark frosted glass with fully opaque cards', async () => {
    const wrapper = await mountModal(true)
    expect(modal()?.className).toContain('bg-zinc-950/55')
    expect(modal()?.className).toContain('backdrop-blur-2xl')
    const card = document.body.querySelector<HTMLElement>('[data-testid="work-card"]')
    expect(card?.className).toContain('bg-background')
    expect(card?.className).not.toContain('backdrop-blur')
    wrapper.unmount()
  })

  it('heads the modal with the thread question and a stats line', async () => {
    const wrapper = await mountModal(true, {
      question: 'Where does the mechanism of change sit?',
      citations: [
        { n: 1, quote: 'a', title: 'River Notes', kind: 'book', authors: ['Ada Rivera'], published_at: '1912-01-01T00:00:00Z' },
        { n: 2, quote: 'b', title: 'Later Essay', kind: 'article', authors: ['Bo Chen'], published_at: '1950-01-01T00:00:00Z' },
      ],
    })
    const header = document.body.querySelector('[data-testid="sources-modal-header"]')
    expect(header?.textContent).toContain('Where does the mechanism of change sit?')
    const stats = document.body.querySelector('[data-testid="sources-modal-stats"]')
    expect(stats?.textContent).toContain('2 works')
    expect(stats?.textContent).toContain('1 book')
    expect(stats?.textContent).toContain('1 article')
    expect(stats?.textContent).toContain('1912')
    expect(stats?.textContent).toContain('1950')
    expect(stats?.textContent).toContain('2 authors')
    wrapper.unmount()
  })

  it('opens a work in the reader from its card', async () => {
    const wrapper = await mountModal(true)
    const card = document.body.querySelector<HTMLElement>('[data-testid="work-card"]')
    card?.click()
    await flushPromises()
    expect(wrapper.emitted('open-source')?.[0]?.[0]).toMatchObject({ title: 'River Notes' })
    wrapper.unmount()
  })

  it('opens with a Citations for: strip above the question', async () => {
    const wrapper = await mountModal(true, { question: 'Where does the mechanism sit?' })
    const strip = document.body.querySelector('[data-testid="sources-modal-strip"]')
    expect(strip?.textContent?.trim()).toBe('Citations for:')
    expect(strip?.className).toContain('font-display')
    expect(strip?.className).toContain('uppercase')
    const header = document.body.querySelector('[data-testid="sources-modal-header"]')
    expect(header?.textContent).toContain('Where does the mechanism sit?')
    expect(
      strip!.compareDocumentPosition(header!.querySelector('h2')!) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    wrapper.unmount()
  })

  it('filters the list by kind, with All selected by default', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'First Essay', kind: 'article', authors: ['A'] },
        { n: 2, quote: 'b', title: 'First Book', kind: 'book', authors: ['B'] },
      ],
    })

    expect(document.body.querySelector('[data-testid="sources-modal-tab-all"]')?.getAttribute('aria-selected')).toBe('true')
    expect(document.body.querySelectorAll('[data-testid="sources-modal-group"]')).toHaveLength(2)

    ;(document.body.querySelector('[data-testid="sources-modal-tab-book"]') as HTMLElement).click()
    await flushPromises()
    let groups = [...document.body.querySelectorAll('[data-testid="sources-modal-group"]')]
    expect(groups.map((group) => group.getAttribute('data-kind'))).toEqual(['book'])

    ;(document.body.querySelector('[data-testid="sources-modal-tab-article"]') as HTMLElement).click()
    await flushPromises()
    groups = [...document.body.querySelectorAll('[data-testid="sources-modal-group"]')]
    expect(groups.map((group) => group.getAttribute('data-kind'))).toEqual(['article'])

    ;(document.body.querySelector('[data-testid="sources-modal-tab-all"]') as HTMLElement).click()
    await flushPromises()
    expect(document.body.querySelectorAll('[data-testid="sources-modal-group"]')).toHaveLength(2)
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

  it('names the round each work was added on when the thread has more than one round', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'First Book', kind: 'book', authors: ['A'], round: 1 },
        { n: 2, quote: 'b', title: 'Later Essay', kind: 'article', authors: ['B'], round: 2 },
      ],
    })
    const rounds = [...document.body.querySelectorAll('[data-testid="sources-modal-round"]')]
    expect(rounds.map((round) => round.getAttribute('data-round'))).toEqual(['1', '2'])
    expect(rounds[0]?.textContent).toContain('Round one')
    expect(rounds[0]?.textContent).toContain('First Book')
    expect(rounds[0]?.textContent).not.toContain('Later Essay')
    expect(rounds[1]?.textContent).toContain('Round two')
    expect(rounds[1]?.textContent).toContain('Later Essay')
    expect(rounds[1]?.textContent).not.toContain('First Book')
    wrapper.unmount()
  })

  it('keeps a work under each round that cited it', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'Shared Book', kind: 'book', authors: ['A'], document_id: 9, round: 1 },
        { n: 8, quote: 'b', title: 'Shared Book', kind: 'book', authors: ['A'], document_id: 9, round: 2 },
      ],
    })
    const rounds = [...document.body.querySelectorAll('[data-testid="sources-modal-round"]')]
    expect(rounds).toHaveLength(2)
    expect(rounds[0]?.textContent).toContain('Shared Book')
    expect(rounds[0]?.textContent).toContain('[1]')
    expect(rounds[0]?.textContent).not.toContain('[8]')
    expect(rounds[1]?.textContent).toContain('Shared Book')
    expect(rounds[1]?.textContent).toContain('[8]')
    expect(rounds[1]?.textContent).not.toContain('[1]')
    wrapper.unmount()
  })

  it('does not name a round when every source is from the first report', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'First Book', kind: 'book', authors: ['A'], round: 1 },
        { n: 2, quote: 'b', title: 'First Essay', kind: 'article', authors: ['B'], round: 1 },
      ],
    })
    expect(document.body.querySelector('[data-testid="sources-modal-round"]')).toBeNull()
    expect(modal()?.textContent).not.toContain('Round one')
    wrapper.unmount()
  })

  it('keeps a round heading when a kind filter still has works in that round', async () => {
    const wrapper = await mountModal(true, {
      citations: [
        { n: 1, quote: 'a', title: 'First Book', kind: 'book', authors: ['A'], round: 1 },
        { n: 2, quote: 'b', title: 'Later Essay', kind: 'article', authors: ['B'], round: 2 },
      ],
    })
    ;(document.body.querySelector('[data-testid="sources-modal-tab-book"]') as HTMLElement).click()
    await flushPromises()
    const rounds = [...document.body.querySelectorAll('[data-testid="sources-modal-round"]')]
    expect(rounds.map((round) => round.getAttribute('data-round'))).toEqual(['1'])
    expect(rounds[0]?.textContent).toContain('First Book')
    expect(modal()?.textContent).not.toContain('Later Essay')
    wrapper.unmount()
  })
})
