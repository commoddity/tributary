// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchStatus from './ResearchStatus.vue'

describe('ResearchStatus', () => {
  it('counts sub-questions while harvesting', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 2, total: 6 } })
    expect(wrapper.text()).toContain('2 of 6')
    const bar = wrapper.get('[data-testid="research-progress-dots"]')
    expect(bar.attributes('aria-valuenow')).toBe('2')
    expect(bar.attributes('aria-valuemax')).toBe('6')
  })

  it('names the question it is working on', () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 5, current: 'What independence changed' },
    })
    expect(wrapper.get('[data-testid="research-status-current"]').text()).toContain('What independence changed')
  })

  it('names the real error instead of a generic failure', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(wrapper.text()).toContain('no_evidence')
    expect(wrapper.get('[data-testid="research-status"]').attributes('role')).toBe('alert')
  })

  it('uses plain labels for the other states', () => {
    const cases: [string, string][] = [
      ['planning', 'Working out how to answer'],
      ['writing', 'Writing the report'],
      ['reviewing', 'Checking its own report'],
      ['done', 'Done'],
      ['cancelled', 'Cancelled'],
    ]
    for (const [state, expected] of cases) {
      const wrapper = mount(ResearchStatus, { props: { state } })
      expect(wrapper.text()).toContain(expected)
    }
  })

  it('shows a moving mark only while work is happening', () => {
    const running = mount(ResearchStatus, { props: { state: 'harvesting' } })
    expect(running.find('.animate-spin').exists()).toBe(true)
    const stopped = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(stopped.find('.animate-spin').exists()).toBe(false)
  })
})
