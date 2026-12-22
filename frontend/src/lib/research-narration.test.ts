import { describe, expect, it } from 'vitest'

import {
  harvestDetail,
  harvestLabel,
  planningDetail,
  planningLabel,
  reviewingDetail,
  writingDetail,
  type NarrationInput,
} from './research-narration'

function input(overrides: Partial<NarrationInput> = {}): NarrationInput {
  return {
    state: 'harvesting',
    finished: 0,
    total: 2,
    current: '',
    questions: ['What reasons do the corpus articles give for the insurrectionary seizure of power in 1905?', 'Who held the land?'],
    plan: null,
    facts: null,
    revision: 1,
    ...overrides,
  }
}

describe('research-narration summarization', () => {
  it('keeps the stage label to the corpus count only', () => {
    const label = harvestLabel(input({ finished: 1, total: 3, facts: { phase: 'reading', reading: 4 } }))
    expect(label).toBe('Reading the corpus — 1 of 3 questions done')
  })

  it('drops the working sub-question restatement and clips the question phrase', () => {
    const detail = harvestDetail(input({ facts: { phase: 'searching', query: 'land tenure 1867' } }))
    expect(detail).not.toContain('Working sub-question')
    expect(detail).not.toContain('What reasons do the corpus articles give for the insurrectionary')
    expect(detail.toLowerCase()).toContain('catalogue')
    expect(detail).toContain('—')
  })

  it('shortens the work list to the first title and a count', () => {
    const detail = harvestDetail(
      input({
        facts: {
          phase: 'reading',
          reading: 4,
          works: 'The Wretched of the Earth and The Social Cancer and Inventing Reality and Capital',
        },
      }),
    )
    expect(detail).toContain('4 passages')
    expect(detail).toContain('The Wretched of the Earth and 3 more')
    expect(detail).not.toContain('Capita…')
  })

  it('uses live planning progress text when the backend sends it', () => {
    const detail = planningDetail(
      input({
        state: 'planning',
        facts: { phase: 'planning_draft', text: 'Drafting concepts, relations, and sub-questions…' },
      }),
    )
    expect(detail).toContain('Drafting concepts')
  })

  it('keeps the planning label short while the plan is being worked out', () => {
    const label = planningLabel(input({ state: 'planning' }))
    expect(label).toBe('Working out how to answer this')
  })

  it('cycles the planning detail as the planning cycle advances', () => {
    const base = input({ state: 'planning', question: 'How did the republic form?' })
    const details = [0, 1, 2, 3].map((cycle) => planningDetail({ ...base, cycle }))
    expect(new Set(details).size).toBeGreaterThanOrEqual(3)
    expect(details.every((detail) => detail.length > 0)).toBe(true)
  })

  it('cycles live planning progress text rather than freezing on one line', () => {
    const base = input({
      state: 'planning',
      facts: { phase: 'planning_draft', text: 'Drafting concepts, relations, and sub-questions…' },
    })
    const first = planningDetail({ ...base, cycle: 0 })
    const second = planningDetail({ ...base, cycle: 1 })
    expect(first).toBe('Drafting concepts, relations, and sub-questions…')
    expect(second).not.toBe(first)
  })

  it('keeps write and review details short and free of restatements', () => {
    const write = writingDetail(input({ state: 'writing', revision: 2 }), 2)
    expect(write).not.toContain('one report')
    const review = reviewingDetail(input({ state: 'reviewing' }), 2)
    expect(review).not.toContain('looking for claims the sources do not carry')
  })
})
