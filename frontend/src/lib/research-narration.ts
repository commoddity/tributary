export type ResearchPlanShape = {
  question?: string
  method?: string
  sub_questions?: { id?: string; text?: string }[]
  concepts?: { id?: string; term?: string; kind?: string }[]
  relations?: { from?: string; to?: string; relation?: string; sentence?: string }[]
  focus_suggestions?: {
    books?: { title?: string; author?: string; year?: number }[]
    articles?: { title?: string; author?: string; year?: number }[]
    loading?: boolean
    none_reason?: string
  }
}

export type ResearchProgressFacts = {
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
  passages?: { title: string; text: string; authors?: string[] }[]
  flavour?: string[]
  flavour_key?: string
}

export type NarrationInput = {
  state: string
  finished: number
  total: number
  current: string
  questions: string[]
  plan?: ResearchPlanShape | null
  facts?: ResearchProgressFacts | null
  revision: number
  cycle?: number
  question?: string
  method?: string
}

function clean(value: string | undefined): string {
  return (value ?? '').replace(/\s+/g, ' ').trim()
}

function quote(value: string): string {
  const text = clean(value)
  if (text === '') return ''
  return `“${text}”`
}

function plural(count: number, one: string, many: string): string {
  return count === 1 ? one : many
}

const QUESTION_LEAD = /^(what|why|how|who|when|where|which|whether)\b/i

function questionPhrase(question: string): string {
  const text = clean(question)
  if (text === '') return ''
  const stripped = text.replace(QUESTION_LEAD, '').trim()
  return stripped !== '' && stripped !== text ? stripped : text
}

/** isQuestionText reports whether text matches one of the active sub-questions. */
function isQuestionText(text: string, input: NarrationInput): boolean {
  const candidate = normalizeText(text)
  if (candidate === '') return false
  const active = [factsQuestion(input), clean(input.questions[indexOf(input)])]
  if (active.some((value) => normalizeText(value) === candidate)) return true
  return input.questions.some((question) => normalizeText(question) === candidate)
}

function indexOf(input: NarrationInput): number {
  const total = Math.max(input.total, input.questions.length)
  const finished = Math.min(input.finished, total)
  return Math.min(finished, Math.max(total - 1, 0))
}

function factsQuestion(input: NarrationInput): string {
  const facts = input.facts ?? {}
  const byId = facts.sub_question
    ? (input.plan?.sub_questions?.find((item) => item.id === facts.sub_question)?.text ?? '')
    : ''
  return byId || clean(facts.sub_question_text)
}

function normalizeText(text: string): string {
  return clean(text)
    .replace(/[?.:!…]+$/u, '')
    .replace(/\s+/g, ' ')
    .trim()
    .toLowerCase()
}

/** sentenceCase turns a lower-case narration clause into a proper sentence opening. */
function sentenceCase(text: string): string {
  const trimmed = text.trim()
  if (trimmed === '') return ''
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1)
}

/** displayTitle cleans raw slugs and IDs (like c_saada) into human text. */
export function displayTitle(value: string): string {
  const text = clean(value)
  if (text === '') return ''
  if (/^[a-z0-9]+(?:_[a-z0-9]+)+$/.test(text)) {
    return text
      .replace(/^[a-z]_/, '')
      .split('_')
      .filter((part) => part !== '')
      .map((part) => (part.length <= 1 ? part.toUpperCase() : part.charAt(0).toUpperCase() + part.slice(1)))
      .join(' ')
  }
  return text
}

function quoteTitle(title: string): string {
  const text = displayTitle(title)
  if (text === '') return ''
  if (/^'[^']*'$/.test(text) || /^‘[^’]*’$/.test(text)) return text
  return `'${text}'`
}

function workList(titles: string[], maxTitles = 1): string {
  const cleaned = titles.map((title) => quoteTitle(title)).filter((title) => title !== '')
  if (cleaned.length === 0) return ''
  if (cleaned.length <= maxTitles) return cleaned.join(' and ')
  const rest = cleaned.length - maxTitles
  return `${cleaned.slice(0, maxTitles).join(', ')} and ${rest} more`
}

/** emphasizeTitles wraps single-quoted work titles in *...* markers so renderers can emphasize them. */
export function emphasizeTitles(line: string): string {
  return line.replace(/'([^']+)'/g, '*$1*')
}

