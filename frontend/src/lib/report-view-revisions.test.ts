import { describe, expect, it } from 'vitest'

import { mergeRevisions } from './report-view'

describe('mergeRevisions', () => {
  it('counts the highest round the job reached', () => {
    expect(mergeRevisions([{ rounds: 1 }, { rounds: 2 }, { rounds: 2 }]).rounds).toBe(2)
  })

  it('lists the same item once, however many rounds reported it', () => {
    const got = mergeRevisions([
      { rounds: 1, unresolved: ['A gap about the second chapter.', 'a claim'] },
      { rounds: 2, unresolved: ['a gap about the second chapter.', 'one more'] },
    ])
    expect(got.unresolved).toEqual([
      'A gap about the second chapter.',
      'a claim',
      'one more',
    ])
  })

  it('leaves a failed turn out, because a failure is not a revision', () => {
    const got = mergeRevisions([{ rounds: 2, unresolved: ['a gap'] }, { failed: true }])
    expect(got.unresolved).toEqual(['a gap'])
    expect(got.rounds).toBe(2)
  })

  it('reports nothing for a job that wrote no round', () => {
    expect(mergeRevisions([])).toEqual({ rounds: 0, unresolved: [] })
    expect(mergeRevisions([{ failed: true }])).toEqual({ rounds: 0, unresolved: [] })
  })
})
