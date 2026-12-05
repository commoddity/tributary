import { describe, expect, it } from 'vitest'

import { splitResearchNotes } from './research-notes'

describe('splitResearchNotes', () => {
  it('leaves an answer that does not end in a note', () => {
    const content = 'The rate falls [1].\n\nLimit is discussed above.'
    expect(splitResearchNotes(content)).toEqual({ body: content, notes: [] })
  })

  it('lifts a trailing limit and a disagreement, and keeps the argument', () => {
    const got = splitResearchNotes(
      'The rate falls as labour becomes more productive [1].\n\nDisagreement: one side holds the fall is the crisis [2].\n\nLimit: nothing here dates the first use [3].\n',
    )
    expect(got.body).toBe('The rate falls as labour becomes more productive [1].')
    expect(got.notes).toEqual([
      { kind: 'disagreement', text: 'one side holds the fall is the crisis [2].' },
      { kind: 'limit', text: 'nothing here dates the first use [3].' },
    ])
  })
})