/** pick picks one phrasing deterministically from real plan/step data, so two jobs
 *  with different evidence read differently without inventing anything. */
function pick<T>(variants: T[], seed: string): T {
  let hash = 0
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) | 0
  }
  return variants[Math.abs(hash) % variants.length]!
}

function ideaTerms(plan: ResearchPlanShape | null | undefined, limit = 3): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const concept of plan?.concepts ?? []) {
    const kind = (concept.kind ?? '').toLowerCase()
    if (kind === 'work' || kind === 'actor') continue
    const term = clean(concept.term)
    if (term === '' || seen.has(term.toLowerCase())) continue
    seen.add(term.toLowerCase())
    out.push(term)
    if (out.length >= limit) break
  }
  return out
}

function workTitles(plan: ResearchPlanShape | null | undefined, limit = 3): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const concept of plan?.concepts ?? []) {
    const kind = (concept.kind ?? '').toLowerCase()
    if (kind !== 'work' && kind !== 'actor') continue
    const term = displayTitle(concept.term ?? '')
    if (term === '' || seen.has(term.toLowerCase())) continue
    seen.add(term.toLowerCase())
    out.push(term)
    if (out.length >= limit) break
  }
  return out
}

function conceptTerm(plan: ResearchPlanShape | null | undefined, value: string | undefined): string {
  const raw = clean(value)
  if (raw === '') return ''
  for (const concept of plan?.concepts ?? []) {
    if (clean(concept.id) === raw) return displayTitle(concept.term ?? '')
  }
  return displayTitle(raw)
}

function relationLine(plan: ResearchPlanShape | null | undefined): string {
  const relation = plan?.relations?.[0]
  if (!relation) return ''
  const from = conceptTerm(plan, relation.from)
  const to = conceptTerm(plan, relation.to)
  const verb = clean(relation.relation).replace(/_/g, ' ')
  if (from !== '' && to !== '' && verb !== '') return `${from} ${verb} ${to}`
  const sentence = clean(relation.sentence)
  return sentence !== '' ? sentence : ''
}

function liveHarvestAction(input: NarrationInput): string {
  const facts = input.facts ?? {}
  const phase = clean(facts.phase)
  const found = typeof facts.found === 'number' && facts.found > 0 ? facts.found : 0
  const reading = typeof facts.reading === 'number' && facts.reading > 0 ? facts.reading : 0
  const works = clean(facts.works)
  if (phase === 'searching') {
    const query = quote(facts.query || '')
    if (query !== '') {
      return pick(
        [
          `combing the catalogue for ${query}`,
          `sending the query ${query} to the corpus`,
          `requisitioning passages for ${query}`,
        ],
        facts.query ?? '',
      )
    }
    const live = clean(facts.text)
    if (live !== '') return live
    return 'combing the catalogue for relevant passages'
  }
  if (phase === 'shortlisting') {
    if (found > 0) {
      const noun = plural(found, 'passage', 'passages')
      return pick(
        [
          `sorting ${found} ${noun} into what is worth reading`,
          `weighing ${found} candidate ${noun} against the question`,
          `separating ${found} ${noun} of value from the dross`,
        ],
        `${found}:${input.finished}`,
      )
    }
    return 'sorting the candidate passages'
  }
  if (phase === 'reading') {
    if (reading > 0) {
      const noun = plural(reading, 'passage', 'passages')
      const from = works !== '' ? ` from ${shortWorkList(works)}` : ''
      return pick(
        [
          `reading ${reading} ${noun}${from}`,
          `checking ${reading} ${noun}${from}`,
          `drawing on ${reading} ${noun}${from}`,
        ],
        `${reading}:${works}`,
      )
    }
    return 'reading the chosen passages'
  }
  return clean(facts.text) || clean(input.current)
}

function shortWorkList(works: string): string {
  const raw = clean(works)
  if (raw === '') return ''
  const more = raw.match(/^(.*?)\s+and\s+(\d+)\s+more$/)
  if (more) {
    const titles = (more[1] ?? '').split(/\s+and\s+|,\s+/).map((title) => title.trim()).filter((title) => title !== '')
    const head = titles.map((title) => quoteTitle(title)).join(' and ')
    return head !== '' ? `${head} and ${more[2]} more` : `${more[2]} more`
  }
  const titles = raw.split(/\s+and\s+|,\s+/).map((title) => title.trim()).filter((title) => title !== '')
  if (titles.length === 0) return raw
  if (titles.length <= 2) return titles.map((title) => quoteTitle(title)).join(' and ')
  return `${quoteTitle(titles[0] ?? '')} and ${titles.length - 1} more`
}

