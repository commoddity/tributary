import { describe, expect, it } from 'vitest'

import { citedWorks, compareQuestion, comparisonHint, comparisonQuestion } from './follow-up'

/**
 * A report's cited works are what the compare section offers.
 *
 * Distinct by document, not by citation: a book cited from nine passages is one
 * work a reader can pick, and listing it nine times would make the picker read as
 * nine sources.
 */
describe('citedWorks', () => {
  const citations = [
    { n: 1, document_id: 42, title: 'A Cited Book', kind: 'book' },
    { n: 2, document_id: 42, title: 'A Cited Book', kind: 'book' },
    { n: 3, document_id: 99, title: 'A Cited Article', kind: 'article' },
    { n: 4, document_id: 77, title: 'A Second Article', kind: 'article' },
    { n: 5, title: 'A citation with no document id' },
  ]

  it('deduplicates by document and keeps the first number', () => {
    const works = citedWorks(citations)
    expect(works).toHaveLength(3)
    expect(works[0]).toEqual({
      documentId: 42, title: 'A Cited Book', kind: 'book', firstN: 1,
    })
  })

  it('drops a citation that names no document, because it cannot be picked', () => {
    expect(citedWorks(citations).some((w) => w.title.startsWith('A citation'))).toBe(false)
  })

  it('survives an empty list', () => {
    expect(citedWorks([])).toEqual([])
  })
})

describe('compareQuestion', () => {
  it('names the works and asks for both agreement and contradiction', () => {
    const q = compareQuestion(['A Work', 'Another Work', 'Third Work'])
    expect(q).toContain('A Work')
    expect(q).toContain('Another Work')
    expect(q).toContain('Third Work')
    expect(q.toLowerCase()).toContain('agree')
    expect(q.toLowerCase()).toContain('contradict')
  })

  it('reads naturally for exactly two works', () => {
    expect(compareQuestion(['A Work', 'Another Work'])).toContain('A Work and Another Work')
  })
})

/**
 * A comparison is a parameter of the next turn, so nothing is pressed and the line under
 * the pickers is the only thing that says what the turn will do.
 */
describe('comparisonHint', () => {
  it('says nothing until both works are chosen', () => {
    expect(comparisonHint('', '')).toBe('')
    expect(comparisonHint('A Work', '')).toBe('')
    expect(comparisonHint('', 'Another Work')).toBe('')
  })

  it('names both works once the pair is set', () => {
    const hint = comparisonHint('A Work', 'Another Work')
    expect(hint).toContain('A Work')
    expect(hint).toContain('Another Work')
    expect(hint).toContain('next research turn')
  })
})

describe('comparisonQuestion', () => {
  it('keeps what the reader typed', () => {
    expect(comparisonQuestion('Which one explains it?', ['A Work', 'Another Work'])).toBe(
      'Which one explains it?',
    )
  })

  // Setting a pair and pressing send with nothing typed still has to be a question: the
  // comparison is the question.
  it('asks the standard comparison when nothing was typed', () => {
    expect(comparisonQuestion('   ', ['A Work', 'Another Work'])).toBe(
      compareQuestion(['A Work', 'Another Work']),
    )
  })

  it('does not invent a comparison from one work', () => {
    expect(comparisonQuestion('', ['A Work'])).toBe('')
  })
})
