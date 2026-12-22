export type ResearchPlanShape = {
  method?: string
  sub_questions?: { id?: string; text?: string }[]
  concepts?: { term?: string; kind?: string }[]
  relations?: { from?: string; to?: string; relation?: string; sentence?: string }[]
  focus_suggestions?: {
    books?: { title?: string; author?: string; year?: number }[]
    articles?: { title?: string; author?: string; year?: number }[]
    summary?: string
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
  sections?: number
  state?: string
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
}

function clean(value: string | undefined): string {
  return (value ?? '').replace(/\s+/g, ' ').trim()
}

function quote(value: string, max = 60): string {
  const text = clean(value)
  if (text === '') return ''
  const clipped = text.length > max ? `${text.slice(0, max - 1).trimEnd()}…` : text
  return `“${clipped}”`
}

function plural(count: number, one: string, many: string): string {
  return count === 1 ? one : many
}

function clipAtWord(value: string, max: number): string {
  const text = clean(value)
  if (text.length <= max) return text
  const cut = text.slice(0, max - 1)
  const space = cut.lastIndexOf(' ')
  const head = (space > max * 0.5 ? cut.slice(0, space) : cut).replace(/[,;:.!?]+$/, '').trimEnd()
  return `${head}…`
}

function questionPhrase(question: string, max = 44): string {
  const text = clipAtWord(question, max)
  if (text === '') return ''
  const stripped = text.replace(/^(what|why|how|who|when|where|which|whether)\b/i, '').trim()
  return stripped !== '' && stripped !== text ? stripped : text
}

function workList(titles: string[], maxTitles = 1, maxLen = 32): string {
  const cleaned = titles.map((title) => clipAtWord(title, maxLen)).filter((title) => title !== '')
  if (cleaned.length === 0) return ''
  if (cleaned.length <= maxTitles) return cleaned.join(' and ')
  const rest = cleaned.length - maxTitles
  return `${cleaned.slice(0, maxTitles).join(', ')} and ${rest} more`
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
    const term = clean(concept.term)
    if (term === '' || seen.has(term.toLowerCase())) continue
    seen.add(term.toLowerCase())
    out.push(term)
    if (out.length >= limit) break
  }
  return out
}

function relationLine(plan: ResearchPlanShape | null | undefined): string {
  const relation = plan?.relations?.[0]
  if (!relation) return ''
  const sentence = clean(relation.sentence)
  if (sentence !== '') return sentence
  const from = clean(relation.from)
  const to = clean(relation.to)
  const verb = clean(relation.relation)
  if (from !== '' && to !== '' && verb !== '') return `${from} ${verb} ${to}`
  return ''
}

function liveHarvestAction(input: NarrationInput): string {
  const facts = input.facts ?? {}
  const phase = clean(facts.phase)
  const found = typeof facts.found === 'number' && facts.found > 0 ? facts.found : 0
  const reading = typeof facts.reading === 'number' && facts.reading > 0 ? facts.reading : 0
  const works = clean(facts.works)
  if (phase === 'searching') {
    const query = quote(facts.query || '', 54)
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
  const titles = works.split(/\s+and\s+|,\s+/).map((title) => title.trim()).filter((title) => title !== '')
  if (titles.length === 0) return works
  const clipped = titles.map((title) => clipAtWord(title, 28))
  if (clipped.length <= 2) return clipped.join(' and ')
  return `${clipped[0]} and ${clipped.length - 1} more`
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
  const total = Math.max(input.total, input.questions.length)
  const finished = Math.min(input.finished, total)
  const index = Math.min(finished, Math.max(total - 1, 0))
  const question = questionPhrase(clean(input.questions[index]))
  const facts = input.facts ?? {}
  const phase = clean(facts.phase)
  if (phase === 'searching' || phase === 'shortlisting') {
    const live = liveHarvestAction(input)
    return question !== '' ? `${live} — ${question}` : live
  }
  if (phase === 'reading') {
    const reading = typeof facts.reading === 'number' && facts.reading > 0 ? facts.reading : 0
    const works = clean(facts.works)
    if (reading > 0) {
      const noun = plural(reading, 'passage', 'passages')
      const from = works !== '' ? ` from ${shortWorkList(works)}` : ''
      const chunk = `reading ${reading} ${noun}${from}`
      return question !== '' ? `${chunk} — ${question}` : chunk
    }
    return liveHarvestAction(input)
  }
  if (question !== '') return question
  const fallback = questionPhrase(clean(facts.text) || clean(input.current))
  if (fallback !== '') return fallback
  const terms = ideaTerms(input.plan, 2)
  if (terms.length > 0) return `Combing the corpus for ${terms.join(', ')}`
  return ''
}

export function planningLabel(input: NarrationInput): string {
  const phase = clean(input.facts?.phase)
  if (phase === 'planning_focus' || phase === 'planning_draft') {
    const text = clean(input.facts?.text)
    return text !== '' ? text : 'Working out how to answer this'
  }
  return 'Working out how to answer this'
}

export function planningDetail(input: NarrationInput): string {
  const phase = clean(input.facts?.phase)
  if (phase === 'planning_focus' || phase === 'planning_draft') {
    const text = clean(input.facts?.text)
    if (text !== '') return text
    if (phase === 'planning_draft') return 'Drafting concepts, relations, and sub-questions'
    return 'Finding books and articles in the library that match this plan'
  }
  const relations = relationLine(input.plan)
  const terms = ideaTerms(input.plan, 3)
  const works = workTitles(input.plan, 2)
  const method = clean(input.plan?.method)
  const seed = `${method}:${relations}:${terms.join('|')}`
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
  return pick(
    [
      'Setting the concepts, relations, and sub-questions',
      'Fixing the plan before the harvest begins',
      'Defining the sub-questions against the corpus',
    ],
    seed,
  )
}

export function writingLabel(input: NarrationInput, rev: number): string {
  return rev > 1 ? `Rewriting the report — version ${rev}` : 'Writing the report from what it read'
}

export function writingDetail(input: NarrationInput, rev: number): string {
  const facts = input.facts ?? {}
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