export function harvestLabel(input: NarrationInput): string {
  const total = Math.max(input.total, input.questions.length)
  const finished = Math.min(input.finished, total)
  const base =
    total > 0
      ? `Reading the corpus — ${finished} of ${total} questions done`
      : 'Reading the corpus'
  return base
}

export function harvestDetail(input: NarrationInput): string {
  const facts = input.facts ?? {}
  const phase = clean(facts.phase)
  if (phase === 'searching' || phase === 'shortlisting') {
    const live = liveHarvestAction(input)
    return sentenceCase(live !== '' ? live : 'Combing the catalogue for relevant passages')
  }
  if (phase === 'reading') {
    const reading = typeof facts.reading === 'number' && facts.reading > 0 ? facts.reading : 0
    const works = clean(facts.works)
    if (reading > 0) {
      const noun = plural(reading, 'passage', 'passages')
      const from = works !== '' ? ` from ${shortWorkList(works)}` : ''
      return `Reading ${reading} ${noun}${from}`
    }
    return sentenceCase(liveHarvestAction(input))
  }
  const live = clean(facts.text) || clean(input.current)
  if (live !== '' && !isQuestionText(live, input)) return sentenceCase(live)
  const terms = ideaTerms(input.plan, 2)
  if (terms.length > 0) return `Combing the corpus for ${terms.join(', ')}`
  return 'Combing the corpus for relevant passages'
}

const PLANNING_STATUS_TEXT: Record<string, string> = {
  'literature-review': 'Building the in-depth research plan and sketching questions',
  'compare-sources': 'Framing the comparison and sketching questions for each source',
  'build-a-timeline': 'Ordering the periods and sketching timeline questions',
  'simple-retrieval': 'Reading the question and finding the works that answer it',
}

const PLANNING_STATUS_FALLBACK = 'Working out how to answer this'

export function planningStatusText(method?: string): string {
  const key = clean(method).toLowerCase()
  return PLANNING_STATUS_TEXT[key] ?? PLANNING_STATUS_FALLBACK
}

export function planningLabel(input: NarrationInput): string {
  const phase = clean(input.facts?.phase)
  const fallback = planningStatusText(input.method || input.plan?.method)
  if (phase === 'planning_focus' || phase === 'planning_draft') {
    const text = clean(input.facts?.text)
    return text !== '' ? text : fallback
  }
  return fallback
}

const FOCUS_ASPECTS: ((subject: string) => string)[] = [
  (s) => `searching the library for works on ${s}`,
  (s) => `screening the works found for ${s} against the plan`,
  (s) => `weighing which books and articles bear on ${s}`,
  (s) => `finding the works that ground the question of ${s}`,
  (s) => `combining the search terms for ${s}`,
  (s) => `writing why each work found helps with ${s}`,
  (s) => `choosing the works the plan can rely on for ${s}`,
  (s) => `narrowing the library to what actually addresses ${s}`,
]

function planningSubject(input: NarrationInput): string {
  const relations = relationLine(input.plan)
  const terms = ideaTerms(input.plan, 2)
  const works = workTitles(input.plan, 1)
  if (terms.length > 0 && works.length > 0) return `${terms.join(' and ')} alongside ${workList(works, 1)}`
  if (terms.length > 0) return terms.join(' and ')
  if (works.length > 0) return workList(works, 1)
  if (relations !== '') return `“${relations}”`
  return ''
}

const GENERIC_FOCUS_ASPECTS = [
  'searching the library for works on the question',
  'screening the works found against the plan',
  'weighing which books and articles bear on the question',
  'finding the works that ground the question',
  'combining the search terms',
  'writing why each work found helps',
  'choosing the works the plan can rely on',
  'narrowing the library to what actually addresses the question',
]

