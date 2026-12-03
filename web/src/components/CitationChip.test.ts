// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import CitationChip from './CitationChip.vue'

describe('CitationChip', () => {
  it('labels the chip with the number and title and describes the citation', () => {
    const wrapper = mount(CitationChip, {
      props: {
        citation: {
          n: 1,
          quote: 'quoted span',
          title: 'River Notes',
          source: 'pg-1',
          published_at: '1912-01-01T00:00:00Z',
        },
      },
    })
    expect(wrapper.get('button').text()).toBe('[1] River Notes')
    expect(wrapper.text()).toContain('quoted span')
    expect(wrapper.text()).toContain('River Notes')
    expect(wrapper.text()).toContain('pg-1')
    expect(wrapper.text()).toContain('1912-01-01T00:00:00Z')
    expect(wrapper.html()).not.toMatch(/<a[\s>]/i)
  })

  it('uses the number alone when the title is empty', () => {
    const wrapper = mount(CitationChip, {
      props: { citation: { n: 4, quote: 'q', title: '' } },
    })
    expect(wrapper.get('button').text()).toBe('[4]')
  })

  it('renders a quote as text', () => {
    const wrapper = mount(CitationChip, {
      props: { citation: { n: 1, quote: '<script>alert(1)</script>', title: 'Notes' } },
    })
    expect(wrapper.html()).not.toMatch(/<script/i)
    expect(wrapper.text()).toContain('alert(1)')
  })
})
