import type {
  ResearchJob,
  ResearchPlan,
} from './research'
import type { ResearchProgressFacts } from './research-narration'

export type PlanModificationEvent = {
  method: string
  addedSources: string[]
  removedSources?: string[]
  excludedSources?: string[]
  instruction: string
  /** subQuestions is the reader's whole list — added, removed and rewritten — in plan
   * order, so the write carries exactly what the panel shows. */
  subQuestions?: { id: string; text: string; rationale?: string }[]
  /** skeleton is the concepts and relations the reader shaped, or null when untouched. */
  skeleton?: { concepts: ResearchPlan['concepts']; relations: ResearchPlan['relations'] } | null
  /** focusOnly is the reader's scope choice when it differs from the plan's. */
  focusOnly?: boolean
}

/** sourceConceptID makes an id the plan validator accepts and cannot collide with. */
export function sourceConceptID(term: string, existing: { id: string }[]): string {
  const base = `work_${term.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '')}`
  const taken = new Set(existing.map((concept) => concept.id))
  if (!taken.has(base)) return base
  let n = 2
  while (taken.has(`${base}_${n}`)) n += 1
  return `${base}_${n}`
}

/** applyPlanDiff folds a reader's plan change into the served plan, returning null when
 * the change touches no plan field the server writes directly. */
export function applyPlanDiff(job: ResearchJob, change: PlanModificationEvent): ResearchPlan | null {
  const focusOnly =
    change.focusOnly !== undefined ? change.focusOnly : (job.plan.focus_only ?? false)
  const served = job.plan.sub_questions ?? []
  const plan: ResearchPlan = {
    version: job.plan.version,
    method: change.method !== '' ? change.method : job.plan.method,
    focus_only: focusOnly,
    excluded_works: [...(change.excludedSources ?? job.plan.excluded_works ?? [])],
    glossary: [...(job.plan.glossary ?? [])],
    sub_questions: (change.subQuestions ?? served).map((line) => {
      const known = served.find((item) => item.id === line.id)
      return known ? { ...known, text: line.text, rationale: line.rationale ?? known.rationale } : { ...line }
    }),
    concepts: [...(change.skeleton?.concepts ?? job.plan.concepts ?? [])],
    relations: [...(change.skeleton?.relations ?? job.plan.relations ?? [])],
  }
  const removed = new Set((change.removedSources ?? []).map((title) => title.trim().toLowerCase()))
  const gone = new Set(
    plan.concepts
      .filter((concept) => removed.has((concept.term ?? '').trim().toLowerCase()))
      .map((concept) => concept.id),
  )
  if (gone.size > 0) {
    plan.concepts = plan.concepts.filter((concept) => !gone.has(concept.id))
    plan.relations = plan.relations.filter(
      (relation) => !gone.has(relation.from) && !gone.has(relation.to),
    )
  }
  for (const title of change.addedSources) {
    const term = title.trim()
    if (term === '') continue
    const exists = plan.concepts.some(
      (concept) => (concept.term ?? '').trim().toLowerCase() === term.toLowerCase(),
    )
    if (exists) continue
    plan.concepts.push({
      id: sourceConceptID(term, plan.concepts),
      term,
      kind: 'work',
      sense: 'A work the reader added to this plan.',
      added_by_reader: true,
    } as ResearchPlan['concepts'][number])
  }
  const questionsChanged =
    plan.sub_questions.length !== served.length ||
    plan.sub_questions.some((line, at) => line.id !== served[at]?.id || line.text !== served[at]?.text)
  const focusChanged =
    change.focusOnly !== undefined && change.focusOnly !== (job.plan.focus_only ?? false)
  const changed =
    change.method !== '' ||
    gone.size > 0 ||
    change.addedSources.length > 0 ||
    questionsChanged ||
    change.skeleton != null ||
    focusChanged
  return changed ? plan : null
}

/** planSourceCount counts the focused works (work concepts) net of pending removals and additions. */
export function planSourceCount(input: {
  concepts?: ResearchPlan['concepts']
  pendingAdded: string[]
  pendingRemoved: string[]
}): number {
  const keyOf = (title: string): string => title.trim().toLowerCase()
  const removed = new Set(input.pendingRemoved.map(keyOf))
  const present = new Set<string>()
  let count = 0
  for (const concept of input.concepts ?? []) {
    const kind = (concept.kind ?? '').toLowerCase().trim()
    if (kind !== 'work') continue
    const key = keyOf(concept.term ?? '')
    if (key === '') continue
    present.add(key)
    if (!removed.has(key)) count += 1
  }
  for (const title of input.pendingAdded) {
    const key = keyOf(title)
    if (key === '' || present.has(key)) continue
    present.add(key)
    count += 1
  }
  return count
}

export type PlanStageSnapshot = {
  added: string[]
  removed: string[]
  excluded: string[]
  focusOnly: boolean | null
  kinds: Record<string, string>
}

export function emptyPlanStage(): PlanStageSnapshot {
  return { added: [], removed: [], excluded: [], focusOnly: null, kinds: {} }
}

export type PlanStageMutation =
  | { type: 'add'; title: string; kind?: string }
  | { type: 'toggle-exclusion'; title: string }
  | { type: 'remove'; title: string }
  | { type: 'focus-only'; value: boolean }

