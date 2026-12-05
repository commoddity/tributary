// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchStatus from './ResearchStatus.vue'

describe('ResearchStatus', () => {
  it('counts sub-questions while harvesting', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 2, total: 6 } })
    expect(wrapper.text()).toContain('2 of 6')
  })

  it('names the real error instead of a generic failure', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(wrapper.text()).toContain('no_evidence')
    expect(wrapper.get('[data-testid="research-status"]').attributes('role')).toBe('alert')
  })

  it('uses plain labels for the other states', () => {
    const cases: [string, string][] = [
      ['planning', 'Writing a plan'],
      ['writing', 'Writing the report'],
      ['reviewing', 'Checking its own work'],
      ['done', 'Done'],
      ['cancelled', 'Cancelled'],
    ]
    for (const [state, expected] of cases) {
      const wrapper = mount(ResearchStatus, { props: { state } })
      expect(wrapper.text()).toContain(expected)
    }
  })
})
