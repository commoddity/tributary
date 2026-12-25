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

  it('shows the live search action without appending the sub-question sentence', () => {
    const detail = harvestDetail(input({ facts: { phase: 'searching', query: 'land tenure 1867' } }))
    expect(detail).not.toContain('Working sub-question')
    expect(detail).not.toContain('What reasons do the corpus articles give for the insurrectionary')
    expect(detail.toLowerCase()).toContain('catalogue')
    expect(detail).not.toContain('—')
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
    expect(detail).toContain("'The Wretched of the Earth' and 3 more")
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

  it('uses method-specific planning status text', () => {
    expect(planningLabel(input({ state: 'planning', method: 'literature-review' }))).toBe(
      'Building the in-depth research plan and sketching questions',
    )
    expect(planningLabel(input({ state: 'planning', method: 'compare-sources' }))).toBe(
      'Framing the comparison and sketching questions for each source',
    )
    expect(planningLabel(input({ state: 'planning', method: 'build-a-timeline' }))).toBe(
      'Ordering the periods and sketching timeline questions',
    )
    expect(planningLabel(input({ state: 'planning', method: 'simple-retrieval' }))).toBe(
      'Reading the question and finding the works that answer it',
    )
    expect(planningLabel(input({ state: 'planning', method: 'unknown-method' }))).toBe(
      'Working out how to answer this',
    )
  })

  it('uses method-specific planning status as the draft detail fallback', () => {
    const detail = planningDetail(
      input({
        state: 'planning',
        method: 'literature-review',
        facts: { phase: 'planning_draft', text: 'Initializing...' },
      }),
    )
    expect(detail).toBe('Building the in-depth research plan and sketching questions')
  })

  it('keeps the planning draft header on the live progress line', () => {
    const base = input({
      state: 'planning',
      question: 'How did the republic form?',
      facts: { phase: 'planning_draft', text: 'Working out how to answer this' },
    })
    const details = [0, 1, 2, 3].map((cycle) => planningDetail({ ...base, cycle }))
    expect(details.every((detail) => detail === 'Working out how to answer this')).toBe(true)
    expect(details.join(' ')).not.toContain('choosing the relations')
    expect(details.join(' ')).not.toContain('historical moment')
  })

  it('keeps live planning progress text instead of rotating generic aspects', () => {
    const base = input({
      state: 'planning',
      question: 'How did the Islamic State emerge and get defeated?',
      facts: { phase: 'planning_draft', text: 'Drafting concepts, relations, and sub-questions…' },
    })
    const first = planningDetail({ ...base, cycle: 0 })
    const second = planningDetail({ ...base, cycle: 1 })
    const third = planningDetail({ ...base, cycle: 2 })
    expect(first).toBe('Drafting concepts, relations, and sub-questions…')
    expect(second).toBe(first)
    expect(third).toBe(first)
    expect(second).not.toContain('Islamic State')
    expect(third).not.toContain('Islamic State')
  })

  it('starts a free-text live harvest status with a capital letter', () => {
    const detail = harvestDetail(input({ facts: { text: 'sequence of events in 1917' } }))
    expect(detail.charAt(0)).toBe(detail.charAt(0).toUpperCase())
    expect(detail).toBe('Sequence of events in 1917')
  })

  it('does not restate the active sub-question as a harvest status fragment', () => {
    const detail = harvestDetail(
      input({ questions: ['what changed in the land reform?'], facts: {} }),
    )
    expect(detail).toBe('Combing the corpus for relevant passages')
  })

  it('does not restate or strip a sub-question sent as live progress text', () => {
    const question = 'What organisational forms did the movement take?'
    const detail = harvestDetail(
      input({
        questions: [question],
        facts: { text: question, sub_question_text: question },
      }),
    )
    expect(detail).not.toContain('Organisational forms')
    expect(detail).toBe('Combing the corpus for relevant passages')
  })

  it('keeps free-text harvest notes intact without altering their grammar', () => {
    const detail = harvestDetail(input({ facts: { text: 'what next for the archive' } }))
    expect(detail).toBe('What next for the archive')
  })

  it('shows the live review and rewrite note as the subtask line', () => {
    const note = 'The draft is written, and its own review found 7 places where it claimed more than the evidence supports.'
    expect(writingDetail(input({ state: 'writing', revision: 2, facts: { text: note } }), 2)).toBe(note)
    expect(reviewingDetail(input({ state: 'reviewing', facts: { text: note } }), 2)).toBe(note)
  })

  it('does not use the active sub-question text as a review or rewrite note', () => {
    const question = 'What did the leadership expect independence to deliver?'
    const review = reviewingDetail(
      input({ state: 'reviewing', questions: [question], facts: { text: question } }),
      1,
    )
    expect(review).not.toContain('leadership expect independence')
    expect(review).toContain('version 1')
    const rewrite = writingDetail(
      input({
        state: 'writing',
        revision: 2,
        questions: [question],
        facts: { text: question },
      }),
      2,
    )
    expect(rewrite).not.toContain('leadership expect independence')
  })

  it('keeps write and review details short and free of restatements', () => {
    const write = writingDetail(input({ state: 'writing', revision: 2 }), 2)
    expect(write).not.toContain('one report')
    const review = reviewingDetail(input({ state: 'reviewing' }), 2)
    expect(review).not.toContain('looking for claims the sources do not carry')
  })
})
