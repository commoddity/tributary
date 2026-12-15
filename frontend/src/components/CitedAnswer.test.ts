// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue'
import CitedAnswer from './CitedAnswer.vue'

const citations = [
  { n: 1, quote: 'model quote', title: 'River Notes', source_name: 'Public Domain Shelf' },
  { n: 2, quote: 'second quote', title: '  ', source_name: 'Another Shelf' },
]

describe('CitedAnswer', () => {
  it('renders the answer through the markdown renderer', () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'He wrote [1] "a short quote" and [9].',
        citations,
      },
    })
    expect(wrapper.findComponent(MessageResponse).exists()).toBe(true)
    expect(wrapper.get('[data-testid="works-read"]').text()).toContain('River Notes')
  })

  it('lifts a trailing limit out of the argument', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nLimit: the passages stop before a date [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()
    const notes = wrapper.get('[data-testid="research-notes"]')
    expect(notes.text()).toContain('Limit.')
    expect(wrapper.text()).toContain('The rate falls')
    wrapper.unmount()
  })

  it('closes the answer with the caveat before the copy control', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nLimit: the passages stop before a date [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()
    const notes = wrapper.get('[data-testid="research-notes"]').element
    const copy = wrapper.get('[aria-label="Copy answer"]').element
    expect(
      notes.compareDocumentPosition(copy) & Node.DOCUMENT_POSITION_FOLLOWING,
      'copy under a caveat reads as the end of the answer, and the caveat was rendered below it once already because nothing pinned the order',
    ).toBeTruthy()
    wrapper.unmount()
  })

  it('keeps a copy control beside the answer and no source list', async () => {
    const wrapper = mount(CitedAnswer, {
      props: { content: 'An answer [1].', citations },
    })
    const copy = wrapper.get('[aria-label="Copy answer"]')
    expect(copy.text().trim()).toBe('')
    expect(wrapper.text()).not.toContain('View all Sources')
    await copy.trigger('click')
    expect(wrapper.emitted('copy')).toHaveLength(1)
  })

  it('renders a multi-line answer through the markdown renderer', () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'Line one\nLine two [1]',
        citations,
      },
    })
    expect(wrapper.findComponent(MessageResponse).exists()).toBe(true)
  })

  const reduced = "this answer read 12 of the report's 57 cited passages; the rest were left out for length, so an absence here is not evidence about the report."

  it('renders a reduced-set line once, beside the answer', async () => {
    const wrapper = mount(CitedAnswer, {
      props: { content: `The rate falls [1].\n\nLimit: ${reduced}`, citations },
      attachTo: document.body,
    })
    await flushPromises()
    const notes = wrapper.get('[data-testid="research-notes"]')
    expect(notes.text()).toContain('12 of the report')
    expect(notes.findAllComponents(MessageResponse)).toHaveLength(1)
    expect(wrapper.text()).toContain('The rate falls')
    wrapper.unmount()
  })

  it('renders no notes block when every cited passage arrived', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'The rate falls [1].', citations } })
    expect(wrapper.find('[data-testid="research-notes"]').exists()).toBe(false)
  })
})

describe('CitedAnswer works read', () => {
  const many = Array.from({ length: 17 }, (_, i) => ({
    n: i + 1,
    quote: `quote ${i}`,
    title: `Work Number ${i + 1}`,
    source_name: 'Shelf',
  }))

  it('lists one work per row instead of one joined line', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer [1].', citations: many } })
    const rows = wrapper.findAll('[data-testid="works-read"] li')
    expect(rows).toHaveLength(17)
    expect(rows[0]?.text()).toContain('Work Number 1')
  })

  it('counts the works and is collapsed by default', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer [1].', citations: many } })
    const block = wrapper.get('[data-testid="works-read"]')
    expect(block.element.tagName.toLowerCase()).toBe('details')
    expect((block.element as HTMLDetailsElement).open).toBe(false)
    expect(block.text()).toContain('Cited 17 works')
  })

  it('says "work" in the singular for one source', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer [1].', citations: [many[0]!] } })
    expect(wrapper.get('[data-testid="works-read"]').text()).toContain('Cited 1 work')
  })
})
