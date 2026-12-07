// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import SourcesDock from './SourcesDock.vue'

const citations = [
  {
    n: 1,
    quote: 'a span',
    title: 'River Notes',
    source_name: 'Public Domain Shelf',
    authors: ['A. Writer'],
    published_at: '1912-01-01T00:00:00Z',
    source_link: 'https://example.test/river',
  },
  {
    n: 2,
    quote: 'another span',
    title: 'Second Book',
    source_name: 'Another Shelf',
  },
]

describe('SourcesDock', () => {
  it('renders nothing when the conversation has no sources', () => {
    const wrapper = mount(SourcesDock, { props: { citations: [] } })
    expect(wrapper.find('button').exists()).toBe(false)
    wrapper.unmount()
  })

  it('counts works, not passages, and stays collapsed until asked', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    const trigger = wrapper.get('button')
    expect(trigger.text()).toContain('View all Sources (2)')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(wrapper.text()).not.toContain('River Notes')

    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('River Notes')
    expect(wrapper.text()).toContain('A. Writer')
    wrapper.unmount()
  })

  // A book cited from three passages is one work with three numbers. Listing it
  // three times grew the panel without telling the reader anything new.
  it('lists a work once and shows every number that cites it', async () => {
    const wrapper = mount(SourcesDock, {
      props: {
        citations: [
          { n: 1, quote: 'first', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
          { n: 2, quote: 'second', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
          { n: 3, quote: 'third', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
        ],
      },
    })
    const trigger = wrapper.get('button')
    expect(trigger.text()).toContain('View all Sources (1)')
    await trigger.trigger('click')

    const works = wrapper.findAll('[data-testid="source-work"]')
    expect(works).toHaveLength(1)
    const numbers = wrapper.findAll('[data-testid="source-work-numbers"] button')
    expect(numbers.map((button) => button.text())).toEqual(['[1]', '[2]', '[3]'])
    wrapper.unmount()
  })

  it('opens the passage a number refers to', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    await wrapper.get('button').trigger('click')
    const number = wrapper.findAll('button').find((item) => item.text() === '[2]')
    expect(number).toBeTruthy()
    await number?.trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ n: 2, title: 'Second Book' })
    wrapper.unmount()
  })

  it('opens upward over the transcript', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    await wrapper.get('button').trigger('click')
    const panel = wrapper.get('#sources-panel')
    expect(panel.classes()).toContain('absolute')
    expect(panel.classes()).toContain('bottom-full')
    wrapper.unmount()
  })

  it('closes when Escape is pressed', async () => {
    const wrapper = mount(SourcesDock, { props: { citations }, attachTo: document.body })
    await wrapper.get('button').trigger('click')
    expect(wrapper.find('#sources-panel').exists()).toBe(true)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(wrapper.find('#sources-panel').exists()).toBe(false)
    wrapper.unmount()
  })
})
