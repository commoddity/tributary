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

  // Copy belongs to this answer: it copies the text above it. The source list
  // moved to the dock above the prompt, so it is deliberately absent here.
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
})
