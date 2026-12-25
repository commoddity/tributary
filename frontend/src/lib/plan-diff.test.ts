import { describe, expect, it } from 'vitest'

import type { ResearchJob } from './research'
import {
  applyPlanDiff,
  eventFactsFromProgress,
  flowPassageKey,
  mergeFlowPassages,
  planSourceCount,
  reducePlanStage,
  runningRevisionNumber,
  runningResearchState,
  sourceConceptID,
  subQuestionDoneKey,
  terminalResearchState,
  emptyPlanStage,
} from './plan-diff'

function jobWith(overrides: Partial<ResearchJob['plan']> = {}): ResearchJob {
  return {
    id: 'job-1',
    question: 'What changed?',
    state: 'awaiting_review',
    method: 'literature-review',
    plan: {
      version: 'v1',
      method: 'literature-review',
      sub_questions: [
        { id: 'sq1', text: 'Which chapters?', rationale: 'First' },
        { id: 'sq2', text: 'What tensions?', rationale: 'Second' },
      ],
      concepts: [
        { id: 'c_work', term: 'River Notes', kind: 'work' },
        { id: 'c_idea', term: 'Narrowing', kind: 'concept' },
      ],
      relations: [
        { from: 'c_idea', to: 'c_work', relation: 'expresses', why: 'Shapes' },
      ],
      ...overrides,
    },
  }
}

describe('plan diff', () => {
  it('returns null when a change touches no plan field', () => {
    expect(applyPlanDiff(jobWith(), {
      method: '',
      addedSources: [],
      instruction: 'Make it stronger',
    })).toBeNull()
  })

  it('updates only the changed method while preserving everything else', () => {
    const next = applyPlanDiff(jobWith(), {
      method: 'compare-sources',
      addedSources: [],
      instruction: '',
    })
    expect(next?.method).toBe('compare-sources')
    expect(next?.sub_questions).toEqual(jobWith().plan.sub_questions)
    expect(next?.concepts).toEqual(jobWith().plan.concepts)
  })

  it('removes a named source concept and any relation touching it', () => {
    const next = applyPlanDiff(jobWith(), {
      method: '',
      addedSources: [],
      removedSources: [' river notes '],
      instruction: '',
    })
    expect(next?.concepts.map((c) => c.term)).toEqual(['Narrowing'])
    expect(next?.relations).toEqual([])
  })

  it('adds a source concept with a safe slug and avoids collisions', () => {
    const job = jobWith({
      concepts: [{ id: 'work_river_notes', term: 'Other', kind: 'work' }],
    })
    const next = applyPlanDiff(job, {
      method: '',
      addedSources: ['River Notes', 'River Notes'],
      instruction: '',
    })
    const added = next?.concepts.filter((c) => c.added_by_reader)
    expect(added?.map((c) => c.id)).toEqual(['work_river_notes_2'])
    expect(added?.[0]?.kind).toBe('work')
  })

  it('does not duplicate an existing concept when adding the same work', () => {
    const next = applyPlanDiff(jobWith(), {
      method: '',
      addedSources: ['river notes'],
      instruction: '',
    })
    expect(next?.concepts).toHaveLength(2)
  })

  it('replaces or appends sub-questions while keeping known served fields', () => {
    const next = applyPlanDiff(jobWith(), {
      method: '',
      addedSources: [],
      instruction: '',
      subQuestions: [
        { id: 'sq1', text: 'Rewritten first' },
        { id: 'sq3', text: 'Brand new', rationale: 'Added' },
      ],
    })
    expect(next?.sub_questions).toEqual([
      { id: 'sq1', text: 'Rewritten first', rationale: 'First' },
      { id: 'sq3', text: 'Brand new', rationale: 'Added' },
    ])
  })

  it('treats a skeleton or scope-only focus switch as a direct write', () => {
    const withSkeleton = applyPlanDiff(jobWith(), {
      method: '',
      addedSources: [],
      instruction: '',
      skeleton: {
        concepts: [{ id: 'x', term: 'X', kind: 'concept' }],
        relations: [],
      },
    })
    expect(withSkeleton?.concepts).toEqual([{ id: 'x', term: 'X', kind: 'concept' }])
    const withFocus = applyPlanDiff(jobWith(), {
      method: '',
      addedSources: [],
      instruction: '',
      focusOnly: true,
    })
    expect(withFocus?.focus_only).toBe(true)
  })

  it('keeps the served excluded works when the change omits exclusions', () => {
    const next = applyPlanDiff(jobWith({ excluded_works: ['Old Book'] }), {
      method: 'compare-sources',
      addedSources: [],
      instruction: '',
    })
    expect(next?.excluded_works).toEqual(['Old Book'])
  })

  it('generates unique concept ids for a title', () => {
    expect(sourceConceptID('The River!', [])).toBe('work_the_river')
    expect(sourceConceptID('The River!', [{ id: 'work_the_river' }])).toBe('work_the_river_2')
  })
})

