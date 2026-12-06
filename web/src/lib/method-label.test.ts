// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'

import { methodHint, methodLabel } from './method-label'

describe('methodLabel', () => {
  it('turns a slug into a phrase', () => {
    // The loader keys method files by slug, and the slug reached the page: a
    // reader was asked to choose between identifiers rather than between things
    // they might want done.
    expect(methodLabel('literature-review')).toBe('Literature Review')
    expect(methodLabel('compare-sources')).toBe('Compare Sources')
    expect(methodLabel('build-a-timeline')).toBe('Build A Timeline')
  })

  it('handles underscores and stray spacing', () => {
    expect(methodLabel('  compare_sources  ')).toBe('Compare Sources')
  })

  it('leaves an already-capitalised name alone', () => {
    expect(methodLabel('Literature Review')).toBe('Literature Review')
  })

  it('falls back to the input rather than rendering nothing', () => {
    expect(methodLabel('')).toBe('')
    expect(methodLabel('   ')).toBe('   ')
  })
})

describe('methodHint', () => {
  it('prefers when_to_use, which is what the tooltip is for', () => {
    expect(
      methodHint({
        description: 'Survey the corpus on one question.',
        when_to_use: 'The question needs the range of positions.',
      }),
    ).toBe('The question needs the range of positions.')
  })

  it('falls back to the description when there is no when_to_use', () => {
    // One useful sentence beats an empty tooltip.
    expect(methodHint({ description: 'Set two sources beside each other.' })).toBe(
      'Set two sources beside each other.',
    )
  })

  it('returns empty when the method carries neither', () => {
    // The caller then shows no tooltip at all rather than an empty one.
    expect(methodHint({})).toBe('')
    expect(methodHint({ description: '   ', when_to_use: '  ' })).toBe('')
  })
})