export function planningDetail(input: NarrationInput): string {
  const phase = clean(input.facts?.phase)
  const cycle = typeof input.cycle === 'number' && input.cycle > 0 ? input.cycle : 0
  const planningFallback = planningStatusText(input.method || input.plan?.method)
  if (phase === 'planning_draft') {
    const text = clean(input.facts?.text)
    if (text !== '' && text !== 'Initializing...') return text
    return planningFallback
  }
  if (phase === 'planning_focus') {
    const text = clean(input.facts?.text)
    const subject = planningSubject(input)
    const rotated = subject !== '' ? FOCUS_ASPECTS.map((aspect) => aspect(subject)) : GENERIC_FOCUS_ASPECTS
    if (text !== '' && cycle === 0) return text
    if (text !== '') {
      const offline = text.charAt(0).toLowerCase() + text.slice(1)
      return `${rotated[(cycle - 1) % rotated.length]!} — ${offline}`
    }
    return rotated[cycle % rotated.length]!
  }
  const relations = relationLine(input.plan)
  const terms = ideaTerms(input.plan, 3)
  const works = workTitles(input.plan, 2)
  const method = clean(input.plan?.method)
  const seed = `${method}:${relations}:${terms.join('|')}:${cycle}`
  if (relations !== '') {
    return pick(
      [
        `Fixing the plan around “${relations}”`,
        `Testing the relation “${relations}” against the corpus`,
        `Framing the plan so “${relations}” can be checked`,
      ],
      seed,
    )
  }
  if (terms.length > 0 && works.length > 0) {
    return pick(
      [
        `Setting the concepts for ${terms.join(', ')} alongside ${workList(works, 1)}`,
        `Aligning the sub-questions on ${terms.join(', ')} with ${workList(works, 1)}`,
      ],
      seed,
    )
  }
  if (terms.length > 0) {
    return pick(
      [
        `Setting the concepts, relations, and sub-questions for ${terms.join(', ')}`,
        `Turning ${terms.join(', ')} into answerable sub-questions`,
        `Defining the terms of inquiry for ${terms.join(', ')}`,
      ],
      seed,
    )
  }
  if (works.length > 0) {
    return `Appointing the works ${works.join(' and ')} to the plan`
  }
  const fallback = [
    'Setting the concepts, relations, and sub-questions',
    'Fixing the plan before the harvest begins',
    'Defining the sub-questions against the corpus',
    'Drafting concepts, relations, and sub-questions',
    'Deciding which terms carry more than one sense',
    'Asking which historical moment each concept belongs to',
    'Mapping the relations that the sub-questions will test',
    'Breaking the question into sub-questions the corpus can answer',
    'Choosing the works that ground the plan',
    'Tracing the concepts back to the works that argue them',
  ]
  return fallback[cycle % fallback.length]!
}

export function writingLabel(input: NarrationInput, rev: number): string {
  return rev > 1 ? `Rewriting the report — version ${rev}` : 'Writing the report from what it read'
}

export function writingDetail(input: NarrationInput, rev: number): string {
  const facts = input.facts ?? {}
  const note = clean(facts.text)
  if (rev > 1 && note !== '' && !isQuestionText(note, input)) return note
  const sections = typeof facts.sections === 'number' && facts.sections > 0 ? facts.sections : 0
  const total = Math.max(input.total, input.questions.length)
  const terms = ideaTerms(input.plan, 2)
  const works = workTitles(input.plan, 2)
  const subject =
    terms.length > 0
      ? terms.join(', ')
      : works.length > 0
        ? workList(works, 1)
        : ''
  const sectionNote =
    sections > 0 ? ` — ${sections} ${plural(sections, 'section', 'sections')}` : ''
  const seed = `${rev}:${total}:${subject}:${sections}`
  if (rev > 1) {
    const lead =
      subject !== ''
        ? pick(
            [
              `Tightening ${subject} against the evidence`,
              `Revising ${subject} to match its passages`,
              `Bringing ${subject} in line with its sources`,
            ],
            seed,
          )
        : pick(
            [
              'Tightening the argument against the evidence',
              'Correcting the draft where the sources do not carry it',
            ],
            seed,
          )
    return `${lead}${sectionNote}`
  }
  const lead =
    total > 0
      ? pick(
          [
            `Drafting ${total} ${plural(total, 'sub-question', 'sub-questions')} into one report`,
            `Assembling the report from ${total} ${plural(total, 'sub-question', 'sub-questions')} of evidence`,
            `Building the report on ${total} ${plural(total, 'sub-question', 'sub-questions')} of evidence`,
          ],
          seed,
        )
      : pick(
          [
            'Drafting the report from the evidence it read',
            'Assembling the report from the collected evidence',
          ],
          seed,
        )
  const focus = subject !== '' ? ` — covering ${subject}` : ''
  return `${lead}${focus}${sectionNote}`
}

