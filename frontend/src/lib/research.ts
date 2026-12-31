import { APIError, authHeaders, type ScopePayload } from './api'
import { feedSSE } from './sse'

export const PLAN_MAX_SOURCES = 32

export type ResearchConcept = {
  id: string
  term: string
  kind: string
  period?: string
  sense?: string
  /** A few words for the diagram node, when the plan gave one apart from `sense`. */
  gloss?: string
  added_by_reader?: boolean
}

export type ResearchRelation = {
  from: string
  to: string
  relation: string
  /** One sentence on what the relation claims, shown under the arrow. */
  why?: string
}

export type ResearchSubQuestion = {
  id: string
  text: string
  /** Why this line of inquiry is worth a researcher's time, for the reader. */
  rationale?: string
}
export type ResearchGlossaryEntry = {
  term: string
  definition: string
}
export type ResearchPlan = {
  version: string
  method: string
  sub_questions: ResearchSubQuestion[]
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
  glossary?: ResearchGlossaryEntry[]
  /** When true, harvest confines search to the plan's named works only. */
  focus_only?: boolean
  /** Works the reader excluded from the research, by title. */
  excluded_works?: string[]
  works?: { title: string; author?: string; year?: number; in_corpus: boolean; kind?: string; url?: string }[]
}

export type CoveragePassage = {
  chunk_id: string
  title: string
  authors?: string[]
  quote?: string
  note?: string
}

export type CoverageSubQuestion = {
  id: string
  text: string
  evidence_count: number
  passages?: CoveragePassage[]
  titles?: string[]
  quotes?: string[]
  notes?: string[]
  answered: boolean
  sufficient?: boolean
  unanswered?: boolean
  harvest_note?: string
  review_gaps?: string[]
}

export type ResearchCoverage = {
  sub_questions: CoverageSubQuestion[]
  unanswered?: string[]
  review_gaps?: string[]
  evidence_count?: number
}

export type ResearchJob = {
  id: string
  question: string
  state: string
  method: string
  plan: ResearchPlan
  error?: string
  /** The reason a job stopped, as a sentence a reader can act on. */
  error_message?: string
  /** The thread the job belongs to, when it was started from one. */
  conversation_id?: string
  plan_revision?: number
  /** What the job may read. Absent on a job whose scope was never resolved. */
  scope?: ScopePayload
  /** Passages preserved on a stopped job, so the resume CTA can say what is kept. */
  evidence_count?: number
  /** Review rounds already used, preserved on a stopped job. */
  review_rounds?: number
  /** Additive marker for the post-harvest checkpoint pause. */
  checkpoint?: string
  /** Per-sub-question coverage when paused at the post-harvest checkpoint. */
  coverage?: ResearchCoverage
}

export type ResearchJobSummary = {
  id: string
  question: string
  state: string
  method: string
  updated_at: string
  /** The thread the job belongs to, when it was started from one. */
  conversation_id?: string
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
    const body = (await res.json()) as { error?: string; code?: string; message?: string }
    if (body.error) {
      code = body.error
    } else if (body.code) {
      code = body.code
    }
    if (body.message) {
      message = body.message
    }
  } catch {
    // keep defaults
  }
  return new APIError(res.status, code, message)
}

// ResearchRequest marks a research question, so the server attaches it to a
// thread even when the caller has no conversation yet.
const researchRequest = 'research'

export type ResearchScope = {
  kinds?: string[]
  includeJournalism?: boolean
  /** newsMode is the three-way choice; it supersedes includeJournalism when set. */
  newsMode?: 'all' | 'only' | 'exclude'
  publishedAfter?: string
  publishedBefore?: string
  rangeStated?: boolean
}

