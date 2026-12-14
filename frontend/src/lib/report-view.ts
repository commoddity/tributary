import type { ResearchTurnPayload } from './api'

export type ReportSection = NonNullable<ResearchTurnPayload['sections']>[number]

export type ReportView = 'comparison' | 'timeline' | 'prose'

export type WorkColumn = {
  /** What the column is headed with: a work, a period, or the section's title. */
  work: string
  /** Which of those it is, so a view can word the heading for what it holds. */
  kind: string
  sections: ReportSection[]
}

/** reportView reads the shape off the job's method, never off the sections, because
 * a survey that happens to declare works is still a survey and a compiled thread
 * merges several jobs. Not rendered by them. */
export function reportView(payload: { method?: string; compiled?: boolean }): ReportView {
  if (payload.compiled) return 'prose'
  if (payload.method === 'compare-sources') return 'comparison'
  if (payload.method === 'build-a-timeline') return 'timeline'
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
