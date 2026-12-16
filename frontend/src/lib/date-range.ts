import { CalendarDate } from '@internationalized/date'

/** Day is one calendar day, so a date field, a range and a summary agree on the type. */
export type Day = CalendarDate

/**
 * firstYear is as far back as a period may reach. The library's own holdings begin in the
 * nineteenth century, and a reader dating a period should not have to page to them.
 */
export const firstYear = 1700

/** lastYear is the far end of the picker: next year, so a work announced but not published
 * yet still has a field that reaches it. */
export const lastYear = new Date().getFullYear() + 1

/**
 * rangeBounds turns the picked days into the create's timestamps: the lower starts
 * its day, the upper ends its, so 23:00 on the last day is still inside the period.
 */
export function rangeBounds(from: Day, to: Day): { after: string; before: string } {
  return {
    after: startOfDay(from),
    before: endOfDay(to),
  }
}

function startOfDay(value: Day): string {
  return new Date(value.year, value.month - 1, value.day, 0, 0, 0, 0).toISOString()
}

function endOfDay(value: Day): string {
  return new Date(value.year, value.month - 1, value.day, 23, 59, 59, 999).toISOString()
}

/** rangeProblem is the sentence that blocks a save, or empty when the days are usable. */
export function rangeProblem(from: Day | null, to: Day | null): string {
  if (from === null) return 'Choose the first year of the period.'
  if (to === null) return 'Choose the last year of the period.'
  if (from.compare(to) > 0) return 'The period ends before it begins.'
  return ''
}

/** rangeSummary is the line the strip carries for a chosen period. */
export function rangeSummary(from: Day, to: Day): string {
  return `${from.year}–${to.year}`
}

/**
 * dayOf reads a stored instant as the calendar day it names in the reader's own
 * zone, not the UTC one, which would name yesterday west of Greenwich.
 */
export function dayOf(iso: string | undefined): Day | null {
  if (iso === undefined || iso.trim() === '') return null
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return null
  return new CalendarDate(parsed.getFullYear(), parsed.getMonth() + 1, parsed.getDate())
}
