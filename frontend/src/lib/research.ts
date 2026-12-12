import { APIError, authHeaders } from './api'
import { feedSSE } from './sse'

export type ResearchConcept = {
  id: string
  term: string
  kind: string
  period?: string
  sense?: string
  /**
   * True for a work the reader added at the checkpoint.
   *
   * On the plan, not in page state, because whether a work may be removed has to
   * survive a reload: after a refresh local state cleared and every work looked
   * planner-chosen.
   */
  added_by_reader?: boolean
}

export type ResearchRelation = {
  from: string
  to: string
  relation: string
}

export type ResearchSubQuestion = {
  id: string
  text: string
  /** Why this line of inquiry is worth a researcher's time, for the reader. */
  rationale?: string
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
  /**
   * The redacted technical cause, when the job stopped.
   *
   * Paired with `error_message`: the sentence is what a reader is shown and this
   * is the disclosure under it. The engine's raw text is never displayed, because
   * it names internals and can carry a provider's credential.
   */
  error?: string
  /** The reason a job stopped, as a sentence a reader can act on. */
  error_message?: string
  /** The thread the job belongs to, when it was started from one. */
  conversation_id?: string
  /**
   * The optimistic-concurrency token. An edit must send the number it read; the
   * server refuses one that is stale. It replaces a guard on `plan.version`,
   * which was the prompt's metadata string and never changed.
   */
  plan_revision?: number
}

/** SourceOption is one corpus work a plan can add. */
export type SourceOption = {
  id: number
  title: string
  authors?: string[]
  year?: number
  kind?: string
  source_name?: string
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
    // The API is not consistent here: most refusals write `error`, and the
    // usage-limit one writes `code`. Reading only `error` silently lost the
    // limit, so a 429 reached the UI with no code and fell through to the
    // generic "request was refused" sentence.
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

export async function createResearch(
  question: string,
  method = '',
  conversationId = '',
  followUpOf = '',
  focusWorks: string[] = [],
  focusOnly = false,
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

/**
 * editResearch applies a change to a plan awaiting review.
 *
 * `instruction` is what the reader typed; `method` is a pick from the server's
 * own list. They are separate fields because a chosen method is applied
 * directly: routing "use compare-sources" through the model produced an edit
 * that reported success and changed nothing.
 */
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
    /**
     * Set on a step event: what one sub-question is doing right now.
     *
     * A step is work in progress, not a finished question, so it must not advance
     * the "2 of 5 questions" counter. The value is machine-readable
     * (`searching`, `shortlisting`, `reading`) and `text` is the sentence shown.
     */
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
  }
}

/**
 * followResearchEvents reads the job's SSE stream to completion.
 *
 * The old follower polled GET every two seconds and showed nothing in between,
 * so a job that was working and a job that had died looked identical. The
 * stream sends a state change when the job moves and a line each time a
 * sub-question finishes, which is what the status line renders.
 *
 * It resolves on the terminal event or when the signal aborts; a network
 * failure resolves rather than throwing, because losing the progress stream
 * must not fail a job that is still running on the server.
 */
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

/**
 * listMethods is the method picker's menu.
 *
 * `when_to_use` is carried because the name alone is opaque: "literature-review"
 * reads as jargon until something says what choosing it does. It is optional
 * because the shipped endpoint returns names only, and a picker with names is
 * still better than a plan with a method nobody can change.
 */
export type ResearchMethod = { name: string; description?: string; when_to_use?: string }

export async function listMethods(): Promise<ResearchMethod[]> {
  const res = await fetch('/v1/research/methods', { headers: authHeaders() })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { methods?: ResearchMethod[] }
  return (body.methods ?? []).filter((item) => typeof item.name === 'string' && item.name !== '')
}

/**
 * listSuggestions returns example questions for a new chat.
 *
 * An empty list is a success, not a failure: the pool is generated in the background, so a
 * cold start answers with nothing and the view keeps its fixed copy. A refusal is swallowed
 * for the same reason — a new chat must open whether or not suggestions are available.
 */
export async function listSuggestions(): Promise<string[]> {
  try {
    const res = await fetch('/v1/research/suggestions', { headers: authHeaders() })
    if (!res.ok) {
      return []
    }
    const body = (await res.json()) as { questions?: string[] }
    return (body.questions ?? []).filter((question) => typeof question === 'string' && question.trim() !== '')
  } catch {
    return []
  }
}

/**
 * savePlan writes a whole plan, guarded by the revision the caller read.
 *
 * It was written long before it was called and its guard was useless: the
 * server compared the plan's prompt-version string, which is constant for a job,
 * so two editors both passed. It now sends `plan_revision`.
 */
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

/**
 * searchSources finds corpus works by title for the plan checkpoint.
 *
 * A dedicated route rather than /v1/search: that one searches passages, and a
 * reader adding a work to a plan needs a work, not a chunk.
 */
export async function searchSources(query: string): Promise<SourceOption[]> {
  const trimmed = query.trim()
  if (trimmed === '') {
    return []
  }
  const res = await fetch(`/v1/research/sources?q=${encodeURIComponent(trimmed)}`, {
    headers: authHeaders(),
  })
  if (!res.ok) {
    throw await readError(res)
  }
  const body = (await res.json()) as { sources?: SourceOption[] }
  return body.sources ?? []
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

/**
 * compileResearch merges every report in the thread into one turn.
 *
 * It is the synthesis action: the server composes the reports it already has, so this
 * costs no model call and the combined document carries the claims the reader has
 * already seen. The reload that follows puts the compiled report in the thread.
 */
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

/**
 * clarifyResearch streams one answer from a finished report's evidence.
 *
 * The server writes both turns, so the caller waits for the stream to end and
 * reloads the thread rather than assembling a message from the events.
 */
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

