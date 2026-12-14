import { CalendarDate } from '@internationalized/date'

import { firstYear, rangeBounds } from './date-range'

/** Span is the period a question states about itself: two ends, one open, or the whole record. */
export type Span = { from: number; to: number }

/** spanOf reads the period a question states about itself: two years bound both ends, "since
 * 1989" runs to now, "before 1914" runs from the picker's floor, and no year returns null. */
export function spanOf(question: string, now: number = new Date().getFullYear()): Span | null {
  const years = yearsIn(question)
  if (years !== null) return years

  const single = question.match(/\b(1[5-9]\d{2}|20\d{2})\b/)
  if (single === null) return null
  const year = Number(single[1])
  if (!Number.isFinite(year)) return null

  const before = /\b(before|until|til|up to|up until|prior to)\b/i.test(question)
  if (before) return { from: firstYear, to: year }

  // A bare year is only a span when something opens it: "in 1968" is a year, not an arc.
  const opens = /\b(since|after|from|following|post-)\b/i.test(question) || question.includes(`${year}–`)
  if (!opens) return null
  return { from: year, to: Math.max(year, now) }
}

/** yearsIn reads the two four-digit years a question states its period with, in the order
 * they appear. A question about a period names them; one that does not returns nothing. */
export function yearsIn(question: string): Span | null {
  const found = question.match(/\b(1[5-9]\d{2}|20\d{2})\b/g)
  if (found === null || found.length < 2) return null
  const from = Number(found[0])
  const to = Number(found[1])
  if (!Number.isFinite(from) || !Number.isFinite(to)) return null
  const [low, high] = from <= to ? [from, to] : [to, from]
  return { from: low, to: high }
}

/** periodFor turns two years into the bounds a create carries, whole days at each end. */
export function periodFor(years: Span): { after: string; before: string } {
  return rangeBounds(new CalendarDate(years.from, 1, 1), new CalendarDate(years.to, 12, 31))
}
