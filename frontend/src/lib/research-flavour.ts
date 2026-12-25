import { displayTitle, type ResearchPlanShape } from '@/lib/research-narration'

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
  question?: string
  cycle?: number
}

export type FlavourAspect =
  | 'concepts'
  | 'relations'
  | 'works'
  | 'history'
  | 'evidence'
  | 'citations'
  | 'contradiction'

type Slot = 'term' | 'term2' | 'work' | 'work2' | 'from' | 'to'

type Entry = {
  line: string
  aspects?: FlavourAspect[]
  slot?: Slot
  amount?: number
  /** stage orders the reasoning arc; 0 opens, 5 settles. */
  stage?: number
}

export type LineEntry = {
  text: string
  aspects: FlavourAspect[]
  needsSlot: Slot | ''
}

function clean(value: string | undefined): string {
  return (value ?? '').replace(/\s+/g, ' ').trim()
}

function plainEntity(value: string): string {
  const withoutAlias = clean(value).replace(/\s*\([^)]*\)\s*/g, ' ').trim()
  return withoutAlias !== '' ? withoutAlias : clean(value)
}

function termsOf(plan: ResearchPlanShape | null | undefined, kind: 'idea' | 'work', limit = 2): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const concept of plan?.concepts ?? []) {
    const conceptKind = (concept.kind ?? '').toLowerCase()
    if (kind === 'idea' ? conceptKind === 'work' : conceptKind !== 'work') continue
    const term = plainEntity(displayTitle(concept.term ?? ''))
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
    if (clean(concept.id) === raw) return plainEntity(displayTitle(concept.term ?? ''))
  }
  return plainEntity(raw)
}

function relationsOf(plan: ResearchPlanShape | null | undefined, limit = 2): { from: string; to: string }[] {
  const out: { from: string; to: string }[] = []
  for (const relation of plan?.relations ?? []) {
    const from = conceptTerm(plan, relation.from)
    const to = conceptTerm(plan, relation.to)
    if (from === '' || to === '') continue
    out.push({ from, to })
    if (out.length >= limit) break
  }
  return out
}

