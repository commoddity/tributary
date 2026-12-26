import type { CitationPayload, ResearchTurnPayload } from './api'

export type ReportSection = NonNullable<ResearchTurnPayload['sections']>[number]
export type ReportContradiction = NonNullable<ResearchTurnPayload['contradictions']>[number]
export type ReportGlossaryEntry = { term: string; definition: string }

type RawGlossaryEntry = {
  term?: string
  definition?: string
  Term?: string
  Definition?: string
}

export function readGlossary(entries: RawGlossaryEntry[] | undefined): ReportGlossaryEntry[] {
  const out: ReportGlossaryEntry[] = []
  for (const entry of entries ?? []) {
    const term = (entry.term ?? entry.Term ?? '').trim()
    const definition = (entry.definition ?? entry.Definition ?? '').trim()
    if (term === '' && definition === '') continue
    out.push({ term, definition })
  }
  return out
}

export type ReportView = 'comparison' | 'timeline' | 'simple' | 'prose'

export type WorkColumn = {
  /** What the column is headed with: a work, a period, or the section's title. */
  work: string
  /** Which of those it is, so a view can word the heading for what it holds. */
  kind: string
  sections: ReportSection[]
}

/** One disagreement, read with the work on each side and that side's own claim. */
export type Disagreement = {  work: string
  claim: string
  evidence: number
  /** Every citation number on this side: the primary one, then any extras. */
  evidenceNumbers: number[]
  otherWork: string
  otherClaim: string
  otherEvidence: number
  /** Every citation number on the other side: the primary one, then any extras. */
  otherEvidenceNumbers: number[]
  note: string
}

/** reportView reads the shape off the job's method, never off the sections, because
 * a survey that happens to declare works is still a survey and a compiled thread
 * merges several jobs. Not rendered by them. */
export function reportView(payload: { method?: string; compiled?: boolean }): ReportView {
  if (payload.compiled) return 'prose'
  if (payload.method === 'compare-sources') return 'comparison'
  if (payload.method === 'build-a-timeline') return 'timeline'
  if (payload.method === 'simple-retrieval') return 'simple'
  return 'prose'
}

/** columnWork is the label a section's column carries. */
export function columnWork(section: ReportSection): string {
  const named = section.identity_kind === 'work' || section.identity_kind === 'period'
  if (named && section.identity) return section.identity
  return section.title
}

/** groupByWork gathers sections by the work they speak for, in payload order. A
 * section that names no work keeps a column of its own rather than being dropped:
 * it is a section the writer wrote, and hiding it would edit the report. */
export function groupByWork(sections: ReportSection[]): WorkColumn[] {
  const columns: WorkColumn[] = []
  const at = new Map<string, WorkColumn>()
  for (const section of sections) {
    const work = columnWork(section)
    let column = at.get(work)
    if (!column) {
      column = { work, kind: section.identity_kind ?? 'sub_question', sections: [] }
      at.set(work, column)
      columns.push(column)
    }
    column.sections.push(section)
  }
  return columns
}

/** readDisagreements names each side of a disagreement by the work its citation
 * belongs to. That lookup is the only attribution the payload supports. */
export function readDisagreements(
  contradictions: ReportContradiction[],
  citations: CitationPayload[],
): Disagreement[] {
  const titleOf = (n: number) => (citations.find((item) => item.n === n)?.title ?? '').trim()
  const numbersOf = (primary: number, extra?: number[]): number[] => {
    const out: number[] = []
    for (const n of [primary, ...(extra ?? [])]) {
      if (typeof n === 'number' && n > 0 && !out.includes(n)) out.push(n)
    }
    return out
  }
  return contradictions.map((item) => {
    const numbersA = numbersOf(item.evidence_a, item.extra_a)
    const numbersB = numbersOf(item.evidence_b, item.extra_b)
    return {
      work: titleOf(numbersA[0] ?? 0),
      claim: item.claim_a,
      evidence: item.evidence_a,
      evidenceNumbers: numbersA,
      otherWork: titleOf(numbersB[0] ?? 0),
      otherClaim: item.claim_b,
      otherEvidence: item.evidence_b,
      otherEvidenceNumbers: numbersB,
      note: item.note,
    }
  })
}
export type DisagreementPlacement = {
  /** Filed under the column of whichever side comes first, so a pair is drawn once. */
  byWork: Map<string, Disagreement[]>
  /** A pair naming no column at all, which belongs to no work's column. */
  unplaced: Disagreement[]
}

/** proseWithoutSections is the report's words outside its sections: the summary
 * and the synthesis. A shaped view draws the sections itself, so passing the
 * whole body would print every section twice. */
export function proseWithoutSections(payload: ResearchTurnPayload): string {
  const parts: string[] = []
  const summary = (payload.summary ?? '').trim()
  if (summary) parts.push(summary)
  for (const block of payload.synthesis ?? []) {
    if (block.text.trim()) parts.push(block.text)
  }
  return parts.join('\n\n')
}

/** placeDisagreements files each pair under the column of whichever side comes
 * first. A pair naming neither side is left out rather than filed under an
 * innocent work, which would read as a disagreement that work does not hold. */
export function placeDisagreements(
  items: Disagreement[],
  columns: WorkColumn[],
): DisagreementPlacement {
  const out: DisagreementPlacement = { byWork: new Map(), unplaced: [] }
  const at = (work: string) =>
    columns.findIndex((column) => column.work.trim().toLowerCase() === work.trim().toLowerCase())
  for (const item of items) {
    const sideA = at(item.work)
    const sideB = at(item.otherWork)
    let home: number
    if (sideA < 0 && sideB < 0) {
      out.unplaced.push(item)
      continue
    } else if (sideA < 0) home = sideB
    else if (sideB < 0) home = sideA
    else home = Math.min(sideA, sideB)
    const column = columns[home]
    if (!column) continue
    const held = out.byWork.get(column.work) ?? []
    held.push(item)
    out.byWork.set(column.work, held)
  }
  return out
}

