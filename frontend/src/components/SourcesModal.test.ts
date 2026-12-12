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
    expect(modal()?.className).toContain('bg-popover/85')
    expect(modal()?.className).toContain('backdrop-blur-2xl')
    wrapper.unmount()
  })

  it('opens a citation popover over the list without closing', async () => {
    const wrapper = await mountModal(true)
    const number = [...document.body.querySelectorAll<HTMLButtonElement>('[data-testid="source-work-numbers"] button')]
      .find((button) => button.textContent?.trim() === '[2]')
    number?.click()
    await flushPromises()

    const popover = document.body.querySelector('[data-slot="popover-content"]')
    expect(popover).not.toBeNull()
    expect(modal()?.contains(popover as Node)).toBe(true)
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
      '[data-slot="popover-content"] button[aria-label="Show in context"]',
    )
    expect(expand).not.toBeNull()
    expand?.click()
    await flushPromises()

    expect(wrapper.emitted('open-source')?.[0]?.[0]).toMatchObject({ n: 2, title: 'Second Book' })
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
