import { describe, expect, it } from 'vitest'

import { resolveHighlight } from './highlight-span'

describe('resolveHighlight', () => {
  it('prefers stored offsets when the stored span matches the quote', () => {
    const text = 'alpha beta gamma delta'
    const span = resolveHighlight({
      text,
      offset: 100,
      quote: 'beta gamma',
      charStart: 106,
      charEnd: 116,
    })
    expect(span).toEqual({ start: 6, end: 16 })
    expect(text.slice(span!.start, span!.end)).toBe('beta gamma')
  })

  it('falls back to locating the quote when stored offsets cover a wider legacy span', () => {
    const text = 'alpha beta gamma delta'
    const span = resolveHighlight({
      text,
      offset: 0,
      quote: 'beta gamma',
      charStart: 0,
      charEnd: 22,
    })
    expect(span).toEqual({ start: 6, end: 16 })
  })

  it('falls back to the quote when stored offsets are absent', () => {
    const text = 'alpha beta gamma delta'
    const span = resolveHighlight({ text, quote: 'gamma delta' })
    expect(span).toEqual({ start: 11, end: 22 })
  })

  it('returns null when neither offsets nor quote resolve', () => {
    expect(resolveHighlight({ text: 'alpha beta', quote: 'missing' })).toBeNull()
    expect(resolveHighlight({ text: '', quote: 'alpha' })).toBeNull()
  })

  it('converts rune offsets into utf16 indices for astral text', () => {
    const text = '😀 beta gamma'
    const span = resolveHighlight({
      text,
      offset: 0,
      quote: 'beta gamma',
      charStart: 2,
      charEnd: 12,
    })
    expect(span).toEqual({ start: 3, end: 13 })
    expect(text.slice(span!.start, span!.end)).toBe('beta gamma')
  })

  it('clamps offsets partially overlapping the page', () => {
    const text = 'alpha beta gamma'
    const span = resolveHighlight({
      text,
      offset: 0,
      quote: 'beta',
      charStart: 6,
      charEnd: 10,
    })
    expect(span).toEqual({ start: 6, end: 10 })
  })
})
