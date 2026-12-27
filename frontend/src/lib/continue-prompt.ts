export type ContinuePromptBlock =
  | { kind: 'text'; text: string }
  | { kind: 'list'; heading: string; items: string[] }

const DISAGREEMENTS_HEADING = 'Resolve these disagreements from the earlier report:'
const OPEN_QUESTIONS_HEADING = 'Please address these open questions:'

function isAimHeading(line: string): boolean {
  return line === DISAGREEMENTS_HEADING || line === OPEN_QUESTIONS_HEADING
}

/** parseContinuePrompt splits a framed follow-up into headings and round-bullet
 * items. An ordinary question returns null so the bubble stays plain text. */
export function parseContinuePrompt(content: string): ContinuePromptBlock[] | null {
  const lines = content.replace(/\r\n/g, '\n').split('\n')
  const blocks: ContinuePromptBlock[] = []
  let text: string[] = []
  let heading = ''
  let items: string[] = []
  let sawList = false

  function flushText() {
    const joined = text.join('\n').trim()
    if (joined !== '') blocks.push({ kind: 'text', text: joined })
    text = []
  }

  function flushList() {
    if (heading === '' && items.length === 0) return
    blocks.push({ kind: 'list', heading, items })
    heading = ''
    items = []
  }

  for (const raw of lines) {
    const line = raw.trim()
    if (isAimHeading(line)) {
      flushText()
      flushList()
      heading = line
      sawList = true
      continue
    }
    if (line.startsWith('- ')) {
      flushText()
      items.push(line.slice(2).trim())
      sawList = true
      continue
    }
    if (line === '') {
      if (heading !== '' || items.length > 0) flushList()
      else flushText()
      continue
    }
    if (heading !== '' || items.length > 0) flushList()
    text.push(raw)
  }
  flushText()
  flushList()
  return sawList ? blocks : null
}

/** parseContinuesSentence reads the stored continuation paragraph when the
 * structured continuation payload is missing. */
export function parseContinuesSentence(sentence: string): { question: string; summary: string } | null {
  const text = sentence.trim()
  const prefix = 'This report continues an earlier one on: '
  if (!text.startsWith(prefix)) return null
  const rest = text.slice(prefix.length)
  const marker = '. That report concluded: '
  const at = rest.indexOf(marker)
  if (at < 0) {
    return { question: rest.replace(/\.$/, '').trim(), summary: '' }
  }
  return {
    question: rest.slice(0, at).trim(),
    summary: rest.slice(at + marker.length).trim(),
  }
}

const ROUND_WORDS = [
  '',
  'one',
  'two',
  'three',
  'four',
  'five',
  'six',
  'seven',
  'eight',
  'nine',
  'ten',
  'eleven',
  'twelve',
]

/** roundWord spells a report round for a heading, or the digits past twelve. */
export function roundWord(round: number): string {
  return ROUND_WORDS[round] ?? String(round)
}

/** researchReportHeading is the title a report and its nav tooltip share. */
export function researchReportHeading(round: number, compiled = false): string {
  if (compiled) return 'Compiled report'
  if (round <= 1) return 'Research report'
  return `Research report - Round ${roundWord(round)}`
}

export type FollowUpAsk = {
  question: string
  disagreements: string[]
  openQuestions: string[]
}

/** followUpAsk splits a follow-up into the question the reader typed and the
 * disagreements and open questions that were passed in with it. */
export function followUpAsk(content: string): FollowUpAsk {
  const blocks = parseContinuePrompt(content)
  if (blocks === null) {
    return { question: content.trim(), disagreements: [], openQuestions: [] }
  }
  const question: string[] = []
  const disagreements: string[] = []
  const openQuestions: string[] = []
  for (const block of blocks) {
    if (block.kind === 'text') {
      question.push(block.text)
      continue
    }
    if (block.heading === DISAGREEMENTS_HEADING) {
      disagreements.push(...block.items)
      continue
    }
    openQuestions.push(...block.items)
  }
  return {
    question: question.join('\n\n').trim(),
    disagreements,
    openQuestions,
  }
}

export type AskedDisagreement = {
  subject: string
  claim: string
  against: string
}

/** askedDisagreement reads a staged disagreement aim into the subject and both
 * claims the follow-up asked about. An aim that does not carry both sides
 * returns null so the card can show the aim as it was written. */
export function askedDisagreement(aim: string): AskedDisagreement | null {
  const text = aim.replace(/\s+/g, ' ').trim()
  const againstAt = text.lastIndexOf(' (against ')
  if (againstAt < 0 || !text.endsWith(')')) return null
  const head = text.slice(0, againstAt).trim()
  const against = text.slice(againstAt + ' (against '.length, -1).trim()
  if (head === '' || against === '') return null
  const over = 'Resolve the disagreement over '
  if (head.startsWith(over)) {
    const rest = head.slice(over.length)
    const split = rest.indexOf(': ')
    if (split < 0) return { subject: rest, claim: '', against }
    return {
      subject: rest.slice(0, split).trim(),
      claim: rest.slice(split + 2).trim(),
      against,
    }
  }
  const check = 'Check what each cited passage actually holds: '
  if (head.startsWith(check)) {
    return {
      subject: 'What each passage holds',
      claim: head.slice(check.length).trim(),
      against,
    }
  }
  return { subject: '', claim: head, against }
}
