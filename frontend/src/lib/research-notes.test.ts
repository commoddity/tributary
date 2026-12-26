import { describe, expect, it } from 'vitest'

import { readDisagreementPairs, splitResearchNotes } from './research-notes'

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

  it('reads a two-line disagreement as one pair with a side on each', () => {
    const got = splitResearchNotes(
      'The rate falls [1].\n\nDisagreement A: need supplants distribution by labour [2]\nDisagreement B: work is the sole distributive method [3]',
    )
    expect(got.notes).toEqual([
      { kind: 'disagreement', side: 'a', text: 'need supplants distribution by labour [2]' },
      { kind: 'disagreement', side: 'b', text: 'work is the sole distributive method [3]' },
    ])
  })
})

describe('readDisagreementPairs', () => {
  const pair = splitResearchNotes(
    'Body [1].\n\nDisagreement A: need supplants labour [2]\nDisagreement B: work is the sole method [3]',
  ).notes

  it('builds the same contradiction a report carries', () => {
    const got = readDisagreementPairs(pair)
    expect(got.rest).toEqual([])
    expect(got.pairs).toEqual([
      {
        claim_a: 'need supplants labour',
        evidence_a: 2,
        extra_a: [],
        claim_b: 'work is the sole method',
        evidence_b: 3,
        extra_b: [],
        note: '',
      },
    ])
  })

  it('keeps every citation on a side, not just the first', () => {
    const notes = splitResearchNotes(
      'Body [1].\n\nDisagreement A: need supplants labour [2][4]\nDisagreement B: work is the sole method [3]',
    ).notes
    const [built] = readDisagreementPairs(notes).pairs
    expect(built?.extra_a).toEqual([4])
  })

  it('leaves a pair resting on identical passages as prose', () => {
    const notes = splitResearchNotes(
      'Body [1].\n\nDisagreement A: it rose [2]\nDisagreement B: it fell [2]',
    ).notes
    const got = readDisagreementPairs(notes)
    expect(got.pairs).toEqual([])
    expect(got.rest).toHaveLength(2)
  })

  it('leaves an uncited side as prose', () => {
    const notes = splitResearchNotes(
      'Body [1].\n\nDisagreement A: it rose\nDisagreement B: it fell [3]',
    ).notes
    expect(readDisagreementPairs(notes).pairs).toEqual([])
  })

  it('leaves a lone single-line disagreement as prose', () => {
    const notes = splitResearchNotes('Body [1].\n\nDisagreement: the sides differ [2]').notes
    const got = readDisagreementPairs(notes)
    expect(got.pairs).toEqual([])
    expect(got.rest).toHaveLength(1)
  })
})
