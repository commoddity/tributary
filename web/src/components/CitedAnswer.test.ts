// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue'
import CitedAnswer from './CitedAnswer.vue'

const citations = [
  { n: 1, quote: 'model quote', title: 'River Notes', source_name: 'Public Domain Shelf' },
  { n: 2, quote: 'second quote', title: '  ', source_name: 'Another Shelf' },
]

async function expand(wrapper: ReturnType<typeof mount>) {
  const trigger = wrapper.findAll('button').find((button) => button.text().includes('Sources'))
  await trigger?.trigger('click')
  await flushPromises()
}

describe('CitedAnswer', () => {
  it('renders one markdown block and keeps sources collapsed by default', () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'He wrote [1] "a short quote" and [9].',
        citations,
      },
    })
    expect(wrapper.findComponent(MessageResponse).exists()).toBe(true)
    expect(wrapper.text()).toContain('Sources (2)')
    expect(wrapper.text()).not.toContain('[1] River Notes')
  })

  it('lists every payload once the sources are expanded', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'He wrote [1] "a short quote" and [9].',
        citations,
      },
    })
    await expand(wrapper)
    expect(wrapper.text()).toContain('River Notes')
    expect(wrapper.text()).toContain('2.')
    // The publication name is shown; the provider slug is not.
    expect(wrapper.text()).toContain('Another Shelf')
    expect(wrapper.text()).not.toContain('pg-1')
    const source = wrapper.findAll('button').find((button) => button.text().includes('River Notes'))
    expect(source?.attributes('title')).toBe('model quote')
    await source?.trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ n: 1, quote: 'model quote' })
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
