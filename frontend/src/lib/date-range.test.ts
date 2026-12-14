import { describe, expect, it } from 'vitest'
import { CalendarDate } from '@internationalized/date'

import { rangeBounds, rangeProblem, rangeSummary } from './date-range'

describe('rangeBounds', () => {
  it('starts at the first day and ends at the last day', () => {
    const bounds = rangeBounds(new CalendarDate(2010, 3, 1), new CalendarDate(2020, 6, 30))
    const after = new Date(bounds.after)
    const before = new Date(bounds.before)
    expect([after.getFullYear(), after.getMonth(), after.getDate()]).toEqual([2010, 2, 1])
    expect([after.getHours(), after.getMinutes()]).toEqual([0, 0])
    expect([before.getFullYear(), before.getMonth(), before.getDate()]).toEqual([2020, 5, 30])
    expect(before.getHours()).toBe(23)
  })

  it('keeps a work published late on the last day inside the range', () => {
    const bounds = rangeBounds(new CalendarDate(2010, 3, 1), new CalendarDate(2020, 6, 30))
    expect(new Date('2020-06-30T23:30:00Z').getTime()).toBeLessThanOrEqual(new Date(bounds.before).getTime())
  })
})

describe('rangeProblem', () => {
  it('asks for the missing end rather than naming both', () => {
    expect(rangeProblem(new CalendarDate(2010, 1, 1), null)).toContain('last year')
    expect(rangeProblem(null, new CalendarDate(2020, 1, 1))).toContain('first year')
  })

  it('refuses a period that ends before it begins', () => {
    const problem = rangeProblem(new CalendarDate(2020, 1, 1), new CalendarDate(2010, 1, 1))
    expect(problem).toContain('ends before it begins')
  })

  it('passes a usable period', () => {
    expect(rangeProblem(new CalendarDate(2010, 1, 1), new CalendarDate(2020, 1, 1))).toBe('')
  })
})

describe('rangeSummary', () => {
  it('reads as a year span', () => {
    expect(rangeSummary(new CalendarDate(2010, 1, 1), new CalendarDate(2020, 1, 1))).toBe('2010–2020')
  })
})
