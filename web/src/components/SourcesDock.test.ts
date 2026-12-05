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

  it('counts every source and stays collapsed until asked', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    const trigger = wrapper.get('button')
    expect(trigger.text()).toContain('View all Sources (2)')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(wrapper.text()).not.toContain('River Notes')

    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('River Notes')
    expect(wrapper.text()).toContain('A. Writer')
    expect(wrapper.text()).toContain('Public Domain Shelf')
    wrapper.unmount()
  })

  // The panel is anchored to the bottom of the dock and grows upward, so the
  // composer below it never moves.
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

  it('asks the viewer to open a citation when a row is clicked', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    await wrapper.get('button').trigger('click')
    const row = wrapper.findAll('button').find((item) => item.text().includes('River Notes'))
    await row!.trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ title: 'River Notes' })
    wrapper.unmount()
  })

  // Marker numbers are per answer, so a conversation-wide 1..n sequence would
  // claim a correspondence the prose does not have: `[4]` in an answer that
  // cited four passages is the fourth of those, but entry 4 of a list gathered
  // across several answers is a different work. The list names works; it must
  // not print numbers that look like the markers.
  it('never prints numbers that would be read as marker numbers', async () => {
    const wrapper = mount(SourcesDock, {
      props: { citations: [{ ...citations[0]!, n: 12 }, { ...citations[1]!, n: 4 }] },
    })
    await wrapper.get('button').trigger('click')
    const rows = wrapper.findAll('#sources-panel li')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.text()).toContain('River Notes')
    expect(rows[0]!.text()).not.toMatch(/^\s*1\./)
    expect(rows[1]!.text()).not.toMatch(/^\s*2\./)
    wrapper.unmount()
  })
})
