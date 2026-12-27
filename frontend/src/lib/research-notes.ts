import type { ReportContradiction } from './report-view'

export type ResearchNote = {
  kind: 'limit' | 'disagreement'
  side?: 'a' | 'b'
  text: string
}

const noteLine = /^(Limit|Disagreement)(?: ([AB]))?:\s+(\S.*)$/

export function splitResearchNotes(content: string): { body: string; notes: ResearchNote[] } {
  const lines = content.split('\n')
  const notes: ResearchNote[] = []
  let i = lines.length
  while (i > 0 && lines[i - 1]?.trim() === '') i--
  while (i > 0) {
    const match = noteLine.exec(lines[i - 1]?.trim() ?? '')
    if (!match) break
    const label = match[1]
    const side = match[2]
    const text = match[3]
    if (label === undefined || text === undefined) break
    const note: ResearchNote = { kind: label === 'Limit' ? 'limit' : 'disagreement', text }
    if (side === 'A') note.side = 'a'
    if (side === 'B') note.side = 'b'
    notes.unshift(note)
    i--
    while (i > 0 && lines[i - 1]?.trim() === '') i--
  }
  if (notes.length === 0) return { body: content, notes }
  return { body: lines.slice(0, i).join('\n').replace(/\s+$/, ''), notes }
}

const marker = /\[(\d{1,9})\]/g

function numbersIn(text: string): number[] {
  const out: number[] = []
  for (const match of text.matchAll(marker)) {
    const n = Number(match[1])
    if (n > 0 && !out.includes(n)) out.push(n)
  }
  return out
}

function claimIn(text: string): string {
  return text.replace(marker, '').replace(/\s+/g, ' ').replace(/\s+([.,;:])/g, '$1').trim()
}

export function readDisagreementPairs(notes: ResearchNote[]): {
  pairs: ReportContradiction[]
  rest: ResearchNote[]
} {
  const pairs: ReportContradiction[] = []
  const rest: ResearchNote[] = []
  for (let i = 0; i < notes.length; i++) {
    const note = notes[i]!
    const next = notes[i + 1]
    const paired =
      note.kind === 'disagreement' &&
      note.side === 'a' &&
      next?.kind === 'disagreement' &&
      next.side === 'b'
    if (!paired) {
      rest.push(note)
      continue
    }
    const a = numbersIn(note.text)
    const b = numbersIn(next.text)
    const samePassages = a.length === b.length && a.every((n) => b.includes(n))
    const claimA = claimIn(note.text)
    const claimB = claimIn(next.text)
    if (a.length === 0 || b.length === 0 || samePassages || claimA === '' || claimB === '') {
      rest.push(note, next)
      i++
      continue
    }
    pairs.push({
      claim_a: claimA,
      evidence_a: a[0]!,
      extra_a: a.slice(1),
      claim_b: claimB,
      evidence_b: b[0]!,
      extra_b: b.slice(1),
      note: '',
    })
    i++
  }
  return { pairs, rest }
}
