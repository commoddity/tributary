import { beforeEach, describe, expect, it } from 'vitest'

import { flavourKey, flavourLines, resetFlavourHistory } from './research-flavour'

describe('research-flavour', () => {
  beforeEach(() => {
    resetFlavourHistory()
  })

  it('keys harvesting flavour to the live substep, not just the state', () => {
    expect(flavourKey('harvesting', 'searching', 1)).toBe('searching')
    expect(flavourKey('harvesting', 'shortlisting', 1)).toBe('shortlisting')
    expect(flavourKey('harvesting', 'reading', 1)).toBe('reading')
    expect(flavourKey('harvesting', '', 1)).toBe('harvesting')
  })

  it('separates a rewrite from a first draft', () => {
    expect(flavourKey('writing', '', 1)).toBe('writing')
    expect(flavourKey('writing', '', 2)).toBe('rewriting')
  })

  it('returns no flavour for a finished or failed job', () => {
    expect(flavourKey('done', '', 1)).toBe('')
    expect(flavourKey('failed', '', 1)).toBe('')
    expect(flavourLines('')).toEqual([])
  })

  it('gives every phase at least two rotating lines', () => {
    for (const state of ['planning', 'harvesting', 'writing', 'reviewing', 'switching', 'editing']) {
      const key = flavourKey(state, '', 1)
      expect(flavourLines(key).length).toBeGreaterThanOrEqual(2)
    }
    for (const phase of ['searching', 'shortlisting', 'reading']) {
      expect(flavourLines(flavourKey('harvesting', phase, 1)).length).toBeGreaterThanOrEqual(2)
    }
  })

  it('keeps searching flavour about the catalogue, not about reading full texts', () => {
    const lines = flavourLines('searching').join(' ').toLowerCase()
    expect(lines).toContain('catalogue')
    expect(lines).not.toContain('in full')
  })

  it('grounds lines in the plan’s real concepts, works, and relations', () => {
    const plan = {
      concepts: [
        { term: 'socialisation of labour', kind: 'concept' },
        { term: 'organic composition of capital', kind: 'concept' },
        { term: 'Capital, Volume I', kind: 'work' },
      ],
      relations: [
        {
          from: 'socialisation of labour',
          to: 'organic composition of capital',
          relation: 'determines',
          sentence: 'socialisation of labour determines organic composition of capital',
        },
      ],
    }
    const ctx = { plan, questions: ['How does labour become capital?'], finished: 0 }
    const planning = flavourLines('planning', ctx).join(' ')
    expect(planning).toContain('socialisation of labour')
    expect(planning).toContain('organic composition of capital')

    const searching = flavourLines('searching', ctx).join(' ')
    expect(searching).toContain('socialisation of labour')

    const reading = flavourLines('reading', ctx).join(' ')
    expect(reading).toContain('Capital, Volume I')
    expect(reading).toContain('socialisation of labour')

    const reviewing = flavourLines('reviewing', ctx).join(' ')
    expect(reviewing).toContain('socialisation of labour')
  })

  it('never inserts the question or its sub-questions into a line', () => {
    const plan = {
      concepts: [
        { term: 'reunification', kind: 'concept' },
        { term: 'socialist transformation', kind: 'concept' },
        { term: 'the south', kind: 'place' },
      ],
      relations: [{ from: 'reunification', to: 'socialist transformation', relation: 'drives' }],
    }
    const question = 'How did the Vietnam War end, and what did reunification mean for the south?'
    const lines = flavourLines('planning', {
      plan,
      question,
      questions: ['How did the Vietnam War end for the south?'],
    })
    for (const line of lines) {
      expect(line).not.toContain('Vietnam War')
      expect(line).not.toContain('Vietnam')
      expect(line).not.toContain('How did')
    }
    expect(lines.some((line) => line.includes('reunification'))).toBe(true)
    expect(lines.some((line) => line.includes('socialist transformation'))).toBe(true)
  })

  it('has a large pool per stage with natural punctuation', () => {
    for (const key of ['searching', 'shortlisting', 'reading', 'harvesting', 'writing', 'rewriting', 'reviewing'] as const) {
      const lines = flavourLines(key)
      expect(lines.length).toBeGreaterThanOrEqual(15)
      for (const line of lines) {
        expect(line.endsWith('…')).toBe(false)
        expect(line.endsWith('.')).toBe(false)
      }
    }
    for (const key of ['planning', 'switching', 'editing'] as const) {
      const lines = flavourLines(key)
      expect(lines.length).toBeGreaterThanOrEqual(4)
      expect(lines.length).toBeLessThanOrEqual(6)
      for (const line of lines) {
        expect(line.endsWith('…')).toBe(false)
        expect(line.endsWith('.')).toBe(false)
      }
    }
  })

  it('never invents a work when the plan names none', () => {
    const plan = { concepts: [{ term: 'value-form', kind: 'concept' }] }
    const lines = flavourLines('reading', { plan }).join(' ')
    expect(lines).toContain('value-form')
    expect(lines).not.toContain('Capital')
  })

  it('never quotes an actor as a work or keeps a parenthetical alias', () => {
    const plan = {
      concepts: [
        { id: 'c1', term: 'Houthi movement (Ansar Allah)', kind: 'actor' },
        { id: 'c2', term: 'Red Sea shipping', kind: 'concept' },
        { id: 'c3', term: 'Capital, Volume I', kind: 'work' },
      ],
      relations: [
        { from: 'c1', to: 'c2', relation: 'threatens', sentence: 'the Houthi movement threatens Red Sea shipping' },
      ],
    }
    for (const key of ['planning', 'searching', 'shortlisting', 'reading', 'harvesting', 'writing', 'rewriting', 'reviewing'] as const) {
      const lines = flavourLines(key, { plan })
      for (const line of lines) {
        expect(line).not.toContain('(Ansar Allah)')
        expect(line).not.toContain("'Houthi movement'")
      }
    }
    const planning = flavourLines('planning', { plan }).join(' ')
    expect(planning).toContain('Houthi movement')
    expect(planning).not.toContain("'Houthi movement")
  })

  it('rotates to a fresh starting line on each selection for the same job', () => {
    const ctx = { question: 'How did the Vietnam War end?' }
    const first = flavourLines('planning', ctx)[0]
    const second = flavourLines('planning', ctx)[0]
    expect(second).not.toBe(first)
  })
})