describe('plan source count', () => {
  it('counts work concepts net of pending removals and additions, ignoring actors and ideas', () => {
    expect(planSourceCount({
      concepts: [
        { id: 'a', term: 'Keep', kind: 'work' },
        { id: 'b', term: 'Gone', kind: 'actor' },
        { id: 'c', term: 'Idea', kind: 'concept' },
      ],
      pendingAdded: ['New Work', 'keep'],
      pendingRemoved: ['gone'],
    })).toBe(2)
  })

  it('counts additions that are not already held', () => {
    expect(planSourceCount({
      concepts: [],
      pendingAdded: ['A', 'a', 'B'],
      pendingRemoved: [],
    })).toBe(2)
  })
})

describe('plan stage reducer', () => {
  it('adds a title and kind, then removes it when un-staged', () => {
    const added = reducePlanStage(emptyPlanStage(), { type: 'add', title: 'Book One', kind: 'Book' })
    expect(added.added).toEqual(['Book One'])
    expect(added.kinds).toEqual({ 'book one': 'book' })
    const removed = reducePlanStage(added, { type: 'remove', title: 'book one' })
    expect(removed.added).toEqual([])
    expect(removed.kinds).toEqual({})
  })

  it('moves a staged addition to exclusions and back, preserving exclusions until toggled', () => {
    const withAdd = reducePlanStage(emptyPlanStage(), { type: 'add', title: 'Book One', kind: 'book' })
    const excluded = reducePlanStage(withAdd, { type: 'toggle-exclusion', title: 'Book One' })
    expect(excluded.added).toEqual([])
    expect(excluded.excluded).toEqual(['Book One'])
    expect(excluded.kinds).toEqual({})
    const restored = reducePlanStage(excluded, { type: 'toggle-exclusion', title: 'Book One' })
    expect(restored.excluded).toEqual([])
  })

  it('toggling exclusion of an already-removed work switches to exclusion', () => {
    const removed = reducePlanStage(emptyPlanStage(), { type: 'remove', title: 'Book One' })
    expect(removed.removed).toEqual(['Book One'])
    const excluded = reducePlanStage(removed, { type: 'toggle-exclusion', title: 'Book One' })
    expect(excluded.excluded).toEqual(['Book One'])
    expect(excluded.removed).toEqual(['Book One'])
    const back = reducePlanStage(excluded, { type: 'toggle-exclusion', title: 'Book One' })
    expect(back.excluded).toEqual([])
  })

  it('focus-only is set and cleared', () => {
    const on = reducePlanStage(emptyPlanStage(), { type: 'focus-only', value: true })
    expect(on.focusOnly).toBe(true)
    const off = reducePlanStage(on, { type: 'focus-only', value: false })
    expect(off.focusOnly).toBe(false)
  })

  it('never mutates the snapshot passed in', () => {
    const snapshot = emptyPlanStage()
    const next = reducePlanStage(snapshot, { type: 'add', title: 'X', kind: 'book' })
    expect(snapshot.added).toEqual([])
    expect(next.added).toEqual(['X'])
  })
})

describe('research state helpers', () => {
  it('recognises active and terminal states', () => {
    for (const state of ['planning', 'harvesting', 'writing', 'reviewing']) {
      expect(runningResearchState(state)).toBe(true)
      expect(terminalResearchState(state)).toBe(false)
    }
    for (const state of ['awaiting_review', 'done', 'failed', 'cancelled']) {
      expect(terminalResearchState(state)).toBe(true)
      expect(runningResearchState(state)).toBe(false)
    }
  })

  it('extracts defined progress facts and drops unknown fields', () => {
    const facts = eventFactsFromProgress({
      phase: 'reading',
      text: 'Reading',
      reading: 3,
      passages: [{ title: 'A', text: 'body', chunk_id: 12 }],
      flavour: ['One'],
      flavour_key: 'reading',
    })
    expect(facts).toMatchObject({
      phase: 'reading',
      text: 'Reading',
      reading: 3,
      flavour: ['One'],
      flavour_key: 'reading',
    })
    expect(facts.query).toBeUndefined()
  })

  it('derives sub-question done keys from id or index', () => {
    expect(subQuestionDoneKey({ sub_question: 'sq1' })).toBe('sq1')
    expect(subQuestionDoneKey({ sub_question_index: 3 })).toBe('index-3')
    expect(subQuestionDoneKey({})).toBe('')
  })

  it('computes the report revision across rounds and review states', () => {
    expect(runningRevisionNumber({ stored: 0, reviewRounds: 0, state: 'harvesting' })).toBe(1)
    expect(runningRevisionNumber({ stored: 2, reviewRounds: 1, state: 'reviewing' })).toBe(2)
    expect(runningRevisionNumber({ stored: 2, reviewRounds: 1, state: 'writing' })).toBe(3)
    expect(runningRevisionNumber({ stored: 3, reviewRounds: 2, state: 'done' })).toBe(3)
  })
})

describe('flow passage queue', () => {
  it('deduplicates by chunk id and by title/text fallback', () => {
    const first = [{ title: 'A', text: 'one', chunk_id: 7 }]
    const merged = mergeFlowPassages(first, [
      { title: 'A', text: 'different text', chunk_id: 7 },
      { title: ' B ', text: 'two' },
    ])
    expect(merged).toHaveLength(2)
    expect(flowPassageKey({ title: ' B ', text: 'two' })).toBe('b\u0000two')
    const again = mergeFlowPassages(merged, [{ title: 'b', text: 'two' }])
    expect(again).toHaveLength(2)
  })
})
