import { describe, expect, it } from 'vitest'

import { excerptAround, locate } from './excerpt'

const paragraph =
  'The first sentence sets the scene. ' +
  'The approach should be treated as a set of tools: concrete analysis of concrete conditions, tested and refined through real historical practice. ' +
  'The final sentence closes the paragraph.'

describe('locate', () => {
  it('finds an exact span', () => {
    const span = locate('alpha beta gamma', 'beta')
    expect(span).toEqual({ start: 6, end: 10 })
  })

  it('finds a span whose quote marks differ', () => {
    const text = 'He called it “the method” plainly.'
    expect(locate(text, 'the method')).not.toBeNull()
  })

  it('survives a collapsed double space', () => {
    const text = 'one two   three'
    expect(locate(text, 'two three')).not.toBeNull()
  })

  it('returns null for a quote that is not there', () => {
    expect(locate('alpha beta', 'delta')).toBeNull()
  })

  it('returns null for empty input', () => {
    expect(locate('', 'x')).toBeNull()
    expect(locate('x', '  ')).toBeNull()
  })
})

describe('excerptAround', () => {
  it('marks the quote and keeps the surrounding paragraph', () => {
    const got = excerptAround(paragraph, 'concrete analysis of concrete conditions')
    expect(got.mark).toContain('concrete analysis of concrete conditions')
    expect(got.before.length).toBeGreaterThan(0)
    expect(got.after.length).toBeGreaterThan(0)
    expect(got.before + got.mark + got.after).toContain('The first sentence sets the scene.')
  })

  it('snaps to a sentence boundary rather than mid-clause', () => {
    const got = excerptAround(paragraph, 'concrete analysis', 20)
    // Whatever the pad, the window must begin where a sentence begins, not in
    // the middle of one.
    const at = paragraph.indexOf(got.before)
    const lead = paragraph.slice(0, at)
    expect(lead === '' || /[.!?]["'”’)]*\s+$/.test(lead)).toBe(true)
    expect(got.mark).toBe('concrete analysis')
  })

  it('does not exceed the padded window for a long document', () => {
    const long = `${'padding sentence here. '.repeat(400)}the target phrase sits in the middle. ${'more padding sentence. '.repeat(400)}`
    const got = excerptAround(long, 'the target phrase')
    expect(got.mark).toBe('the target phrase')
    // Two pads plus the quote, with slack for sentence snapping.
    expect(got.before.length + got.after.length).toBeLessThan(1400)
  })

  it('falls back to unmarked text when the quote is absent', () => {
    const got = excerptAround(paragraph, 'not present at all')
    expect(got.mark).toBe('')
    expect(got.before).toContain('The first sentence sets the scene.')
  })

  it('returns empty parts for empty text', () => {
    expect(excerptAround('', 'x')).toEqual({ before: '', mark: '', after: '' })
  })
})
