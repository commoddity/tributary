// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

const plan = {
  question: 'How does Rodney explain colonial extraction?',
  method: 'literature-review',
  subQuestions: [
    { id: 'sq1', text: 'Which chapters describe the colonial economy?', queries: ['Rodney colonial economy'] },
    { id: 'sq2', text: 'What does independence change?', queries: ['dependency after independence'] },
  ],
  concepts: [
    { term: 'Walter Rodney', kind: 'actor', period: '1972', sense: 'author of How Europe Underdeveloped Africa' },
    { term: 'underdevelopment', kind: 'concept' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'Walter Rodney expresses underdevelopment.' },
  ],
  editable: true,
}

describe('ResearchPlanCard', () => {
  it('reads as sentences and never shows an internal id', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    expect(text).toContain('Which chapters describe the colonial economy?')
    expect(text).toContain('Walter Rodney (actor, 1972)')
    expect(text).toContain('Walter Rodney expresses underdevelopment.')
    // The ids that made the old screen unreadable must not appear.
    expect(text).not.toContain('c1')
    expect(text).not.toContain('sq1')
    expect(text).not.toContain('transforms_into')
  })

  it('offers exactly two decisions at the checkpoint', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const buttons = wrapper.findAll('button').map((b) => b.text())
    expect(buttons).toEqual(['Start research', 'Change something'])
  })

  it('hides the actions once the plan is no longer editable', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false } })
    expect(wrapper.findAll('button')).toHaveLength(0)
  })

  it('shows what changed after an edit', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, changeNote: 'Dropped question 3 and added one about debt after 1970.' },
    })
    expect(wrapper.text()).toContain('Dropped question 3')
  })
})
