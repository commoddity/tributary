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

  it('counts works, not passages', () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    expect(wrapper.get('[data-testid="sources-dock-trigger"]').text()).toContain('View all Sources (2)')
    wrapper.unmount()
  })

  // A book cited from three passages is one work. Counting passages would tell the
  // reader the library grew when it did not.
  it('counts a work once however many passages cite it', () => {
    const wrapper = mount(SourcesDock, {
      props: {
        citations: [
          { n: 1, quote: 'first', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
          { n: 2, quote: 'second', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
          { n: 3, quote: 'third', title: 'Capital', authors: ['Karl Marx'], document_id: 9 },
        ],
      },
    })
    expect(wrapper.get('[data-testid="sources-dock-trigger"]').text()).toContain('View all Sources (1)')
    wrapper.unmount()
  })

  /**
   * The dock is only a trigger. The list itself is `SourcesModal`, so that this control
   * and the count under the pinned question open one dialog rather than two panels in
   * two places.
   */
  it('asks the view to show the modal instead of listing works itself', async () => {
    const wrapper = mount(SourcesDock, { props: { citations } })
    const trigger = wrapper.get('[data-testid="sources-dock-trigger"]')
    // It announces what it opens, and it holds no list of its own.
    expect(trigger.attributes('aria-haspopup')).toBe('dialog')
    expect(wrapper.find('[data-testid="source-work"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('River Notes')

    await trigger.trigger('click')
    expect(wrapper.emitted('show')).toHaveLength(1)
    wrapper.unmount()
  })
})