/** One period's stated dates, read from the footnotes its own blocks cite. */
export type PeriodRange = {
  period: string
  /** The earliest and latest `published_at` its own evidence states, or empty. */
  earliest: string
  latest: string
  dated: boolean
}

/** periodRanges reads each period's own date range, in payload order. A period's
 * range is over its own footnotes only, so an undated period never borrows a
 * neighbour's date. Nothing here reads prose: only `published_at` counts. */
export function periodRanges(
  sections: ReportSection[],
  citations: CitationPayload[],
): PeriodRange[] {
  const dateOf = new Map<number, string>()
  for (const citation of citations) {
    if (citation.published_at) dateOf.set(citation.n, citation.published_at)
  }
  return sections.map((section) => {
    const period = columnWork(section)
    let earliest = ''
    let latest = ''
    for (const block of section.blocks) {
      for (const n of block.footnotes) {
        const date = dateOf.get(n)
        if (!date) continue
        if (!earliest || date < earliest) earliest = date
        if (!latest || date > latest) latest = date
      }
    }
    return { period, earliest, latest, dated: earliest !== '' }
  })
}

/** rangeOver reads one range for a period, even when the writer split it across
 * several sections: a column's dates are the dates of everything it holds. */
export function rangeOver(
  sections: ReportSection[],
  citations: CitationPayload[],
): PeriodRange {
  const merged: ReportSection = {
    title: sections[0]?.title ?? '',
    blocks: sections.flatMap((section) => section.blocks),
  }
  return periodRanges([merged], citations)[0]!
}

/** axisOutOfOrder names the periods whose evidence starts before the period above
 * them. The axis keeps the plan's order and the disagreement is shown, not fixed:
 * a period is what a source states, which code cannot re-sort. */
export function axisOutOfOrder(ranges: PeriodRange[]): string[] {
  const marked: string[] = []
  let previous = ''
  for (const range of ranges) {
    if (!range.dated) continue
    if (previous && range.earliest < previous) marked.push(range.period)
    if (!previous || range.earliest > previous) previous = range.earliest
  }
  return marked
}

/** Revisions is what a job's progress turns amount to for its report card. */
export type Revisions = {
  /** The highest round the job reached, which is how many times it revised. */
  rounds: number
  /** Every item the review left open, deduped: the same gap in three rounds is one line. */
  unresolved: string[]
}

/** mergeRevisions folds one job's progress payloads into the block its card draws.
 * A failed turn carries no round, and a round's `gaps` are addressed rather than
 * open, so only `unresolved` counts as still open. */
export function mergeRevisions(
  payloads: Pick<ResearchTurnPayload, 'rounds' | 'unresolved' | 'failed'>[],
): Revisions {
  let rounds = 0
  const seen = new Set<string>()
  const unresolved: string[] = []
  for (const payload of payloads) {
    if (payload.failed) continue
    if ((payload.rounds ?? 0) > rounds) rounds = payload.rounds ?? 0
    for (const item of payload.unresolved ?? []) {
      const text = item.trim()
      const key = text.toLowerCase()
      if (!text || seen.has(key)) continue
      seen.add(key)
      unresolved.push(text)
    }
  }
  return { rounds, unresolved }
}


/** SimpleRetrievalItem is one work in a Simple Retrieval answer, with the citation
 * that supplies its title link and the section paragraphs that explain it. */
export type SimpleRetrievalItem = {
  title: string
  citation: CitationPayload | null
  sections: ReportSection[]
}

/** SimpleRetrievalGroups is a Simple Retrieval answer's two lists. A list is empty
 * when no section belongs to that kind, so the view draws only the present ones. */
export type SimpleRetrievalGroups = {
  books: SimpleRetrievalItem[]
  articles: SimpleRetrievalItem[]
}

/** citationForSection finds the citation whose work a section explains. The section
 * identity is the work title, and the first footnote is the fallback the server
 * always sends for a cited section. */
export function citationForSection(
  section: ReportSection,
  citations: CitationPayload[],
): CitationPayload | null {
  const title = (section.identity ?? section.title).trim().toLowerCase()
  if (title !== '') {
    const match = citations.find((item) => (item.title ?? '').trim().toLowerCase() === title)
    if (match) return match
  }
  const n = section.blocks.flatMap((block) => block.footnotes)[0]
  if (n === undefined) return null
  return citations.find((item) => item.n === n) ?? null
}

/** simpleRetrievalGroups splits an answer into Books and Articles by each work's
 * citation kind, keeping payload order; a kind outside those two is left out. */
export function simpleRetrievalGroups(
  sections: ReportSection[],
  citations: CitationPayload[],
): SimpleRetrievalGroups {
  const books: SimpleRetrievalItem[] = []
  const articles: SimpleRetrievalItem[] = []
  for (const section of sections) {
    const citation = citationForSection(section, citations)
    const kind = (citation?.kind ?? '').trim().toLowerCase()
    const item: SimpleRetrievalItem = {
      title: (section.identity ?? section.title).trim() || section.title,
      citation,
      sections: [section],
    }
    if (kind === 'book') books.push(item)
    else if (kind === 'article') articles.push(item)
  }
  return { books, articles }
}
