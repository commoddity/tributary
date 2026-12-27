// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'

import { METHOD_HUES, METHOD_ORDER, methodLabel, methodShowsPlan, methodTint, orderMethods } from './method-label'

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
  it('puts the shipped methods left to right in reading order', () => {
    const alphabetical = [
      { name: 'build-a-timeline' },
      { name: 'compare-sources' },
      { name: 'literature-review' },
      { name: 'simple-retrieval' },
    ]
    expect(orderMethods(alphabetical).map((m) => m.name)).toEqual(METHOD_ORDER)
  })

  it('keeps an operator method after the shipped ones, by name', () => {
    const methods = [
      { name: 'timeline-plus' },
      { name: 'literature-review' },
      { name: 'compare-sources' },
      { name: 'build-a-timeline' },
      { name: 'simple-retrieval' },
      { name: 'annotated-bibliography' },
    ]
    expect(orderMethods(methods).map((m) => m.name)).toEqual([
      'simple-retrieval',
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

describe('METHOD_HUES', () => {
  it('gives each shipped method its own hue', () => {
    expect(METHOD_HUES['literature-review']).toBe('survey')
    expect(METHOD_HUES['compare-sources']).toBe('compare')
    expect(METHOD_HUES['build-a-timeline']).toBe('timeline')
    expect(METHOD_HUES['simple-retrieval']).toBe('retrieval')
    expect(new Set(Object.values(METHOD_HUES)).size).toBe(4)
  })
})

describe('methodTint', () => {
  it('fills a known method in its own hue, text and border', () => {
    expect(methodTint('compare-sources')).toEqual({
      background: 'var(--method-compare)',
      'border-color': 'var(--method-compare-border)',
      color: 'var(--method-compare-text)',
    })
  })

  it('invents no fourth hue for a method it does not know', () => {
    expect(methodTint('systematic-review')).toBeUndefined()
    expect(methodTint('')).toBeUndefined()
  })
})

describe('methodShowsPlan', () => {
  it('hides the plan only for simple retrieval', () => {
    expect(methodShowsPlan('simple-retrieval')).toBe(false)
    expect(methodShowsPlan('literature-review')).toBe(true)
    expect(methodShowsPlan('compare-sources')).toBe(true)
    expect(methodShowsPlan('build-a-timeline')).toBe(true)
    expect(methodShowsPlan('')).toBe(true)
    expect(methodShowsPlan(undefined)).toBe(true)
  })
})
