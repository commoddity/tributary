import { describe, expect, it } from 'vitest'

import { flavourKey, flavourLines } from './research-flavour'

describe('research-flavour', () => {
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

  it('grounds lines in the plan’s real concepts, works, relations, and question', () => {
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
    expect(planning).toContain('Capital, Volume I')

    const searching = flavourLines('searching', ctx).join(' ')
    expect(searching).toContain('socialisation of labour')

    const reading = flavourLines('reading', ctx).join(' ')
    expect(reading).toContain('Capital, Volume I')
    expect(reading).toContain('socialisation of labour')

    const reviewing = flavourLines('reviewing', ctx).join(' ')
    expect(reviewing).toContain('socialisation of labour')
  })

  it('never invents a work when the plan names none', () => {
    const plan = { concepts: [{ term: 'value-form', kind: 'concept' }] }
    const lines = flavourLines('reading', { plan }).join(' ')
    expect(lines).toContain('value-form')
    expect(lines).not.toContain('Capital')
  })
})