export function reviewingLabel(rev: number): string {
  return `Checking version ${rev} of the report`
}

export function reviewingDetail(input: NarrationInput, rev: number): string {
  const note = clean(input.facts?.text)
  if (note !== '' && !isQuestionText(note, input)) return note
  const relations = (input.plan?.relations ?? []).length
  const works = workTitles(input.plan, 2)
  const terms = ideaTerms(input.plan, 2)
  const seed = `${rev}:${relations}:${works.join('|')}:${terms.join('|')}`
  const target =
    relations > 0
      ? `${relations} claimed ${plural(relations, 'relation', 'relations')}`
      : works.length > 0
        ? `every claim about ${workList(works, 1)}`
        : terms.length > 0
          ? `claims on ${terms.join(' and ')}`
          : `version ${rev}`
  const lead = pick(
    [
      'Testing the draft against its citations',
      'Auditing paragraphs against the passages they cite',
      'Checking the draft for claims the sources do not carry',
    ],
    seed,
  )
  return `${lead} — testing ${target}`
}

export function researchLabel(input: NarrationInput): string {
  switch (input.state) {
    case 'planning':
      return planningLabel(input)
    case 'harvesting':
      return harvestLabel(input)
    case 'writing':
      return writingLabel(input, Math.max(input.revision, 1))
    case 'reviewing':
      return reviewingLabel(Math.max(input.revision, 1))
    case 'switching':
      return 'Reworking the plan for the new method'
    case 'editing':
      return 'Applying your change to the plan'
    default:
      return ''
  }
}

export function researchDetail(input: NarrationInput): string {
  const rev = Math.max(input.revision, 1)
  switch (input.state) {
    case 'planning':
      return planningDetail(input)
    case 'harvesting':
      return harvestDetail(input)
    case 'writing':
      return writingDetail(input, rev)
    case 'reviewing':
      return reviewingDetail(input, rev)
    default:
      return clean(input.current)
  }
}

function plainTerm(value: string | undefined): string {
  const text = displayTitle(value ?? '').replace(/\s*\([^)]*\)\s*/g, ' ').trim()
  return text
}

function topicOf(plan: ResearchPlanShape | null | undefined): string {
  for (const concept of plan?.concepts ?? []) {
    const term = plainTerm(concept.term ?? '')
    if (term !== '') return term
  }
  const asked = questionPhrase(clean(plan?.question ?? ''))
  return asked
}

export function planRowTitle(
  plan: ResearchPlanShape | null | undefined,
  subCount = 0,
  question = '',
): string {
  const topic = topicOf(plan)
  const asked = questionPhrase(clean(question || plan?.question || ''))
  const count = Math.max(subCount, plan?.sub_questions?.length ?? 0)
  const questions = count > 0 ? ` — ${count} ${plural(count, 'question', 'questions')}` : ''
  if (asked !== '') return `Research plan exploring ${asked}${questions}`
  if (topic !== '') return `Research plan for ${topic}${questions}`
  return `Research plan${questions}`
}

export function writingRowTitle(rev: number, plan: ResearchPlanShape | null | undefined, subCount = 0): string {
  const topic = topicOf(plan)
  const count = Math.max(subCount, plan?.sub_questions?.length ?? 0)
  if (rev > 1) {
    const base = `Revised draft (version ${rev})`
    return topic !== '' ? `${base} on ${topic}` : base
  }
  const base = count > 0 ? `Draft report on ${count} ${plural(count, 'question', 'questions')}` : 'Draft report'
  return topic !== '' ? `${base} about ${topic}` : base
}

export function reviewRowTitle(rev: number, plan: ResearchPlanShape | null | undefined): string {
  const topic = topicOf(plan)
  return topic !== '' ? `Reviewed draft version ${rev} of ${topic}` : `Reviewed draft version ${rev}`
}
