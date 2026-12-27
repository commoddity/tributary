// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import FollowUpPanel from './FollowUpPanel.vue'

const citations = [
  { n: 1, quote: 'rose', title: 'River Notes' },
  { n: 2, quote: 'fell', title: 'Other Notes' },
]

describe('FollowUpPanel', () => {
  it('names each staged kind on an emerald chip', () => {
    const wrapper = mount(FollowUpPanel, {
      props: {
        contradictions: [
          { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Scale' },
        ],
        openQuestions: ['Which edition?', 'What would settle it?'],
        citations,
        focusWorks: [],
        aims: [
          'Resolve the disagreement over Scale: It rose. (against It fell.)',
          'Which edition?',
          'What would settle it?',
        ],
      },
    })
    const chip = wrapper.get('[data-testid="follow-up-staged-chip"]')
    expect(chip.text()).toContain('1 disagreement selected')
    expect(chip.text()).toContain('2 open questions selected')
    expect(chip.classes().join(' ')).toContain('emerald')
    const summary = wrapper.get('[data-testid="follow-up-staged-summary"]')
    expect(summary.text()).toContain('1 disagreement selected')
    expect(summary.text()).toContain('2 open questions selected')
    expect(summary.text()).toContain('for the next research turn')
    expect(summary.classes().join(' ')).toContain('text-sm')
    expect(wrapper.find('[data-testid="follow-up-panel-summary"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('lets an open question be rewritten or added to the turn, with no trash control', () => {
    const wrapper = mount(FollowUpPanel, {
      props: {
        contradictions: [],
        openQuestions: ['Which edition?'],
        citations,
        focusWorks: [],
      },
    })
    expect(wrapper.find('[data-testid="research-report-open-question-edit"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-report-open-question-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-report-open-question-dismiss"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
