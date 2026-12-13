// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'

import { METHOD_ORDER, methodLabel, orderMethods } from './method-label'

describe('methodLabel', () => {
  it('turns a slug into a phrase', () => {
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

describe('orderMethods', () => {
  it('puts the default method first, then the other shipped ones', () => {
    const alphabetical = [
      { name: 'build-a-timeline' },
      { name: 'compare-sources' },
      { name: 'literature-review' },
    ]
    expect(orderMethods(alphabetical).map((m) => m.name)).toEqual(METHOD_ORDER)
  })

  it('keeps an operator method after the shipped ones, by name', () => {
    const methods = [
      { name: 'timeline-plus' },
      { name: 'literature-review' },
      { name: 'compare-sources' },
      { name: 'build-a-timeline' },
      { name: 'annotated-bibliography' },
    ]
    expect(orderMethods(methods).map((m) => m.name)).toEqual([
      'literature-review',
      'compare-sources',
      'build-a-timeline',
      'annotated-bibliography',
      'timeline-plus',
    ])
  })

  it('leaves the caller\'s list alone', () => {
    const methods = [{ name: 'build-a-timeline' }, { name: 'literature-review' }]
    orderMethods(methods)
    expect(methods[0]?.name).toBe('build-a-timeline')
  })
})
