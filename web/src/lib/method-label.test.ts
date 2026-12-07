// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'

import { methodLabel } from './method-label'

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
