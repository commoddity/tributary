import { APIError, authHeaders } from './api'

export type ResearchConcept = {
  id: string
  term: string
  kind: string
  period?: string
  sense?: string
}

export type ResearchRelation = {
  from: string
  to: string
  relation: string
}

export type ResearchSubQuestion = {
  id: string
  text: string
  queries: string[]
}

export type ResearchPlan = {
  version: string
  method: string
  sub_questions: ResearchSubQuestion[]
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
}

export type ResearchJob = {
  id: string
  question: string
  state: string
  method: string
  plan: ResearchPlan
  error?: string
}

export type ResearchJobSummary = {
  id: string
  question: string
  state: string
  method: string
  updated_at: string
}

export const RELATIONS = [
  'contradicts',
  'mediates',
  'reproduces',
  'determines',
  'transforms_into',
  'presupposes',
  'expresses',
] as const

async function readError(res: Response): Promise<APIError> {
  let code = 'unknown'
  let message = res.statusText || 'request failed'
  try {
    const body = (await res.json()) as { error?: string; message?: string }
    if (body.error) {
      code = body.error
    }
    if (body.message) {
      message = body.message
    }
  } catch {
    // keep defaults
  }
  return new APIError(res.status, code, message)
}

export async function createResearch(question: string, method = ''): Promise<ResearchJob> {
  const res = await fetch('/v1/research', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(method ? { question, method } : { question }),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

export async function getResearch(id: string): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}`, { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

export async function listResearch(limit = 20): Promise<ResearchJobSummary[]> {
  const res = await fetch(`/v1/research?limit=${limit}`, { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { jobs?: ResearchJobSummary[] }
  return body.jobs ?? []
}

export async function listMethods(): Promise<string[]> {
  const res = await fetch('/v1/research/methods', { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { methods?: { name: string }[] }
  return (body.methods ?? []).map((m) => m.name)
}

export async function savePlan(id: string, version: string, plan: ResearchPlan): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/plan`, {
    method: 'PATCH',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ version, plan }),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

export type ResearchReport = {
  summary: string
  partial: boolean
  sections: { id: string; title: string; blocks: ReportBlock[] }[]
  synthesis: ReportBlock[]
  contradictions: {
    claim_a: string
    evidence_a: number
    claim_b: string
    evidence_b: number
    note: string
  }[]
  open_questions: string[]
  sources: ReportSource[]
}

export type ReportBlock = { text: string; footnotes: number[] }

export type ReportSource = {
  n: number
  title: string
  kind: string
  authors: string[]
  source_name: string
  published_at?: string
  section_path: string[]
  deep_link: string
  source_link: string
  quote: string
  truncated: boolean
}

export async function getReport(id: string): Promise<ResearchReport> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/report`, { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchReport
}

/** footnoteOf returns the source for a marker, or undefined. */
export function footnoteOf(report: ResearchReport, n: number): ReportSource | undefined {
  return report.sources.find((src) => src.n === n)
}

export function exportURL(id: string, format: 'md' | 'html' | 'epub'): string {
  return `/v1/research/${encodeURIComponent(id)}/export.${format}`
}

/** sourceLine is the footnote definition for the report view. */
export function sourceLine(source: ReportSource): string {
  const parts: string[] = []
  if (source.authors.length > 0) {
    parts.push(source.authors.join(', '))
  }
  if (source.title) {
    parts.push(source.title)
  }
  if (source.published_at) {
    parts.push(source.published_at.slice(0, 10))
  }
  if (source.section_path.length > 0) {
    parts.push(source.section_path.join(' › '))
  }
  if (source.source_name) {
    parts.push(source.source_name)
  }
  return parts.join(', ')
}

export async function approveResearch(id: string): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/approve`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

export async function cancelResearch(id: string): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/cancel`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

/** moveSubQuestion reorders in place and returns a new list. */
export function moveSubQuestion<T>(list: T[], from: number, to: number): T[] {
  if (from === to || from < 0 || to < 0 || from >= list.length || to >= list.length) {
    return list.slice()
  }
  const copy = list.slice()
  const [item] = copy.splice(from, 1)
  copy.splice(to, 0, item)
  return copy
}

/** planIssues lists the validator rules the editor can check locally. */
export function planIssues(plan: ResearchPlan, methods: string[]): string[] {
  const issues: string[] = []
  const n = plan.sub_questions.length
  if (n < 3 || n > 7) {
    issues.push('A plan needs 3 to 7 sub-questions.')
  }
  if (methods.length > 0 && !methods.includes(plan.method)) {
    issues.push('Choose one of the loaded methods.')
  }
  plan.sub_questions.forEach((q, i) => {
    if (q.text.trim() === '') {
      issues.push(`Sub-question ${i + 1} has no text.`)
    }
    if (q.queries.filter((q2) => q2.trim() !== '').length === 0) {
      issues.push(`Sub-question ${i + 1} has no search query.`)
    }
  })
  const ids = new Set(plan.concepts.map((c) => c.id))
  plan.relations.forEach((r) => {
    if (!RELATIONS.includes(r.relation as (typeof RELATIONS)[number])) {
      issues.push(`Relation ${r.relation} is not in the allowed set.`)
    }
    if (!ids.has(r.from) || !ids.has(r.to)) {
      issues.push('A relation points at a concept that is not in the plan.')
    }
  })
  return issues
}
