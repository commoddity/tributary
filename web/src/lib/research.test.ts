import { describe, expect, it } from 'vitest'

import { moveSubQuestion, planIssues, type ResearchPlan } from './research'

const plan: ResearchPlan = {
  version: 'v1',
  method: 'literature-review',
  sub_questions: [
    { id: 'q1', text: 'One?', queries: ['one'] },
    { id: 'q2', text: 'Two?', queries: ['two'] },
    { id: 'q3', text: 'Three?', queries: ['three'] },
  ],
  concepts: [
    { id: 'c1', term: 'value', kind: 'concept' },
    { id: 'c2', term: 'labour', kind: 'concept' },
  ],
  relations: [{ from: 'c1', to: 'c2', relation: 'presupposes' }],
}

describe('moveSubQuestion', () => {
  it('moves a row up and leaves the original alone', () => {
    const moved = moveSubQuestion(plan.sub_questions, 2, 0)
    expect(moved.map((q) => q.id)).toEqual(['q3', 'q1', 'q2'])
    expect(plan.sub_questions.map((q) => q.id)).toEqual(['q1', 'q2', 'q3'])
  })

  it('ignores an out-of-range move', () => {
    expect(moveSubQuestion(plan.sub_questions, 0, 9).map((q) => q.id)).toEqual(['q1', 'q2', 'q3'])
  })
})

describe('planIssues', () => {
  it('accepts a valid plan', () => {
    expect(planIssues(plan, ['literature-review'])).toEqual([])
  })

  it('reports too few sub-questions and an unknown method', () => {
    const few = { ...plan, method: 'nope', sub_questions: plan.sub_questions.slice(0, 2) }
    const issues = planIssues(few, ['literature-review'])
    expect(issues).toContain('A plan needs 3 to 7 sub-questions.')
    expect(issues).toContain('Choose one of the loaded methods.')
  })

  it('reports a blank query and an unknown relation', () => {
    const broken: ResearchPlan = {
      ...plan,
      sub_questions: [
        { id: 'q1', text: 'One?', queries: ['  '] },
        { id: 'q2', text: 'Two?', queries: ['two'] },
        { id: 'q3', text: 'Three?', queries: ['three'] },
      ],
      relations: [{ from: 'c1', to: 'missing', relation: 'is-related-to' }],
    }
    const issues = planIssues(broken, ['literature-review'])
    expect(issues.some((i) => i.includes('no search query'))).toBe(true)
    expect(issues.some((i) => i.includes('not in the allowed set'))).toBe(true)
    expect(issues.some((i) => i.includes('not in the plan'))).toBe(true)
  })
})