export async function createResearch(
  question: string,
  method = '',
  conversationId = '',
  followUpOf = '',
  focusWorks: string[] = [],
  focusOnly = false,
  scope: ResearchScope = {},
): Promise<ResearchJob> {
  const body: Record<string, unknown> = { question, mode: researchRequest }
  if (method) {
    body.method = method
  }
  if (conversationId) {
    body.conversation_id = conversationId
  }
  if (followUpOf) {
    // A follow-up continues that report in its own thread, with no checkpoint.
    body.follow_up_of = followUpOf
  }
  if (focusWorks.length > 0) {
    body.focus_works = focusWorks
  }
  if (focusOnly) {
    // The reader chose the narrower question: search only the named works.
    body.focus_only = true
  }
  if (scope.kinds && scope.kinds.length > 0) {
    body.kinds = scope.kinds
  }
  if (scope.newsMode && scope.newsMode !== 'all') {
    // Omitted means all, so only a narrower choice is sent. The boolean goes with
    // it for a server that does not yet read the mode.
    body.news_mode = scope.newsMode
    body.include_journalism = scope.newsMode !== 'exclude'
  } else if (scope.includeJournalism === false) {
    // A caller that only has the boolean still narrows the search.
    body.include_journalism = false
  }
  if (scope.publishedAfter) {
    body.published_after = scope.publishedAfter
  }
  if (scope.publishedBefore) {
    body.published_before = scope.publishedBefore
  }
  if (scope.rangeStated) {
    body.range_stated = true
  }
  const res = await fetch('/v1/research', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

export type PlanningStatusContext = {
  method?: string
  focusWorks?: string[]
  focusOnly?: boolean
  scope?: ResearchScope
}

export async function planningStatus(
  question: string,
  ctx: PlanningStatusContext = {},
): Promise<string[]> {
  const body: Record<string, unknown> = { question }
  if (ctx.method) body.method = ctx.method
  if (ctx.focusWorks && ctx.focusWorks.length > 0) body.focus_works = ctx.focusWorks
  if (ctx.focusOnly) body.focus_only = true
  const scope = ctx.scope
  if (scope) {
    if (scope.kinds && scope.kinds.length > 0) body.kinds = scope.kinds
    if (scope.newsMode) body.news_mode = scope.newsMode
    if (scope.includeJournalism !== undefined) body.include_journalism = scope.includeJournalism
    if (scope.publishedAfter) body.published_after = scope.publishedAfter
    if (scope.publishedBefore) body.published_before = scope.publishedBefore
    if (scope.rangeStated) body.range_stated = true
  }
  const res = await fetch('/v1/research/status', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    return []
  }
  const payload = (await res.json()) as { flavour?: unknown }
  const lines = Array.isArray(payload.flavour)
    ? payload.flavour.filter((line): line is string => typeof line === 'string' && line.trim() !== '' && line.trim() !== 'Initializing...')
    : []
  return lines
}

export async function editResearch(
  id: string,
  instruction: string,
  method = '',
): Promise<{ job: ResearchJob; change: string }> {
  const body: { instruction?: string; method?: string } = {}
  if (instruction.trim() !== '') body.instruction = instruction
  if (method !== '') body.method = method
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/edit`, {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  const payload = (await res.json()) as ResearchJob & { change?: string }
  return { job: payload, change: payload.change ?? '' }
}

export async function getResearch(id: string): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}`, { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

/** One line of live progress from the job's event stream. */
export type ResearchEvent = {
  event: string
  data: {
    state?: string
    /** The redacted technical cause on a status event for a stopped job. */
    error?: string
    /** The reader-facing sentence for the same event, when there is one. */
    error_message?: string
    text?: string
    kept?: number
    dropped?: number
    phase?: string
    /** The search query the step is running, when the step is a search. */
    query?: string
    /** How many passages a search returned, or how many are being read. */
    found?: number
    reading?: number
    /** The distinct work titles a step is reading from. */
    works?: string
    /** Which turn of the sub-question this is, counting from one. */
    turn?: number
    /** The sub-question id a harvest or write event belongs to. */
    sub_question?: string
    /** The sub-question's sentence, for the reading and writing cards. */
    sub_question_text?: string
    /** 1-based position of the active sub-question in the plan. */
    sub_question_index?: number
    /** How many sub-questions the plan has. */
    sub_question_total?: number
    /** Which report revision is writing, when the event is a synthetic write tick. */
    revision?: number
    /** Review rounds completed so far on the job. */
    review_rounds?: number
    /** How many sections the assembled report has. */
    sections?: number
    /** A few real passage previews from the reading step, for the reading card. */
    passages?: { title: string; text: string; authors?: string[]; chunk_id?: number }[]
    /** Dynamic status lines generated for the current phase. */
    flavour?: string[]
    /** The phase key the dynamic status lines belong to. */
    flavour_key?: string
    /** Additive marker for the post-harvest checkpoint pause. */
    checkpoint?: string
    /** Per-sub-question coverage when paused at the post-harvest checkpoint. */
    coverage?: ResearchCoverage
  }
}

export async function followResearchEvents(
  id: string,
  onEvent: (ev: ResearchEvent) => void,
  signal: AbortSignal,
): Promise<void> {
  let res: Response
  try {
    res = await fetch(`/v1/research/${encodeURIComponent(id)}/events`, {
      headers: authHeaders(),
      signal,
    })
  } catch {
    return
  }
  if (!res.ok || res.body === null) {
    return
  }
  const reader = res.body.getReader()
  try {
    for await (const message of feedSSE(reader)) {
      if (signal.aborted) {
        return
      }
      onEvent(message as ResearchEvent)
    }
  } catch {
    // An aborted read is the normal way this ends when the reader leaves.
    return
  } finally {
    reader.releaseLock()
  }
}

export async function listResearch(limit = 20): Promise<ResearchJobSummary[]> {
  const res = await fetch(`/v1/research?limit=${limit}`, { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { jobs?: ResearchJobSummary[] }
  return body.jobs ?? []
}

export type ResearchMethod = {
  name: string
  description?: string
  when_to_use?: string
  /** `filter` confines a search to the chosen works, `add` reads them as well. */
  works_mode?: 'filter' | 'add'
  /** The sentence a reader sees when this method's requirement is unmet. */
  requirement?: string
  /** True when the method declares a stated range, so the setup draws its date control. */
  needs_range?: boolean
}

export async function listMethods(): Promise<ResearchMethod[]> {
  const res = await fetch('/v1/research/methods', { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { methods?: ResearchMethod[] }
  return (body.methods ?? []).filter((item) => typeof item.name === 'string' && item.name !== '')
}

/** SuggestionWork is one work a comparison pairs, with the credits the card captions by. */
export type SuggestionWork = {
  title: string
  /** authors is empty when the corpus records none, and the caption then shows nothing. */
  authors?: string[]
  year?: number
  kind?: string
}

/** Suggestion is one example question, and the works a comparison pairs. */
export type Suggestion = {
  question: string
  /** claim is the shared subject a comparison's two works both address, absent elsewhere. */
  claim?: string
  /** works is present only for a comparison, which sets two works against each other. */
  works?: SuggestionWork[]
}

/** suggestionWorks keeps only the entries that carry a title, since that is what a tooltip
 * and the picker prefill both need; a stray object without one would render as a blank. */
function suggestionWorks(raw: unknown): SuggestionWork[] | undefined {
  if (!Array.isArray(raw)) return undefined
  const kept: SuggestionWork[] = []
  for (const item of raw) {
    if (typeof item !== 'object' || item === null) continue
    const work = item as SuggestionWork
    if (typeof work.title !== 'string' || work.title.trim() === '') continue
    kept.push(work)
  }
  return kept.length > 0 ? kept : undefined
}

/** SuggestionPools is every method's pool, keyed by method slug. A missing method has none. */
export type SuggestionPools = Record<string, Suggestion[]>

export async function listSuggestions(): Promise<SuggestionPools> {
  try {
    const res = await fetch('/v1/research/suggestions', { headers: authHeaders() })
    if (!res.ok) {
      return {}
    }
    const body = (await res.json()) as { pools?: Record<string, unknown> }
    const pools: SuggestionPools = {}
    for (const [method, raw] of Object.entries(body.pools ?? {})) {
      if (!Array.isArray(raw)) continue
      const kept = raw.filter(
        (item): item is Suggestion =>
          typeof item === 'object' && item !== null && typeof (item as Suggestion).question === 'string'
          && (item as Suggestion).question.trim() !== '',
      )
      if (kept.length > 0) {
        pools[method] = kept.map((item) => ({
          question: item.question,
          claim: typeof item.claim === 'string' && item.claim !== '' ? item.claim : undefined,
          works: suggestionWorks(item.works),
        }))
      }
    }
    return pools
  } catch {
    return {}
  }
}

export async function savePlan(
  id: string,
  revision: number,
  plan: ResearchPlan,
): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/plan`, {
    method: 'PATCH',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ revision, plan }),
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
    extra_a?: number[]
    claim_b: string
    evidence_b: number
    extra_b?: number[]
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
  reproduced_work?: string
  reproduced_authors?: string[]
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
  let line = parts.join(', ')
  if (source.reproduced_work) {
    line += ` (reproducing ${source.reproduced_work}`
    if (source.reproduced_authors?.length) {
      line += `, ${source.reproduced_authors.join(', ')}`
    }
    line += ')'
  }
  return line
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

export async function compileResearch(id: string): Promise<void> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/compile`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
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

/** stopResearch pauses a running job: its plan goes back to review, ready to change. */
export async function stopResearch(id: string): Promise<ResearchJob> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/stop`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as ResearchJob
}

/** clearResearchCheckpoint discards preserved reading so the next start reads afresh. */
export async function clearResearchCheckpoint(id: string): Promise<void> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/clear-checkpoint`, {
    method: 'POST',
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
}
/** OpenQuestionEdits is what a reader changed about a report's open questions. */
export type OpenQuestionEdits = {
  edited: Record<string, string>
  dismissed: string[]
}

/** saveOpenQuestionEdits records a reader's edits and returns what the server kept. */
export async function saveOpenQuestionEdits(id: string, edits: OpenQuestionEdits): Promise<OpenQuestionEdits> {
  const res = await fetch(`/v1/research/${encodeURIComponent(id)}/open-questions`, {
    method: 'PATCH',
    headers: { ...authHeaders(), 'Content-Type': 'application/json' },
    body: JSON.stringify(edits),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  return (await res.json()) as OpenQuestionEdits
}

/** moveSubQuestion reorders a list and returns a new one. */
export function moveSubQuestion<T>(list: T[], from: number, to: number): T[] {
  if (from === to || from < 0 || to < 0 || from >= list.length || to >= list.length) {
    return list.slice()
  }
  const copy = list.slice()
  const [item] = copy.splice(from, 1)
  copy.splice(to, 0, item)
  return copy
}

/** One event from a clarification's stream. */
export type ClarifyEvent = {
  event: string
  data: {
    conversation_id?: string
    message_id?: string
    phase?: string
    text?: string
    n?: number
    quote?: string
    title?: string
    code?: string
    message?: string
  }
}

export async function clarifyResearch(
  jobId: string,
  question: string,
  onEvent: (ev: ClarifyEvent) => void,
  signal: AbortSignal,
): Promise<void> {
  const res = await fetch(`/v1/research/${encodeURIComponent(jobId)}/clarify`, {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json', Accept: 'text/event-stream' }),
    body: JSON.stringify({ question }),
    signal,
  })
  if (!res.ok) {
    throw await readError(res)
  }
  if (!res.body) {
    throw new APIError(502, 'no_body', 'empty response body')
  }
  const reader = res.body.getReader()
  for await (const ev of feedSSE(reader)) {
    onEvent(ev as ClarifyEvent)
  }
}
