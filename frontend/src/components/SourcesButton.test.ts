// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import SourcesButton from './SourcesButton.vue'

const citations = [
  { n: 1, quote: 'a span', title: 'River Notes', authors: ['A. Writer'] },
  { n: 2, quote: 'another span', title: 'Second Book' },
]

describe('SourcesButton', () => {
  it('counts works, not passages', () => {
    const wrapper = mount(SourcesButton, { props: { citations } })
    expect(wrapper.text()).toContain('View all Sources (2)')
  })

  // A book cited from nine passages is one work. Counting passages would tell the
  // reader the library grew when it did not.
  it('counts a work once however many passages cite it', () => {
    const wrapper = mount(SourcesButton, {
      props: {
        citations: [
          { n: 1, quote: 'first', title: 'Capital', document_id: 9 },
          { n: 2, quote: 'second', title: 'Capital', document_id: 9 },
        ],
      },
    })
    expect(wrapper.text()).toContain('View all Sources (1)')
  })

  it('renders nothing when the thread cites nothing', () => {
    expect(mount(SourcesButton, { props: { citations: [] } }).find('button').exists()).toBe(false)
  })

  /**
   * The icon is the affordance.
   *
   * A chevron said "this opens a list below it", which was true of the old anchored
   * panel and wrong once the list became a modal. A maximise mark says it opens
   * something over what the reader is looking at.
   */
  it('carries an expand icon and announces a dialog', () => {
    const wrapper = mount(SourcesButton, { props: { citations } })
    const button = wrapper.get('button')
    expect(button.attributes('aria-haspopup')).toBe('dialog')
    // The icon renders as an svg with no text, so it cannot be mistaken for a label.
    const icon = button.find('svg')
    expect(icon.exists()).toBe(true)
    expect(icon.classes().join(' ')).toMatch(/lucide-maximize-2/)
    expect(icon.attributes('aria-hidden')).toBe('true')
  })

  it('asks the view to open the modal', async () => {
    const wrapper = mount(SourcesButton, { props: { citations } })
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('show')).toHaveLength(1)
  })
})
