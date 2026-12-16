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

  const reduced = 'this answer read 12 of the report\'s 57 cited passages; the rest were left out for length, so an absence here is not evidence about the report.'

  it('lifts a reduced-set line on its own', () => {
    const got = splitResearchNotes(`The rate falls [1].\n\nLimit: ${reduced}`)
    expect(got.body).toBe('The rate falls [1].')
    expect(got.notes).toEqual([{ kind: 'limit', text: reduced }])
  })

  it('keeps the answer\'s own notes beside the reduced-set line', () => {
    const got = splitResearchNotes(
      `The rate falls [1].\n\nDisagreement: one side holds the fall is the crisis [2].\n\nLimit: nothing here dates the first use [3].\n\nLimit: ${reduced}\n`,
    )
    expect(got.body).toBe('The rate falls [1].')
    expect(got.notes).toEqual([
      { kind: 'disagreement', text: 'one side holds the fall is the crisis [2].' },
      { kind: 'limit', text: 'nothing here dates the first use [3].' },
      { kind: 'limit', text: reduced },
    ])
  })
})
