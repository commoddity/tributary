import type { ResearchPlanShape } from '@/lib/research-narration'

export type FlavourKey =
  | 'planning'
  | 'searching'
  | 'shortlisting'
  | 'reading'
  | 'harvesting'
  | 'writing'
  | 'rewriting'
  | 'reviewing'
  | 'switching'
  | 'editing'

export type FlavourContext = {
  plan?: ResearchPlanShape | null
  questions?: string[]
  finished?: number
}

function clean(value: string | undefined): string {
  return (value ?? '').replace(/\s+/g, ' ').trim()
}

function termsOf(plan: ResearchPlanShape | null | undefined, kind: 'idea' | 'work', limit = 2): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const concept of plan?.concepts ?? []) {
    const isSource = (concept.kind ?? '').toLowerCase() === 'work' || (concept.kind ?? '').toLowerCase() === 'actor'
    if (kind === 'idea' ? isSource : !isSource) continue
    const term = clean(concept.term)
    if (term === '' || seen.has(term.toLowerCase())) continue
    seen.add(term.toLowerCase())
    out.push(term)
    if (out.length >= limit) break
  }
  return out
}

function relationPhrase(plan: ResearchPlanShape | null | undefined): string {
  const relation = plan?.relations?.[0]
  if (!relation) return ''
  const sentence = clean(relation.sentence)
  if (sentence !== '') return sentence
  const from = clean(relation.from)
  const to = clean(relation.to)
  const verb = clean(relation.relation)
  return from !== '' && to !== '' && verb !== '' ? `${from} ${verb} ${to}` : ''
}

function activeQuestion(ctx: FlavourContext): string {
  const questions = ctx.questions ?? []
  if (questions.length === 0) return ''
  const index = Math.min(ctx.finished ?? 0, questions.length - 1)
  return clean(questions[Math.max(index, 0)])
}

const STATIC: Record<FlavourKey, string[]> = {
  planning: [
    'Setting the dialectical skeleton before reading a word…',
    'Laying out concepts and relations as an analytical scaffold…',
    'Refusing flat tags for a relational structure…',
    'Asking which historical moment each concept belongs to…',
    'Keeping the contradiction open before the corpus is read…',
    'Historical disambiguation in progress…',
    'Deciding where a term carries more than one sense…',
  ],
  searching: [
    'Combing the catalogue for the primary passages…',
    'Sending the query to the corpus…',
    'Looking for the passage, not the paraphrase…',
    'Refusing the summary in place of the source…',
    'Tracing the concept back to where it is written down…',
  ],
  shortlisting: [
    'Separating what the evidence says from what the ideology says…',
    'Weighing the candidates against the question they must answer…',
    'Keeping the load-bearing passages, discarding the rest…',
    'Testing whether a passage carries the argument or merely mentions it…',
    'Choosing what is worth reading in full…',
  ],
  reading: [
    'Reading the passage in the context of the whole argument…',
    'Recovering the conceptual context that makes the passage intelligible…',
    'Reading the sources against the grain…',
    'Recovering the class relations sedimented in the archive…',
    'Reading the archive for its silences as well as its statements…',
    'Holding the contradiction open where the sources disagree…',
    'Tracing the mediation between text and social formation…',
  ],
  harvesting: [
    'Marshalling the evidence for the record…',
    'Checking each quotation against the text it came from…',
    'Refusing to let a passage float free of its historical moment…',
    'Following the discovery chains through the corpus…',
    'Sifting the literature for the totality of relations…',
  ],
  writing: [
    'Moving from the abstract to the concrete in the report…',
    'Rendering the evidence as a concrete totality…',
    'Writing the synthesis so no claim floats free of its material base…',
    'Giving each claim its citation and its historical specificity…',
    'Unifying the sections through their real connections, not a summary…',
    'Rising from the evidence to the concrete without skipping mediation…',
    'Building the logical relations between the retrieved points…',
    'Turning a stack of points into a genuine argument…',
    'Keeping the critical edge instead of a clean taxonomy…',
  ],
  rewriting: [
    'Correcting the draft where the sources do not carry it…',
    'Bringing the argument back in line with its citations…',
    'Tightening the prose against the base of evidence…',
    'Restoring the contradiction the first draft smoothed over…',
    'Removing the claim that outruns its source…',
  ],
  reviewing: [
    'Testing the report for ideology posing as fact…',
    'Checking whether the conclusion follows from the concrete analysis…',
    'Auditing the draft for reification and overreach…',
    'Cross-checking every claim against the passages it cites…',
    'Confirming no claim exceeds what the corpus can carry…',
    'Checking where the sources were blurred into a single voice…',
    'Testing whether the report holds its contradictions open…',
    'Checking that later readings are not passed off as the primary voice…',
    'Reading the draft the way the field reads the passage…',
  ],
  switching: [
    'Revising the plan for the new method…',
    'Reworking the categories in light of the new method…',
    'Reorganising the sub-questions under the new method…',
  ],
  editing: [
    'Amending the plan as directed…',
    'Applying the reader’s amendment to the direction of inquiry…',
    'Revising the plan in accordance with the request…',
    'Updating the sub-questions without disturbing the rest…',
  ],
}

