import { kindLabel } from './kind-label'
import { methodLabel } from './method-label'

/** NewsMode is the three-way news choice: every outlet, only those marked as
 * journalism, or neither. A boolean could not hold the middle one. */
export type NewsMode = 'all' | 'only' | 'exclude'

/** newsModeOf reads a stored scope, falling back to the old boolean. */
export function newsModeOf(scope: { news_mode?: string; include_journalism?: boolean }): NewsMode {
  if (scope.news_mode === 'only' || scope.news_mode === 'exclude') {
    return scope.news_mode
  }
  return scope.include_journalism === false ? 'exclude' : 'all'
}

/** Day is the part of a date a scope sentence names: the years, not the instant. */
export type Day = { year: number }

/** ScopeChoice is the saved answer to the research setup, in the shape the summary names. */
export type ScopeChoice = {
  method: string
  /** selectedKinds are the kinds the reader kept on. */
  selectedKinds: string[]
  /** offerableKinds are the kinds the library actually holds, so the default can be named. */
  offerableKinds: string[]
  newsMode: NewsMode
  works: string[]
  /** focusOnly says the works are the whole shelf rather than an addition to it. */
  focusOnly?: boolean
  /** from and to bound a chosen period; both absent under All time. */
  from?: Day | null
  to?: Day | null
}

/** scopeSummary names in one line what a question will read, omitting every default. */
export function scopeSummary(choice: ScopeChoice): string {
  const parts: string[] = []
  if (choice.method !== '') {
    parts.push(methodLabel(choice.method))
  }
  const held = choice.selectedKinds.filter((kind) => choice.offerableKinds.includes(kind))
  if (choice.offerableKinds.length > 0 && held.length !== choice.offerableKinds.length) {
    const labels = held.map(kindLabel)
    if (labels.length === 0) {
      parts.push('No media types')
    } else if (labels.length === 1) {
      parts.push(`${labels[0]} only`)
    } else {
      parts.push(labels.join(', '))
    }
  }
  if (choice.newsMode === 'exclude') {
    parts.push('News excluded')
  }
  if (choice.newsMode === 'only') {
    parts.push('News only')
  }
  // The words "only" are the whole difference between a shelf and an addition, and
  // the collapsed strip is the last place the reader sees the choice before asking.
  if (choice.works.length === 1) {
    parts.push(choice.focusOnly === true ? '1 work only' : '1 work')
  } else if (choice.works.length > 1) {
    parts.push(choice.focusOnly === true ? `${choice.works.length} works only` : `${choice.works.length} works`)
  }
  // A period is named only when one was chosen: "All time" says nothing a reader who
  // did not narrow anything needs to read back.
  if (choice.from && choice.to) {
    parts.push(`${choice.from.year}–${choice.to.year}`)
  }
  return parts.join(', ')
}
