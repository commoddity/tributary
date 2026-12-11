// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import CitedWorksButton from './CitedWorksButton.vue'

const citations = [
  { n: 1, quote: 'a span', title: 'River Notes', authors: ['A. Writer'] },
  { n: 2, quote: 'another span', title: 'Second Book' },
]

describe('CitedWorksButton', () => {
  it('says how many works the thread cites', () => {
    expect(mount(CitedWorksButton, { props: { citations } }).text()).toBe('2 works cited')
  })

  it('says one work in the singular', () => {
    expect(mount(CitedWorksButton, { props: { citations: [citations[0]] } }).text()).toBe('1 work cited')
  })

  // A book cited from nine passages is one work. Counting passages would tell the
  // reader the library grew when it did not.
  it('counts works, not passages', () => {
    const wrapper = mount(CitedWorksButton, {
      props: {
        citations: [
          { n: 1, quote: 'first', title: 'Capital', document_id: 9 },
          { n: 2, quote: 'second', title: 'Capital', document_id: 9 },
        ],
      },
    })
    expect(wrapper.text()).toBe('1 work cited')
  })

  it('renders nothing when the thread cites nothing', () => {
    expect(mount(CitedWorksButton, { props: { citations: [] } }).find('button').exists()).toBe(false)
  })

  // It is the entry to the source list, so it says so and it asks the view to open it
  // rather than holding a copy of the list.
  it('opens the source list', async () => {
    const wrapper = mount(CitedWorksButton, { props: { citations } })
    const button = wrapper.get('button')
    expect(button.attributes('aria-haspopup')).toBe('dialog')
    await button.trigger('click')
    expect(wrapper.emitted('show')).toHaveLength(1)
  })
})