function grounded(key: FlavourKey, ctx: FlavourContext): string[] {
  const ideas = termsOf(ctx.plan, 'idea', 2)
  const works = termsOf(ctx.plan, 'work', 2)
  const relation = relationPhrase(ctx.plan)
  const question = activeQuestion(ctx)
  const [t0 = '', t1 = ''] = ideas
  const [w0 = '', w1 = ''] = works
  const out: string[] = []

  if (key === 'planning') {
    if (t0 && t1) {
      out.push(
        `Setting the dialectical skeleton around “${t0}” and “${t1}”…`,
        `Asking how “${t0}” relates to “${t1}” before any text is fetched…`,
        `Tracing “${t0}” and “${t1}” as historically specific categories…`,
      )
    }
    if (t0 && w0) out.push(`Framing “${t0}” against what ${w0} actually argues…`)
    if (relation) {
      out.push(
        `Testing “${relation}” as the spine of the plan…`,
        `Asking whether “${relation}” holds, or what mediates it…`,
      )
    }
  }

  if (key === 'searching') {
    if (t0) {
      out.push(
        `Looking for where “${t0}” is actually argued, not defined…`,
        `Tracing “${t0}” back to the work and section it came from…`,
        `Running the catalogue for “${t0}”…`,
      )
    }
    if (relation) out.push(`Looking for passages that put “${relation}” to the test…`)
    if (question) out.push(`Seeking the sources for the sub-question: “${question}”…`)
  }

  if (key === 'shortlisting') {
    if (t0) {
      out.push(
        `Separating what the evidence says about “${t0}” from what it merely mentions…`,
        `Weighing candidates on “${t0}” — keeping what carries the argument…`,
        `Testing each passage for its bearing on “${t0}”…`,
      )
    }
    if (w0) out.push(`Choosing which passages from ${w0} actually bear on the question…`)
  }

  if (key === 'reading') {
    if (t0 && w0) {
      out.push(
        `Reading ${w0} on “${t0}” in the context of the whole argument…`,
        `Checking what ${w0} actually claims about “${t0}”…`,
        `Reading ${w0} against the grain on “${t0}”…`,
      )
    }
    if (w0 && w1) {
      out.push(
        `Holding ${w0} and ${w1} side by side on the question…`,
        `Reading ${w0} and ${w1} for where they diverge…`,
      )
    }
    if (relation) out.push(`Reading the sources for whether “${relation}” holds…`)
    if (t0 && !w0) out.push(`Reading the passages on “${t0}” for their conceptual context…`)
  }

  if (key === 'harvesting') {
    if (t0) {
      out.push(
        `Gathering the evidence on “${t0}” for the record…`,
        `Checking what the corpus actually says about “${t0}”…`,
      )
    }
    if (w0) out.push(`Drawing the argument out of ${w0}…`)
  }

  if (key === 'writing') {
    if (t0 && t1) {
      out.push(
        `Moving from “${t0}” and “${t1}” as abstractions to the concrete analysis…`,
        `Tracing the mediation between “${t0}” and “${t1}” in the report…`,
      )
    }
    if (t0) {
      out.push(
        `Writing the synthesis so every claim about “${t0}” stands on its citation…`,
        `Rising from the evidence on “${t0}” to the concrete without skipping mediation…`,
      )
    }
    if (relation) out.push(`Writing “${relation}” as an argument, not a definition…`)
    if (w0) out.push(`Grounding the report in what ${w0} actually says…`)
    if (question) out.push(`Drafting the answer to “${question}” from the evidence it read…`)
  }

  if (key === 'rewriting') {
    if (t0) {
      out.push(
        `Tightening the argument on “${t0}” against the citations…`,
        `Bringing every claim about “${t0}” back within what the sources carry…`,
      )
    }
    if (relation) out.push(`Restoring the tension in “${relation}” that the draft smoothed over…`)
  }

  if (key === 'reviewing') {
    if (relation) {
      out.push(
        `Checking whether the report holds “${relation}” open instead of resolving it…`,
        `Testing the report’s treatment of “${relation}” against the sources…`,
      )
    }
    if (t0) {
      out.push(
        `Checking the report’s treatment of “${t0}” against the passages it cites…`,
        `Asking whether “${t0}” is defined rather than developed in the draft…`,
      )
    }
    if (w0) out.push(`Checking the draft does not pass off later readings as ${w0}’s own voice…`)
    if (question) out.push(`Checking that the report actually answers “${question}”…`)
  }

  return out
}

export function flavourKey(state: string, phase: string, revision: number): FlavourKey | '' {
  if (state === 'harvesting') {
    if (phase === 'searching' || phase === 'shortlisting' || phase === 'reading') return phase
    return 'harvesting'
  }
  if (state === 'writing') return revision > 1 ? 'rewriting' : 'writing'
  if (
    state === 'planning' ||
    state === 'reviewing' ||
    state === 'switching' ||
    state === 'editing'
  ) {
    return state
  }
  return ''
}

export function flavourLines(key: FlavourKey | '', ctx: FlavourContext = {}): string[] {
  if (key === '') return []
  const specific = grounded(key, ctx)
  const base = STATIC[key] ?? []
  const seen = new Set<string>()
  const out: string[] = []
  for (const line of [...specific, ...base]) {
    if (seen.has(line)) continue
    seen.add(line)
    out.push(line)
  }
  return out
}