const BANK: Record<FlavourKey, Entry[]> = {
  planning: [
    // Stage 1: opening tension
    { line: 'Seeking the principal contradiction the question turns on', aspects: ['contradiction'], stage: 0 },
    { line: 'Naming the tension that makes the question worth asking', stage: 0 },
    { line: 'Separating the main tension from the secondary ones', aspects: ['contradiction'], stage: 0 },
    { line: 'Asking which stake the whole inquiry hinges on', stage: 0 },
    { line: 'Weighing the contradiction between {from} and {to}', slot: 'from', aspects: ['relations', 'contradiction'], stage: 0 },
    { line: 'Framing the tension around {term} before anything is read', slot: 'term', aspects: ['concepts', 'contradiction'], stage: 0 },
    { line: 'Deciding where the question’s real pressure lies', stage: 0 },
    { line: 'Opening with the contradiction the corpus must adjudicate', aspects: ['contradiction'], stage: 0 },
    // Stage 2: concepts and senses
    { line: 'Naming the concepts the question will have to distinguish', aspects: ['concepts'], stage: 1 },
    { line: 'Deciding where a term carries more than one sense', aspects: ['concepts'], stage: 1 },
    { line: 'Testing each concept for the different senses it carries', aspects: ['concepts'], stage: 1 },
    { line: 'Asking which historical moment each concept belongs to', aspects: ['history', 'concepts'], stage: 1 },
    { line: 'Separating abstract categories from concrete history', aspects: ['history'], stage: 1 },
    { line: 'Weighing {term} as a category before the corpus speaks', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Deciding whether {term} and {term2} name one process or two', slot: 'term2', aspects: ['concepts', 'contradiction'], stage: 1 },
    { line: 'Checking whether {term} needs splitting before it can be searched', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Asking what {term} becomes in its historical moment', slot: 'term', aspects: ['history'], stage: 1 },
    { line: 'Placing {term} in the history that produced it', slot: 'term', aspects: ['history', 'concepts'], stage: 1 },
    // Stage 3: relations and mechanisms
    { line: 'Working out which relations hold the inquiry together', aspects: ['relations'], stage: 2 },
    { line: 'Mapping the relations that the sub-questions will test', aspects: ['relations'], stage: 2 },
    { line: 'Asking what mediates between {from} and {to}', slot: 'from', aspects: ['relations'], stage: 2 },
    { line: 'Holding the tension between {from} and {to} open', slot: 'from', aspects: ['relations', 'contradiction'], stage: 2 },
    { line: 'Weighing whether {from} explains {to} or merely accompanies it', slot: 'from', aspects: ['relations', 'contradiction'], stage: 2 },
    { line: 'Refusing to resolve {from} into {to} too early', slot: 'from', aspects: ['relations', 'contradiction'], stage: 2 },
    { line: 'Asking which relation the whole plan depends on', aspects: ['relations'], stage: 2 },
    { line: 'Tracing a term back to the social relations it names', aspects: ['concepts', 'relations'], stage: 2 },
    { line: 'Weighing which mechanism the sources actually argue', aspects: ['relations', 'evidence'], stage: 2 },
    { line: 'Testing whether {from} constrains {to} or the reverse', slot: 'from', aspects: ['relations', 'contradiction'], stage: 2 },
    // Stage 4: sub-question split
    { line: 'Breaking the question into sub-questions the corpus can answer', stage: 3 },
    { line: 'Choosing sub-questions that open the problem rather than foreclose it', stage: 3 },
    { line: 'Cutting a problem too broad for one line of reading', stage: 3 },
    { line: 'Setting out the order the sub-questions should be read in', stage: 3 },
    { line: 'Asking which sub-question carries the weight of the answer', stage: 3 },
    { line: 'Splitting the inquiry by period, actor, and consequence', stage: 3 },
    { line: 'Deciding which sub-questions the others hang from', stage: 3 },
    { line: 'Ordering the inquiry from the abstract to the concrete', stage: 3 },
    // Stage 5: method and scope
    { line: 'Fixing a scope small enough to answer and large enough to matter', stage: 4 },
    { line: 'Choosing the method whose shape fits the question', stage: 4 },
    { line: 'Deciding which works will anchor each line of inquiry', aspects: ['works'], stage: 4 },
    { line: 'Choosing the works that ground the plan', aspects: ['works'], stage: 4 },
    { line: 'Tracing the concepts back to the works that argue them', aspects: ['works', 'concepts'], stage: 4 },
    { line: 'Testing whether {work} can carry a line of inquiry', slot: 'work', aspects: ['works'], stage: 4 },
    { line: 'Refusing to let {work} stand in for the argument it makes', slot: 'work', aspects: ['works'], stage: 4 },
    { line: 'Asking which term carries more than one sense in {work}', slot: 'work', aspects: ['works', 'concepts'], stage: 4 },
    { line: 'Keeping the search inside the scope the reader set', stage: 4 },
    // Stage 6: what would settle it
    { line: 'Deciding what evidence would settle the question', aspects: ['evidence'], stage: 5 },
    { line: 'Keeping the plan answerable by the corpus it has', aspects: ['evidence'], stage: 5 },
    { line: 'Naming the passages that would confirm or overturn the answer', aspects: ['evidence'], stage: 5 },
    { line: 'Asking which concrete conditions the inquiry must grasp', aspects: ['history', 'evidence'], stage: 5 },
    { line: 'Deciding what the plan needs {term} to prove', slot: 'term', aspects: ['concepts'], stage: 5 },
    { line: 'Asking what testimony would shift the balance of evidence', aspects: ['evidence', 'contradiction'], stage: 5 },
    { line: 'Marking what the corpus would have to show to settle it', aspects: ['evidence'], stage: 5 },
    { line: 'Sketching the shape of the argument before collecting its evidence', aspects: ['evidence'], stage: 5 },
  ],
  searching: [
    { line: 'Combing the catalogue for the primary passages' },
    { line: 'Sending the query to the corpus' },
    { line: 'Looking for the passage, not the paraphrase' },
    { line: 'Refusing the summary in place of the source' },
    { line: 'Tracing the concept back to where it is written down' },
    { line: 'Running the catalogue for where the argument actually lives' },
    { line: 'Following the term into the works that use it' },
    { line: 'Seeking the primary passage rather than a gloss' },
    { line: 'Checking the index before trusting the stack of hits' },
    { line: 'Querying the corpus for what was actually claimed' },
    { line: 'Letting the catalogue say where the evidence is and is not' },
    { line: 'Reading titles closely enough to know what to request' },
    { line: 'Hunting the passage that makes the claim, not the one that cites it' },
    { line: 'Asking which works in the corpus could possibly answer this' },
    { line: 'Looking in {work} for where the argument turns', slot: 'work', aspects: ['works'] },
    { line: 'Searching for passages on {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Running the catalogue for {term} rather than its gloss', slot: 'term', aspects: ['concepts'] },
    { line: 'Looking for where {from} and {to} are argued together', slot: 'from', aspects: ['relations'] },
    { line: 'Seeking the passages that put {term} to work', slot: 'term', aspects: ['concepts'] },
    { line: 'Checking whether {work} is indexed for what it actually argues', slot: 'work', aspects: ['works'] },
    { line: 'Looking for the section of {work} that carries the point', slot: 'work', aspects: ['works'] },
    { line: 'Asking where {term} is defined and where it is used', slot: 'term', aspects: ['concepts'] },
    { line: 'Searching the corpus for a passage that names {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Looking for whether {from} and {to} appear as linked claims', slot: 'from', aspects: ['relations'] },
    { line: 'Running a second query for {term} under its other name', slot: 'term', aspects: ['concepts'] },
    { line: 'Following {work} into the corpus and checking what was kept', slot: 'work', aspects: ['works'] },
    { line: 'Combing the catalogue for incidental mentions of {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Seeking where the argument about {from} actually begins', slot: 'from', aspects: ['relations'] },
    { line: 'Checking whether the corpus holds the primary text or only a commentary' },
    { line: 'Requesting passages that make a claim about {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Looking for the historical context the passage assumes', aspects: ['history'] },
    { line: 'Sending the query and reading the hits before judging them' },
    { line: 'Asking the corpus for evidence, not for a conclusion' },
    { line: 'Narrowing the search to works that could carry the claim', aspects: ['works'] },
    { line: 'Checking where the source actually states {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Looking for the passage a summary would have flattened', aspects: ['evidence'] },
    { line: 'Measuring the query against the vocabulary of the corpus' },
    { line: 'Trying the concept under the name the period used', aspects: ['history'] },
    { line: 'Waiting on the retrieval before calling anything found', aspects: ['evidence'] },
    { line: 'Comparing where {term} appears and where it is only named', slot: 'term', aspects: ['concepts'] },
    { line: 'Looking for the relation the sources draw between {from} and {to}', slot: 'from', aspects: ['relations'] },
    { line: 'Checking the catalogue for the works that first made the claim', aspects: ['works'] },
    { line: 'Asking which hit is primary and which is second-hand', aspects: ['evidence'] },
    { line: 'Looking for the material conditions each claim rests on', aspects: ['history', 'evidence'] },
    { line: 'Tracing how {term} transforms under different conditions', slot: 'term', aspects: ['concepts', 'contradiction'] },
    { line: 'Seeking evidence on both sides of the contradiction', aspects: ['contradiction'] },
  ],
  shortlisting: [
    { line: 'Separating what the evidence says from what the ideology says', aspects: ['evidence'] },
    { line: 'Weighing the candidates against the question they must answer' },
    { line: 'Keeping the load-bearing passages, discarding the rest', aspects: ['evidence'] },
    { line: 'Testing whether a passage carries the argument or merely mentions it', aspects: ['evidence'] },
    { line: 'Choosing what is worth reading in full' },
    { line: 'Sifting the hits for the passage that does real analytical work' },
    { line: 'Closing the gap between a mention and an argument', aspects: ['evidence'] },
    { line: 'Discarding what repeats the question in different words' },
    { line: 'Keeping the passage that states the mechanism and dropping the one that gestures at it', aspects: ['evidence'] },
    { line: 'Asking what each hit adds that the others do not' },
    { line: 'Separating primary argument from commentary on the argument', aspects: ['evidence'] },
    { line: 'Judging candidates by what they claim, not by their titles' },
    { line: 'Cutting hits that only confirm what is already established', aspects: ['evidence'] },
    { line: 'Weighing whether {work} is the source or a report of it', slot: 'work', aspects: ['works'] },
    { line: 'Keeping the passage that puts {term} to use', slot: 'term', aspects: ['concepts'] },
    { line: 'Testing which hits on {from} actually address {to}', slot: 'from', aspects: ['relations'] },
    { line: 'Choosing between two passages that claim to define {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Dropping the hit that only repeats {term} without developing it', slot: 'term', aspects: ['concepts'] },
    { line: 'Keeping the passage where {from} and {to} are argued together', slot: 'from', aspects: ['relations'] },
    { line: 'Checking whether a hit on {term} is about the right period', slot: 'term', aspects: ['history'] },
    { line: 'Weighing {work} against the question before reading it', slot: 'work', aspects: ['works'] },
    { line: 'Sorting the candidates on {term} into argument and aside', slot: 'term', aspects: ['concepts'] },
    { line: 'Asking which candidate would change the answer', aspects: ['evidence'] },
    { line: 'Keeping only what the report could actually cite', aspects: ['citations'] },
    { line: 'Cutting the passage that states {term} without evidence', slot: 'term', aspects: ['evidence'] },
    { line: 'Testing whether the hit mentions {to} or argues it', slot: 'to', aspects: ['relations'] },
    { line: 'Preferring the passage that names its own sources', aspects: ['citations'] },
    { line: 'Leaving aside hits that restate the plan', },
    { line: 'Marking the borderline passages for a later look' },
    { line: 'Choosing between depth and coverage on {term}', slot: 'term', aspects: ['concepts'] },
    { line: 'Rejecting the hit that contradicts the work it quotes', aspects: ['citations'] },
    { line: 'Keeping a candidate that complicates the plan rather than confirms it', aspects: ['contradiction'] },
    { line: 'Asking which passage would survive in the final report', aspects: ['citations'] },
    { line: 'Trimming the candidate list down to what one pass can read' },
    { line: 'Checking that each kept hit is about {term}, not adjacent to it', slot: 'term', aspects: ['concepts'] },
    { line: 'Weighing the passages for whether they contradict each other on {term}', slot: 'term', aspects: ['contradiction'] },
    { line: 'Keeping the passage that dates the claim', aspects: ['history'] },
    { line: 'Dropping what cannot be quoted without distortion', aspects: ['citations'] },
    { line: 'Sorting hits into the central and the merely relevant', aspects: ['evidence'] },
    { line: 'Choosing the passage that shows {from} working on {to}', slot: 'from', aspects: ['relations'] },
    { line: 'Refusing to pad the list with adjacent material', aspects: ['evidence'] },
    { line: 'Keeping the one passage that names the limit of the claim', aspects: ['contradiction'] },
    { line: 'Judging each hit by the question, not by its keyword match' },
    { line: 'Keeping the opposite side of the contradiction in view', aspects: ['contradiction'] },
    { line: 'Asking what conditions would shift the balance of evidence', aspects: ['contradiction', 'evidence'] },
    { line: 'Testing each claim against the conditions that produced it', aspects: ['history', 'evidence'] },
  ],
  reading: [
    { line: 'Reading the passage in the context of the whole argument' },
    { line: 'Recovering the conceptual context that makes the passage intelligible', aspects: ['concepts'] },
    { line: 'Reading the sources against the grain' },
    { line: 'Recovering the class relations sedimented in the archive', aspects: ['relations', 'history'] },
    { line: 'Reading the archive for its silences as well as its statements' },
    { line: 'Holding the contradiction open where the sources disagree', aspects: ['contradiction'] },
    { line: 'Tracing the mediation between text and social formation', aspects: ['relations'] },
    { line: 'Reading the passage for the historical specificity it carries', aspects: ['history'] },
    { line: 'Asking what the source assumes before it speaks' },
    { line: 'Following the argument through the section that contains it' },
    { line: 'Testing the claim against the passage it rests on', aspects: ['evidence'] },
    { line: 'Recovering the relations the text names and the ones it leaves implicit', aspects: ['relations', 'contradiction'] },
    { line: 'Reading past the summary to the argument underneath' },
    { line: 'Asking who the source is arguing against' },
    { line: 'Noticing where the text shifts from description to judgment' },
    { line: 'Reading for the claim that the citation actually supports', aspects: ['citations'] },
    { line: 'Taking the passage in its full section before quoting it', aspects: ['citations'] },
    { line: 'Checking the date of each claim against the period it describes', aspects: ['history'] },
    { line: 'Reading {work} for what it says about {term}', slot: 'work', aspects: ['works', 'concepts'] },
    { line: 'Checking what {work} claims about {from} and {to}', slot: 'work', aspects: ['works', 'relations'] },
    { line: 'Reading {work} against the grain on {term}', slot: 'work', aspects: ['works', 'concepts'] },
    { line: 'Asking whether {work} argues {from} or assumes it', slot: 'work', aspects: ['works', 'relations'] },
    { line: 'Reading the passages on {term} for their conceptual context', slot: 'term', aspects: ['concepts'] },
    { line: 'Comparing what {work} and {work2} make of the same question', slot: 'work2', aspects: ['works', 'contradiction'] },
    { line: 'Reading where {from} and {to} are joined in the text', slot: 'from', aspects: ['relations'] },
    { line: 'Checking whether {term} carries the same sense across passages', slot: 'term', aspects: ['concepts'] },
    { line: 'Asking what {work} leaves out about {term}', slot: 'work', aspects: ['works', 'concepts'] },
    { line: 'Reading {from} and {to} in the order the argument develops them', slot: 'from', aspects: ['relations'] },
    { line: 'Checking whether the passage on {term} dates its own claim', slot: 'term', aspects: ['history'] },
    { line: 'Reading the section around a claim about {term} before citing it', slot: 'term', aspects: ['citations'] },
    { line: 'Asking what {work} assumes the reader already knows', slot: 'work', aspects: ['works'] },
    { line: 'Comparing how {work} and {work2} each define {term}', slot: 'work', aspects: ['works', 'concepts'] },
    { line: 'Tracing where the passage on {from} breaks off from {to}', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Reading for the limit the source sets on its own claim', aspects: ['contradiction'] },
    { line: 'Checking whether the passage says {term} or only implies it', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Reading {work} for the historical moment it was written in', slot: 'work', aspects: ['history', 'works'] },
    { line: 'Asking what the passage on {term} cannot show', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Reading the argument on {from} in full before taking its conclusion', slot: 'from', aspects: ['relations', 'citations'] },
    { line: 'Noticing where {work} and {work2} answer different questions', slot: 'work2', aspects: ['works'] },
    { line: 'Checking whether the sources agree on what {term} means', slot: 'term', aspects: ['contradiction'] },
    { line: 'Reading the passage that first states {to} in {work}', slot: 'work', aspects: ['works', 'relations'] },
    { line: 'Asking what would count as evidence for {from} in these passages', slot: 'from', aspects: ['evidence'] },
    { line: 'Following the footnote to see what {work} depends on', slot: 'work', aspects: ['citations'] },
    { line: 'Reading the dispute that {from} and {to} belong to', slot: 'from', aspects: ['relations', 'history'] },
    { line: 'Reading for the concrete conditions behind each assertion', aspects: ['history', 'evidence'] },
    { line: 'Holding both aspects in view without forcing a verdict', aspects: ['contradiction'] },
    { line: 'Asking how each side could transform into the other', aspects: ['contradiction'] },
    { line: 'Distinguishing the principal contradiction from the minor ones', aspects: ['contradiction'] },
    { line: 'Asking what changes when the principal contradiction shifts', aspects: ['contradiction'] },
  ],
  harvesting: [
    { line: 'Marshalling the evidence for the record', aspects: ['evidence'] },
    { line: 'Checking each quotation against the text it came from', aspects: ['citations'] },
    { line: 'Refusing to let a passage float free of its historical moment', aspects: ['history'] },
    { line: 'Following the discovery chains through the corpus' },
    { line: 'Sifting the literature for the totality of relations', aspects: ['relations'] },
    { line: 'Collecting the passages that carry the argument forward', aspects: ['evidence'] },
    { line: 'Keeping each piece of evidence tied to its source', aspects: ['citations'] },
    { line: 'Tallying what the corpus can actually support', aspects: ['evidence'] },
    { line: 'Recording each source with the context it needs', aspects: ['citations'] },
    { line: 'Separating what was found from what was assumed', aspects: ['evidence'] },
    { line: 'Holding the evidence at the resolution the claim needs', aspects: ['evidence'] },
    { line: 'Keeping the citations exact and the inference small', aspects: ['citations'] },
    { line: 'Checking the quotes survive comparison with the passages', aspects: ['citations'] },
    { line: 'Assembling the record on {term} from what was actually read', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Gathering the evidence about {from} and {to}', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Drawing the argument out of {work}', slot: 'work', aspects: ['works'] },
    { line: 'Keeping the claims about {term} within what the corpus shows', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Recording what {work} actually says before paraphrasing it', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Collecting the passages where {from} and {to} meet', slot: 'from', aspects: ['relations'] },
    { line: 'Checking what the corpus says about {term} and what it only allows to be inferred', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Setting down the evidence on {from} with its dates', slot: 'from', aspects: ['history', 'evidence'] },
    { line: 'Gathering quotations from {work} with their contexts', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Noting where the evidence for {term} runs out', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Keeping each passage on {term} linked to its work', slot: 'term', aspects: ['citations'] },
    { line: 'Recording where {work} and {work2} agree on the record', slot: 'work2', aspects: ['works'] },
    { line: 'Collating the findings that bear on {from}', slot: 'from', aspects: ['relations'] },
    { line: 'Making sure the citations for {term} are the passages they claim to be', slot: 'term', aspects: ['citations'] },
    { line: 'Checking the discovery chain back to {work} is intact', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Sorting the evidence for {term} into strong and thin', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Collecting the passages that complicate {to}', slot: 'to', aspects: ['relations', 'contradiction'] },
    { line: 'Keeping the record honest about what {work} does not cover', slot: 'work', aspects: ['works', 'evidence'] },
    { line: 'Fixing the dates that the claim about {from} depends on', slot: 'from', aspects: ['history'] },
    { line: 'Writing down the evidence before the argument selects from it', aspects: ['evidence'] },
    { line: 'Asking which citation would fail under scrutiny first', aspects: ['citations'] },
    { line: 'Checking the passage exists as quoted in the corpus', aspects: ['citations'] },
    { line: 'Keeping the strongest counter-evidence in the record too', aspects: ['contradiction'] },
    { line: 'Assembling what {work} shows about {term} without smoothing the gaps', slot: 'work', aspects: ['works', 'concepts'] },
    { line: 'Recording the evidence for {from} and the evidence against it', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Keeping the notes close to the passages that produced them', aspects: ['citations'] },
    { line: 'Marking which claims about {term} rest on one source only', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Gathering the historical details that fix {term} in time', slot: 'term', aspects: ['history'] },
    { line: 'Checking the evidence is about {from} and not merely near it', slot: 'from', aspects: ['relations'] },
    { line: 'Bringing the findings on {to} together without flattening their differences', slot: 'to', aspects: ['relations', 'contradiction'] },
    { line: 'Keeping the evidence base wide enough for the report', aspects: ['evidence'] },
    { line: 'Tracing external appearances back to their inner causes', aspects: ['contradiction', 'evidence'] },
    { line: 'Asking how the internal contradiction gives rise to the outer form', aspects: ['contradiction'] },
    { line: 'Gathering the concrete conditions that explain each conflict', aspects: ['history', 'contradiction'] },
    { line: 'Recording both sides of the contradiction with their evidence', aspects: ['contradiction', 'evidence'] },
    { line: 'Noting where the evidence is insufficient to settle a dispute', aspects: ['evidence', 'contradiction'] },
  ],
  writing: [
    { line: 'Moving from the abstract to the concrete in the report' },
    { line: 'Rising from perceptual knowledge to rational knowledge', aspects: ['evidence'] },
    { line: 'Carrying a perceptual impression to conceptual comprehension', aspects: ['evidence'] },
    { line: 'Testing perceptual findings in the next cycle of practice', aspects: ['evidence'] },
    { line: 'Rendering the evidence as a concrete totality', aspects: ['evidence'] },
    { line: 'Writing the synthesis so no claim floats free of its material base', aspects: ['evidence'] },
    { line: 'Giving each claim its citation and its historical specificity', aspects: ['citations', 'history'] },
    { line: 'Unifying the sections through their real connections, not a summary', aspects: ['relations'] },
    { line: 'Rising from the evidence to the concrete without skipping mediation', aspects: ['relations'] },
    { line: 'Building the logical relations between the retrieved points', aspects: ['relations'] },
    { line: 'Turning a stack of points into a genuine argument' },
    { line: 'Keeping the critical edge instead of a clean taxonomy', aspects: ['contradiction'] },
    { line: 'Letting the evidence determine the order of the exposition', aspects: ['evidence'] },
    { line: 'Writing the answer from the evidence first, the framing second', aspects: ['evidence'] },
    { line: 'Keeping every paragraph tied to a cited passage', aspects: ['citations'] },
    { line: 'Saying what the corpus supports and what it leaves open', aspects: ['evidence'] },
    { line: 'Connecting {from} and {to} through the mediations the sources show', slot: 'from', aspects: ['relations'] },
    { line: 'Writing the synthesis so every claim about {term} stands on its citation', slot: 'term', aspects: ['citations'] },
    { line: 'Rising from the evidence on {term} to the concrete without skipping mediation', slot: 'term', aspects: ['concepts', 'relations'] },
    { line: 'Grounding the report in what {work} actually says', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Writing {from} and {to} as an argument, not a definition', slot: 'from', aspects: ['relations'] },
    { line: 'Giving {term} its historical specificity instead of a timeless definition', slot: 'term', aspects: ['history', 'concepts'] },
    { line: 'Letting {work} set the terms before bringing in the commentary', slot: 'work', aspects: ['works'] },
    { line: 'Showing how {from} produces or conditions {to} in the evidence', slot: 'from', aspects: ['relations'] },
    { line: 'Keeping the claims about {term} at the strength the passages allow', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Writing the conclusion around what {from} and {to} actually show', slot: 'from', aspects: ['relations'] },
    { line: 'Assembling the sections so {work} and {work2} speak in their own terms', slot: 'work2', aspects: ['works'] },
    { line: 'Drawing the argument out of {term} without overstating the sources', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Giving the report its contradictions instead of a tidy resolution', aspects: ['contradiction'] },
    { line: 'Writing citations first and inference after', aspects: ['citations'] },
    { line: 'Keeping the historical sequence straight in the exposition', aspects: ['history'] },
    { line: 'Saying plainly where the sources disagree about {term}', slot: 'term', aspects: ['contradiction'] },
    { line: 'Building the argument from the strongest evidence on {term}', slot: 'term', aspects: ['evidence'] },
    { line: 'Turning the record on {from} into a claim that can be checked', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Writing what {work} shows and what it only suggests', slot: 'work', aspects: ['works'] },
    { line: 'Keeping the report answerable to the question it was asked' },
    { line: 'Letting the relations among the findings structure the report', aspects: ['relations'] },
    { line: 'Giving each section its own evidence rather than borrowing across', aspects: ['evidence'] },
    { line: 'Writing {term} into its time and place rather than leaving it abstract', slot: 'term', aspects: ['history'] },
    { line: 'Making the synthesis show its work instead of asserting its conclusion', aspects: ['evidence'] },
    { line: 'Refusing to let {work} stand for a tradition it only belongs to', slot: 'work', aspects: ['works', 'contradiction'] },
    { line: 'Writing the tensions between {work} and {work2} into the argument', slot: 'work2', aspects: ['contradiction'] },
    { line: 'Keeping each section’s claims proportionate to its citations', aspects: ['citations'] },
    { line: 'Moving from perceptual reading toward rational comprehension', aspects: ['evidence'] },
    { line: 'Testing a tentative synthesis against the passages', aspects: ['evidence', 'contradiction'] },
    { line: 'Leaping from the perceptual to the rational in the synthesis', aspects: ['evidence'] },
    { line: 'Asking whether the draft has grasped the inner relation, not just the surface', aspects: ['relations'] },
    { line: 'Writing the principal tension without pretending to resolve it', aspects: ['contradiction'] },
    { line: 'Keeping the path from evidence to conclusion visible in the prose', aspects: ['evidence'] },
  ],
  rewriting: [
    { line: 'Correcting the draft where the sources do not carry it', aspects: ['citations', 'evidence'] },
    { line: 'Bringing the argument back in line with its citations', aspects: ['citations'] },
    { line: 'Tightening the prose against the base of evidence', aspects: ['evidence'] },
    { line: 'Restoring the contradiction the first draft smoothed over', aspects: ['contradiction'] },
    { line: 'Removing the claim that outruns its source', aspects: ['citations'] },
    { line: 'Reopening the point the first draft closed too early', aspects: ['contradiction'] },
    { line: 'Cutting the synthesis back to what the passages prove', aspects: ['evidence'] },
    { line: 'Putting the qualification back where the draft dropped it', aspects: ['contradiction'] },
    { line: 'Separating what the sources say from what the draft adds', aspects: ['citations'] },
    { line: 'Reducing the claim to the strength of its weakest citation', aspects: ['citations'] },
    { line: 'Returning to the passages wherever the prose drifted', aspects: ['citations'] },
    { line: 'Rewriting the passage where {term} was over-resolved', slot: 'term', aspects: ['concepts', 'contradiction'] },
    { line: 'Bringing every claim about {term} back within what the sources carry', slot: 'term', aspects: ['concepts', 'citations'] },
    { line: 'Tightening the argument on {from} against the citations', slot: 'from', aspects: ['relations', 'citations'] },
    { line: 'Restoring the tension between {from} and {to} that the draft smoothed over', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Returning to {work} where the draft paraphrased too freely', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Making {from} explain {to} without overclaiming causation', slot: 'from', aspects: ['relations'] },
    { line: 'Qualifying the claims on {term} to match the passages', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Separating {work} from the reading the draft attributed to it', slot: 'work', aspects: ['works'] },
    { line: 'Correcting where the draft merged {from} into {to}', slot: 'from', aspects: ['relations'] },
    { line: 'Returning the historical qualification to the claims on {term}', slot: 'term', aspects: ['history'] },
    { line: 'Cutting the passage that made {work} say more than it does', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Checking whether {work} and {work2} were blurred into one voice', slot: 'work2', aspects: ['works'] },
    { line: 'Reopening the question of {term} where the draft closed it', slot: 'term', aspects: ['concepts', 'contradiction'] },
    { line: 'Bringing the section on {from} down to the strength of its evidence', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Giving {term} a date again after the draft universalised it', slot: 'term', aspects: ['history'] },
    { line: 'Keeping the disagreement between {work} and {work2} in the revision', slot: 'work2', aspects: ['works', 'contradiction'] },
    { line: 'Removing the step where {from} was said to cause {to} absolutely', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Making the revised report answerable for {term} again', slot: 'term', aspects: ['concepts'] },
    { line: 'Restoring the citation that the draft’s strongest claim rested on', aspects: ['citations'] },
    { line: 'Rewriting the conclusion to match the evidence that actually survived', aspects: ['evidence'] },
    { line: 'Checking the rewritten claim still cites the passage it came from', aspects: ['citations'] },
    { line: 'Letting the sources set the boundaries of the revision', aspects: ['citations'] },
    { line: 'Undoing the synthesis where it went beyond the record', aspects: ['evidence'] },
    { line: 'Keeping the revised prose as specific as the passages allow', aspects: ['history'] },
    { line: 'Making the draft say less where the corpus says less', aspects: ['evidence'] },
    { line: 'Bringing the conflict between the sources back into view', aspects: ['contradiction'] },
    { line: 'Rewriting the inference so the citation still carries it', aspects: ['citations'] },
    { line: 'Removing the paragraph that summarised what had not been read', aspects: ['evidence'] },
    { line: 'Fixing the places where {term} was used in two senses at once', slot: 'term', aspects: ['concepts'] },
    { line: 'Restoring the difference between what {work} argues and what it reports', slot: 'work', aspects: ['works'] },
    { line: 'Tightening the claims about {from} so they stay checkable', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Keeping the unease in the revised argument where the sources warrant it', aspects: ['contradiction'] },
    { line: 'Reopening the synthesis where the first pass closed it too soon', aspects: ['contradiction'] },
    { line: 'Testing the draft against the next cycle of reading', aspects: ['evidence'] },
    { line: 'Checking that every suggested lens stays a suggestion', aspects: ['contradiction'] },
  ],
  reviewing: [
    { line: 'Testing the report for ideology posing as fact', aspects: ['contradiction'] },
    { line: 'Checking whether the conclusion follows from the concrete analysis', aspects: ['evidence'] },
    { line: 'Auditing the draft for reification and overreach', aspects: ['contradiction', 'evidence'] },
    { line: 'Cross-checking every claim against the passages it cites', aspects: ['citations'] },
    { line: 'Confirming no claim exceeds what the corpus can carry', aspects: ['evidence'] },
    { line: 'Checking where the sources were blurred into a single voice', aspects: ['contradiction'] },
    { line: 'Testing whether the report holds its contradictions open', aspects: ['contradiction'] },
    { line: 'Checking that later readings are not passed off as the primary voice', aspects: ['citations', 'history'] },
    { line: 'Reading the draft the way the field reads the passage' },
    { line: 'Asking where the argument outruns the evidence it cites', aspects: ['citations'] },
    { line: 'Checking each citation says what the report claims it says', aspects: ['citations'] },
    { line: 'Looking for the paragraph that resolves what the sources left contested', aspects: ['contradiction'] },
    { line: 'Testing the report’s claims against its own citations', aspects: ['citations'] },
    { line: 'Checking whether the treatment of {term} matches its sources', slot: 'term', aspects: ['concepts', 'citations'] },
    { line: 'Testing whether the report holds {from} and {to} in tension', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Checking the draft does not pass off later readings as {work}’s own voice', slot: 'work', aspects: ['works', 'history'] },
    { line: 'Asking whether {term} is defined rather than developed in the draft', slot: 'term', aspects: ['concepts'] },
    { line: 'Verifying every claim about {work} against the passage cited', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Checking the draft has not over-resolved the relation between {from} and {to}', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Testing whether the claims on {term} stay within the corpus', slot: 'term', aspects: ['concepts', 'evidence'] },
    { line: 'Checking whether {work} and {work2} were given their own voices', slot: 'work2', aspects: ['works'] },
    { line: 'Looking for places where {term} was universalised out of its period', slot: 'term', aspects: ['history'] },
    { line: 'Testing whether the report claims more about {from} than the sources show', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Checking the dates attached to claims about {term}', slot: 'term', aspects: ['history'] },
    { line: 'Asking whether {work} is quoted at the point it actually makes the claim', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Checking the conclusion on {from} is still supported by the body', slot: 'from', aspects: ['relations', 'evidence'] },
    { line: 'Looking for a citation that cannot bear the weight placed on it', aspects: ['citations'] },
    { line: 'Checking whether the report repeats the question or answers it' },
    { line: 'Auditing the distinctions the report makes between {term} and {term2}', slot: 'term2', aspects: ['concepts'] },
    { line: 'Testing whether the report’s periodisation of {from} matches the evidence', slot: 'from', aspects: ['history', 'relations'] },
    { line: 'Asking where the sources disagree and whether the draft says so', aspects: ['contradiction'] },
    { line: 'Checking that no citation is asked to speak for a whole tradition', aspects: ['citations'] },
    { line: 'Testing the report’s strongest claim against its weakest source', aspects: ['evidence', 'citations'] },
    { line: 'Checking the report gives the counter-evidence it found', aspects: ['contradiction'] },
    { line: 'Asking whether {term} carries one meaning throughout the report', slot: 'term', aspects: ['concepts'] },
    { line: 'Verifying that {from} is not quietly treated as identical to {to}', slot: 'from', aspects: ['relations', 'contradiction'] },
    { line: 'Reading the draft for claims that would need a source they lack', aspects: ['citations'] },
    { line: 'Testing whether the report’s synthesis is more than its sections averaged', aspects: ['relations'] },
    { line: 'Checking the argument about {term} survives a hostile reading', slot: 'term', aspects: ['concepts', 'contradiction'] },
    { line: 'Asking which paragraph the weakest evidence is doing the most work in', aspects: ['evidence'] },
    { line: 'Checking the report neither hides nor overstates the gaps', aspects: ['contradiction'] },
    { line: 'Confirming every quotation can be found in the text cited', aspects: ['citations'] },
    { line: 'Testing whether {work} is cited for what it says rather than what it implies', slot: 'work', aspects: ['works', 'citations'] },
    { line: 'Asking whether both sides of the contradiction were given their evidence', aspects: ['contradiction'] },
    { line: 'Checking whether what would shift the balance is stated', aspects: ['contradiction', 'evidence'] },
    { line: 'Keeping the suggested readings distinct from the evidence itself', aspects: ['contradiction', 'evidence'] },
  ],
  switching: [
    // Stage 1: what changed
    { line: 'Reading what the new method asks of the plan', stage: 0 },
    { line: 'Seeing how the new method redraws the question', stage: 0 },
    { line: 'Checking what the old plan assumed about method', stage: 0 },
    { line: 'Reopening the analytical frame to fit the new method', stage: 0 },
    // Stage 2: concepts under the new method
    { line: 'Recasting the concepts for the chosen approach', stage: 1 },
    { line: 'Reworking how {term} is approached under the new method', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Checking whether {term} still belongs under the new method', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Letting the new method reshape the questions on {term}', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Checking the plan’s categories survive the change of method', stage: 1 },
    // Stage 3: relations and ordering
    { line: 'Recasting the relation between {from} and {to} for the new method', slot: 'from', aspects: ['relations'], stage: 2 },
    { line: 'Rebuilding the argument frame around {from}', slot: 'from', aspects: ['relations'], stage: 2 },
    { line: 'Reordering the inquiry to match how the new method reads', stage: 2 },
    { line: 'Reorganising the sequence so the new method’s order holds', stage: 2 },
    // Stage 4: sub-questions
    { line: 'Reorganising the sub-questions under the new method', stage: 3 },
    { line: 'Checking which old sub-questions the new method can still carry', stage: 3 },
    { line: 'Deciding which sub-questions the new method makes redundant', stage: 3 },
    // Stage 5: scope and works
    { line: 'Renaming the scope of the plan for the new method', stage: 4 },
    { line: 'Reworking the plan’s treatment of {work} for the new method', slot: 'work', aspects: ['works'], stage: 4 },
    { line: 'Reopening {work} to the new method', slot: 'work', aspects: ['works'], stage: 4 },
    // Stage 6: evidence and continuity
    { line: 'Keeping the evidence while the method changes the route to it', aspects: ['evidence'], stage: 5 },
    { line: 'Setting out what the new method asks of the corpus', stage: 5 },
    { line: 'Keeping the findings while changing the frame that organises them', stage: 5 },
    { line: 'Reframing the inquiry without losing what it already established', stage: 5 },
  ],
  editing: [
    // Stage 1: read the amendment
    { line: 'Reading the amendment against the current plan', stage: 0 },
    { line: 'Applying the reader’s amendment to the direction of inquiry', stage: 0 },
    { line: 'Adjusting the plan to match the reader’s change', stage: 0 },
    { line: 'Amending the plan as directed', stage: 0 },
    // Stage 2: change the named part
    { line: 'Changing the plan where it was asked to change', stage: 1 },
    { line: 'Updating the sub-questions without disturbing the rest', stage: 1 },
    { line: 'Rewriting the sub-question on {term} as asked', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Updating the terminology around {term} as directed', slot: 'term', aspects: ['concepts'], stage: 1 },
    { line: 'Applying the request to the relation between {from} and {to}', slot: 'from', aspects: ['relations'], stage: 1 },
    { line: 'Replacing the wording on {to} without changing the intent', slot: 'to', aspects: ['relations'], stage: 1 },
    { line: 'Adjusting how the plan treats {work}', slot: 'work', aspects: ['works'], stage: 1 },
    { line: 'Reworking the plan’s wording on {from}', slot: 'from', aspects: ['relations'], stage: 1 },
    // Stage 3: scope where asked
    { line: 'Reworking the scope without losing the thread', stage: 2 },
    { line: 'Narrowing the plan where the reader asked for less', stage: 2 },
    { line: 'Widening the plan where the reader asked for more', stage: 2 },
    { line: 'Amending the scope on {term} without altering the rest', slot: 'term', aspects: ['concepts'], stage: 2 },
    { line: 'Fixing the plan in the one place the reader marked', stage: 2 },
    // Stage 4: keep the rest
    { line: 'Making the plan’s change without losing its existing shape', stage: 3 },
    { line: 'Keeping everything else fixed while the amendment lands', stage: 3 },
    { line: 'Checking the amendment does not undo the plan’s scope', stage: 3 },
    { line: 'Applying the change and leaving the rest of the inquiry alone', stage: 3 },
    { line: 'Folding the reader’s note into the plan', stage: 3 },
    { line: 'Taking the reader’s amendment as the new direction', stage: 3 },
  ],

}

function planAspects(ctx: FlavourContext): Set<FlavourAspect> {
  const present = new Set<FlavourAspect>()
  if (termsOf(ctx.plan, 'idea', 2).length > 0) present.add('concepts')
  if (relationsOf(ctx.plan, 1).length > 0) present.add('relations')
  if (termsOf(ctx.plan, 'work', 2).length > 0) present.add('works')
  return present
}

function slotValues(ctx: FlavourContext): Record<Slot, string[]> {
  const ideas = termsOf(ctx.plan, 'idea', 4)
  const works = termsOf(ctx.plan, 'work', 4)
  const relations = relationsOf(ctx.plan, 2)
  return {
    term: ideas,
    term2: ideas.slice(1),
    work: works.map((title) => `'${title}'`),
    work2: works.slice(1).map((title) => `'${title}'`),
    from: relations.map((relation) => relation.from),
    to: relations.map((relation) => relation.to),
  }
}

const PLACEHOLDER = /\{(term2?|work2?|from|to)\}/g

function placeholdersIn(line: string): Slot[] {
  const out: Slot[] = []
  for (const match of line.matchAll(PLACEHOLDER)) {
    out.push(match[1] as Slot)
  }
  return out
}

function fillLine(line: string, values: Record<Slot, string[]>, counts: Record<Slot, number>): string | null {
  let result = line
  for (const slot of placeholdersIn(line)) {
    const list = values[slot] ?? []
    if (list.length === 0) return null
    const value = list[counts[slot] % list.length] ?? ''
    counts[slot] += 1
    result = result.split(`{${slot}}`).join(value)
  }
  return result
}

function eligibleEntry(entry: Entry, aspects: Set<FlavourAspect>, values: Record<Slot, string[]>): boolean {
  for (const slot of placeholdersIn(entry.line)) {
    if ((values[slot] ?? []).length === 0) return false
  }
  const tags = entry.aspects ?? []
  if (tags.length === 0) return true
  if (aspects.size === 0) return entry.slot === undefined
  return tags.some((aspect) => aspects.has(aspect))
}

function hashSeed(text: string): number {
  let hash = 0
  for (let i = 0; i < text.length; i++) {
    hash = (hash * 31 + text.charCodeAt(i)) | 0
  }
  return Math.abs(hash)
}

function shuffle<T>(items: T[], seed: string): T[] {
  const out = [...items]
  let state = hashSeed(seed) || 1
  for (let i = out.length - 1; i > 0; i--) {
    state = (state * 1664525 + 1013904223) >>> 0
    const j = state % (i + 1)
    const tmp = out[i]!
    out[i] = out[j]!
    out[j] = tmp
  }
  return out
}

const stageCursor = new Map<string, number>()
const recentLines = new Map<string, string[]>()

const MAX_RECENT = 6

export function resetFlavourHistory(scope = ''): void {
  if (scope === '') {
    stageCursor.clear()
    recentLines.clear()
  } else {
    for (const key of [...stageCursor.keys()]) {
      if (key.startsWith(`${scope}:`)) stageCursor.delete(key)
    }
    for (const key of [...recentLines.keys()]) {
      if (key.startsWith(`${scope}:`)) recentLines.delete(key)
    }
  }
}

function selectEntries(key: FlavourKey, ctx: FlavourContext, seed: string, scope: string): string[] {
  const aspects = planAspects(ctx)
  const values = slotValues(ctx)
  const entries = BANK[key] ?? []
  const eligible = entries.filter((entry) => eligibleEntry(entry, aspects, values))
  const staged = eligible.some((entry) => entry.stage !== undefined)
  if (!staged) return flatEntries(key, eligible, seed, scope, values)
  const groups = new Map<number, Entry[]>()
  for (const entry of eligible) {
    const stage = entry.stage ?? 0
    const list = groups.get(stage) ?? []
    list.push(entry)
    groups.set(stage, list)
  }
  const recentKey = `${scope}:${key}`
  const recent = [...(recentLines.get(recentKey) ?? [])]
  const counts: Record<Slot, number> = { term: 0, term2: 0, work: 0, work2: 0, from: 0, to: 0 }
  const out: string[] = []
  for (const stage of [...groups.keys()].sort((a, b) => a - b)) {
    const pool = shuffle(groups.get(stage) ?? [], `${key}:${stage}:${seed}`)
    const cursorKey = `${scope}:${key}:${stage}`
    const cursor = stageCursor.get(cursorKey) ?? 0
    stageCursor.set(cursorKey, cursor + 1)
    const offset = pool.length > 0 ? cursor % pool.length : 0
    const ordered = [...pool.slice(offset), ...pool.slice(0, offset)]
    const withSlots = ordered.filter((entry) => placeholdersIn(entry.line).length > 0)
    const freshPool = withSlots.length > 0 ? withSlots : ordered
    const fresh = freshPool.find((entry) => !recent.includes(entry.line)) ?? freshPool[0]
    if (!fresh) continue
    const text = fillLine(fresh.line, values, counts)
    if (text !== null) {
      out.push(text)
      recent.push(fresh.line)
      if (recent.length > MAX_RECENT) recent.shift()
    }
  }
  recentLines.set(recentKey, recent)
  return out
}

function flatEntries(
  key: FlavourKey,
  eligible: Entry[],
  seed: string,
  scope: string,
  values: Record<Slot, string[]>,
): string[] {
  const shuffled = shuffle(eligible, `${key}:${seed}`)
  const cursorKey = `${scope}:${key}`
  const cursor = stageCursor.get(cursorKey) ?? 0
  stageCursor.set(cursorKey, cursor + 1)
  const offset = shuffled.length > 0 ? cursor % shuffled.length : 0
  const ordered = [...shuffled.slice(offset), ...shuffled.slice(0, offset)]
  const recentKey = `${scope}:${key}`
  const recent = recentLines.get(recentKey) ?? []
  const rotated = [...ordered.filter((entry) => !recent.includes(entry.line)), ...ordered.filter((entry) => recent.includes(entry.line))]
  const lead = rotated[0]
  if (lead) {
    const next = [...recent.filter((line) => line !== lead.line), lead.line].slice(-MAX_RECENT)
    recentLines.set(recentKey, next)
    ordered.splice(0, ordered.length, ...rotated)
  }
  const counts: Record<Slot, number> = { term: 0, term2: 0, work: 0, work2: 0, from: 0, to: 0 }
  const out: string[] = []
  for (const entry of ordered) {
    const text = fillLine(entry.line, values, counts)
    if (text !== null) out.push(text)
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
  const cycle = typeof ctx.cycle === 'number' && ctx.cycle > 0 ? ctx.cycle : 0
  const seed = `${clean(ctx.question)}:${(ctx.plan?.concepts ?? []).map((concept) => concept.term ?? '').join('|')}:${ctx.finished ?? 0}:${cycle}`
  return selectEntries(key, ctx, seed, clean(ctx.question))
}
