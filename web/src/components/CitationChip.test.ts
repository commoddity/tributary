// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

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

  it('opens the hover card on focus with the title, source, and quote', async () => {
    const wrapper = mount(CitationChip, {
      attachTo: document.body,
      props: {
        citation: {
          n: 1,
          quote: 'quoted span',
          title: 'River Notes',
          source: 'pg-1',
        },
      },
    })
    const button = wrapper.get('button')
    expect(button.attributes('data-state')).not.toBe('open')
    const described = wrapper.get(`[id="${button.attributes('aria-describedby')}"]`)
    expect(described.text()).toContain('River Notes')
    expect(described.text()).toContain('pg-1')
    expect(described.text()).toContain('quoted span')
    await button.trigger('focus')
    await vi.waitFor(() => {
      expect(document.querySelector('[data-slot="hover-card-content"]')).toBeTruthy()
    })
    const card = document.querySelector('[data-slot="hover-card-content"]')
    expect(card?.textContent).toContain('River Notes')
    expect(card?.textContent).toContain('pg-1')
    expect(card?.textContent).toContain('quoted span')
    wrapper.unmount()
  })

  it('renders a quote as text', () => {
    const wrapper = mount(CitationChip, {
      props: { citation: { n: 1, quote: '<script>alert(1)</script>', title: 'Notes' } },
    })
    expect(wrapper.html()).not.toMatch(/<script/i)
    expect(wrapper.text()).toContain('alert(1)')
  })
})
