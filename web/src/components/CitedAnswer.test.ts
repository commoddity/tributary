// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { Source } from '@/components/ai-elements/sources'
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue'
import CitedAnswer from './CitedAnswer.vue'

const citations = [
  { n: 1, quote: 'model quote', title: 'River Notes', source: 'pg-1' },
  { n: 2, quote: 'second quote', title: '  ', source: 'shelf' },
]

describe('CitedAnswer', () => {
  it('keeps single-line prose in a span beside a chip and lists every payload', async () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'He wrote [1] "a short quote" and [9].',
        citations,
      },
    })
    const prose = wrapper.findAll('span.whitespace-pre-wrap').map((span) => span.text()).join('')
    expect(prose).toContain('He wrote')
    expect(prose).toContain('"a short quote"')
    expect(wrapper.findComponent(MessageResponse).exists()).toBe(false)
    expect(wrapper.get('button').text()).toBe('[1] River Notes')
    const muted = wrapper.get('span.text-muted-foreground')
    expect(muted.text()).toBe('[9]')
    await muted.trigger('click')
    expect(wrapper.emitted('open')).toBeUndefined()
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ n: 1, quote: 'model quote' })
    const disclosure = wrapper.findAll('button').find((item) => item.text() === 'Sources (2)')
    expect(disclosure).toBeTruthy()
    await disclosure!.trigger('click')
    expect(wrapper.findAllComponents(Source)).toHaveLength(2)
    expect(wrapper.text()).toContain('[1] River Notes')
    expect(wrapper.text()).toContain('[2]')
    expect(wrapper.text()).toContain('pg-1')
    expect(wrapper.text()).toContain('shelf')
  })

  it('sends a multi-line answer through the markdown renderer', () => {
    const wrapper = mount(CitedAnswer, {
      props: {
        content: 'Line one\nLine two [1]',
        citations,
      },
    })
    expect(wrapper.findComponent(MessageResponse).exists()).toBe(true)
    expect(wrapper.find('span.whitespace-pre-wrap').exists()).toBe(false)
  })
})
