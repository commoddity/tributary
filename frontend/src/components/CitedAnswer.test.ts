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
    expect(wrapper.get('[data-testid="works-read"]').text()).toContain('View all Sources (2)')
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

  it('closes the answer with the caveat and no copy control', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nLimit: the passages stop before a date [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="research-notes"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="Copy answer"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('reads a trailing disagreement as prose, not as a bordered panel', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nDisagreement: Marx and the Soviet text differ [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()

    const notes = wrapper.get('[data-testid="research-notes"]')
    expect(notes.classes()).not.toContain('border')
    expect(notes.classes()).not.toContain('rounded-md')
    expect(notes.classes()).not.toContain('bg-muted/40')
    expect(notes.classes()).toContain('mt-3')
    expect(notes.text()).toContain('Disagreement.')
    wrapper.unmount()
  })

  it('reads a trailing disagreement as prose, not as a bordered panel', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nDisagreement: Marx and the Soviet text differ [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()

    const notes = wrapper.get('[data-testid="research-notes"]')
    expect(notes.classes()).not.toContain('border')
    expect(notes.classes()).not.toContain('rounded-md')
    expect(notes.classes()).not.toContain('bg-muted/40')
    expect(notes.classes()).toContain('mt-3')
    expect(notes.text()).toContain('Disagreement.')
    wrapper.unmount()
  })

  it('reads a trailing disagreement as prose, not as a bordered panel', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nDisagreement: Marx and the Soviet text differ [1].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()

    const notes = wrapper.get('[data-testid="research-notes"]')
    expect(notes.classes()).not.toContain('border')
    expect(notes.classes()).not.toContain('rounded-md')
    expect(notes.classes()).not.toContain('bg-muted/40')
    expect(notes.classes()).toContain('mt-3')
    expect(notes.text()).toContain('Disagreement.')
    wrapper.unmount()
  })

  it('renders no copy control beside the answer', async () => {
    const wrapper = mount(CitedAnswer, {
      props: { content: 'An answer [1].', citations },
    })
    expect(wrapper.find('[aria-label="Copy answer"]').exists()).toBe(false)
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

  it('hides trailing Limit and Disagreement lines when the report asks for that', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nLimit: the passages stop before a date [1].',
        citations,
        hideNotes: true,
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="research-notes"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('The rate falls')
    expect(wrapper.text()).not.toContain('Limit.')
    wrapper.unmount()
  })
})

describe('CitedAnswer works read', () => {
  const many = Array.from({ length: 17 }, (_, i) => ({
    n: i + 1,
    quote: `quote ${i}`,
    title: `Work Number ${i + 1}`,
    source_name: 'Shelf',
  }))

  it('opens the sources modal instead of expanding an inline list', async () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer [1].', citations: many } })
    const block = wrapper.get('[data-testid="works-read"]')
    expect(block.element.tagName.toLowerCase()).not.toBe('details')
    expect(block.findAll('li')).toHaveLength(0)
    expect(block.text()).toContain('View all Sources (17)')
    await block.get('button').trigger('click')
    expect(wrapper.emitted('show-sources')).toHaveLength(1)
  })

  it('counts one work in the singular', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer [1].', citations: [many[0]!] } })
    expect(wrapper.get('[data-testid="works-read"]').text()).toContain('View all Sources (1)')
  })

  it('renders no trigger when the answer cites nothing', () => {
    const wrapper = mount(CitedAnswer, { props: { content: 'An answer with no marker.', citations: [] } })
    expect(wrapper.find('[data-testid="works-read"]').exists()).toBe(false)
  })

  it('draws a two-line disagreement as the report\'s green and red pair', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content:
          'The rate falls [1].\n\nDisagreement A: need supplants distribution by labour [2]\nDisagreement B: work is the sole distributive method [3]',
        citations: [...citations, { n: 3, quote: 'third quote', title: 'Field Notes' }],
      },
      attachTo: document.body,
    })
    await flushPromises()

    const pairs = wrapper.findAll('[data-testid="contradiction-pair"]')
    expect(pairs).toHaveLength(1)
    expect(pairs[0]!.text()).toContain('need supplants distribution by labour')
    expect(pairs[0]!.text()).toContain('work is the sole distributive method')
    expect(wrapper.find('[data-testid="research-notes"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps a single-line disagreement as prose', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'The rate falls [1].\n\nDisagreement: the sides differ [2].',
        citations,
      },
      attachTo: document.body,
    })
    await flushPromises()

    expect(wrapper.findAll('[data-testid="contradiction-pair"]')).toHaveLength(0)
    expect(wrapper.get('[data-testid="research-notes"]').text()).toContain('Disagreement.')
    wrapper.unmount()
  })
})