export function reducePlanStage(
  state: PlanStageSnapshot,
  mutation: PlanStageMutation,
): PlanStageSnapshot {
  const keyOf = (title: string): string => title.trim().toLowerCase()
  const hasTitle = (titles: string[], title: string): boolean => {
    const key = keyOf(title)
    return key !== '' && titles.some((item) => keyOf(item) === key)
  }
  const next: PlanStageSnapshot = {
    added: [...state.added],
    removed: [...state.removed],
    excluded: [...state.excluded],
    focusOnly: state.focusOnly,
    kinds: { ...state.kinds },
  }
  if (mutation.type === 'focus-only') {
    next.focusOnly = mutation.value
    return next
  }
  const trimmed = mutation.title.trim()
  if (trimmed === '') return next
  const key = keyOf(trimmed)
  if (mutation.type === 'add') {
    next.excluded = next.excluded.filter((title) => keyOf(title) !== key)
    if (!hasTitle(next.added, trimmed)) next.added = [...next.added, trimmed]
    if (mutation.kind && mutation.kind.trim() !== '') {
      next.kinds = { ...next.kinds, [key]: mutation.kind.trim().toLowerCase() }
    }
    return next
  }
  if (mutation.type === 'toggle-exclusion') {
    if (hasTitle(next.excluded, trimmed)) {
      next.excluded = next.excluded.filter((title) => keyOf(title) !== key)
      return next
    }
    next.added = next.added.filter((title) => keyOf(title) !== key)
    delete next.kinds[key]
    next.excluded = [...next.excluded, trimmed]
    return next
  }
  const addedIndex = next.added.findIndex((title) => keyOf(title) === key)
  if (addedIndex !== -1) {
    next.added = next.added.filter((_, index) => index !== addedIndex)
    delete next.kinds[key]
    return next
  }
  if (!hasTitle(next.removed, trimmed)) next.removed = [...next.removed, trimmed]
  return next
}

export function runningResearchState(state: string): boolean {
  return (
    state === 'planning' ||
    state === 'harvesting' ||
    state === 'writing' ||
    state === 'reviewing'
  )
}

export function terminalResearchState(state: string): boolean {
  return state === 'awaiting_review' || state === 'done' || state === 'failed' || state === 'cancelled'
}

export function eventFactsFromProgress(data: {
  phase?: string
  text?: string
  query?: string
  reading?: number
  works?: string
  found?: number
  kept?: number
  dropped?: number
  sub_question?: string
  sub_question_text?: string
  sub_question_index?: number
  sub_question_total?: number
  sections?: number
  state?: string
  passages?: { title: string; text: string; authors?: string[]; chunk_id?: number }[]
  flavour?: string[]
  flavour_key?: string
}): ResearchProgressFacts {
  return {
    phase: typeof data.phase === 'string' ? data.phase : undefined,
    text: typeof data.text === 'string' ? data.text : undefined,
    query: typeof data.query === 'string' ? data.query : undefined,
    reading: typeof data.reading === 'number' ? data.reading : undefined,
    works: typeof data.works === 'string' ? data.works : undefined,
    found: typeof data.found === 'number' ? data.found : undefined,
    kept: typeof data.kept === 'number' ? data.kept : undefined,
    dropped: typeof data.dropped === 'number' ? data.dropped : undefined,
    sub_question: typeof data.sub_question === 'string' ? data.sub_question : undefined,
    sub_question_text:
      typeof data.sub_question_text === 'string' ? data.sub_question_text : undefined,
    sub_question_index:
      typeof data.sub_question_index === 'number' ? data.sub_question_index : undefined,
    sub_question_total:
      typeof data.sub_question_total === 'number' ? data.sub_question_total : undefined,
    sections: typeof data.sections === 'number' ? data.sections : undefined,
    state: typeof data.state === 'string' ? data.state : undefined,
    passages: Array.isArray(data.passages) ? data.passages : undefined,
    flavour: Array.isArray(data.flavour) ? (data.flavour as string[]) : undefined,
    flavour_key: typeof data.flavour_key === 'string' ? data.flavour_key : undefined,
  }
}

export function flowPassageKey(passage: {
  title: string
  text: string
  chunk_id?: number
}): string {
  if (typeof passage.chunk_id === 'number' && passage.chunk_id > 0) return `chunk:${passage.chunk_id}`
  return `${passage.title.trim().toLowerCase()}\u0000${passage.text}`
}

export function mergeFlowPassages(
  existing: { title: string; text: string; authors?: string[]; chunk_id?: number }[],
  incoming: { title: string; text: string; authors?: string[]; chunk_id?: number }[],
): { title: string; text: string; authors?: string[]; chunk_id?: number }[] {
  const merged = [...existing]
  const seen = new Set(merged.map(flowPassageKey))
  for (const passage of incoming) {
    const key = flowPassageKey(passage)
    if (seen.has(key)) continue
    seen.add(key)
    merged.push(passage)
  }
  return merged
}

export function subQuestionDoneKey(data: {
  sub_question?: string
  sub_question_index?: number
}): string {
  if (typeof data.sub_question === 'string' && data.sub_question !== '') return data.sub_question
  if (typeof data.sub_question_index === 'number' && data.sub_question_index > 0) {
    return `index-${data.sub_question_index}`
  }
  return ''
}

export function runningRevisionNumber(input: {
  stored: number
  reviewRounds: number
  state: string
}): number {
  const active = input.reviewRounds + 1
  if (input.state === 'reviewing' || input.state === 'done') {
    return Math.max(input.stored, active, 1)
  }
  return Math.max(active, input.stored + 1, 1)
}
