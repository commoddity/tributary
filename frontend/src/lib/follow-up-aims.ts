import type { ReportContradiction } from './report-view'

export const DISAGREEMENT_AIM_PREFIX = 'Resolve the disagreement over'

export const FOLLOW_UP_AIMS_MAX = 12

export type AimKind = 'disagreement' | 'open_question'

/** aimKind classifies a staged aim string so the composer and writer know which
 * follow-up shape it asks for. */
export function aimKind(aim: string): AimKind {
  return aim.trimStart().startsWith('Resolve the disagreement') ? 'disagreement' : 'open_question'
}

/** agreementSubject names a disagreement for its card heading: the note when the
 * report supplied one, otherwise the first claim trimmed as a fallback subject. */
export function agreementSubject(item: ReportContradiction): string {
  const note = (item.note ?? '').replace(/\s+/g, ' ').trim()
  if (note !== '') return note
  const claim = (item.claim_a ?? '').replace(/\s+/g, ' ').trim()
  const cut = claim.search(/[.;:]/)
  const short = cut > 0 ? claim.slice(0, cut) : claim
  return short.length > 88 ? `${short.slice(0, 85).trimEnd()}…` : short
}

/** disagreementAim turns a disagreement into the staged follow-up aim string. */
export function disagreementAim(item: ReportContradiction): string {
  const subject = agreementSubject(item)
  const claimA = (item.claim_a ?? '').replace(/\s+/g, ' ').trim()
  const claimB = (item.claim_b ?? '').replace(/\s+/g, ' ').trim()
  const lead = subject !== '' ? ` ${subject}` : ''
  return `${DISAGREEMENT_AIM_PREFIX}${lead}: ${claimA} (against ${claimB})`
}
