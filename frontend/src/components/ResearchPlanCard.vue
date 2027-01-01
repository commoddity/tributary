<script setup lang="ts">
import { computed, ref, toRef, watch } from 'vue'

import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import ResearchWorkRow from '@/components/ResearchWorkRow.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { CheckIcon, ChevronDownIcon, Trash2Icon } from '@lucide/vue'
import { useTopDownReveal } from '@/composables/useTopDownReveal'
import { relationWords } from '@/lib/plan-graph'
import { planSourceCount } from '@/lib/plan-diff'
import { PLAN_MAX_SOURCES } from '@/lib/research'

type PlanSubQuestion = { id: string; text: string; rationale?: string }
type PlanConcept = {
  id?: string
  term: string
  kind?: string
  period?: string
  sense?: string
  /** A few words for the diagram node, deliberately unlike `sense`. */
  gloss?: string
}
type PlanRelation = {
  from: string
  to: string
  relation: string
  sentence: string
  /** One sentence on what the relation means, shown under the bullet. */
  why?: string
}
type PlanGlossaryEntry = { term: string; definition: string }
type PlanWork = {
  title: string
  author?: string
  year?: number
  in_corpus: boolean
  kind?: string
  url?: string
  added_by_reader?: boolean
}

/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = withDefaults(
  defineProps<{
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  glossary?: PlanGlossaryEntry[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
  /** scoped is whether the harvest searches only the named works. */
  scoped?: boolean
  /** focusOnly is the reader's own choice, which reports when it could not be honoured. */
  focusOnly?: boolean
  expected?: PlanWork[]
  /** focusSuggestions are corpus works found during planning, split by kind. */
  focusSuggestions?: {
    books?: { title: string; author?: string; year?: number; in_corpus?: boolean; kind?: string; url?: string; why?: string; score?: number }[]
    articles?: { title: string; author?: string; year?: number; in_corpus?: boolean; kind?: string; url?: string; why?: string; score?: number }[]
    loading?: boolean
    none_reason?: string
  } | null
  /** True once the plan has been approved, so the card says so. */
  spent?: boolean
  failed?: boolean
  pendingAdded?: string[]
  /** pendingRemoved is listed with pendingAdded so the card shows staged removals too. */
  pendingRemoved?: string[]
  /** pendingExcluded and excludedWorks are titles the reader excluded from this research. */
  pendingExcluded?: string[]
  excludedWorks?: string[]
  /** editable is whether the card offers add-search and remove controls for an active plan. */
  editable?: boolean

  /** reveal steps through the plan the first time it lands in the transcript. */
  reveal?: boolean
  /** locked disables every control on the card while the plan is running. */
  locked?: boolean
  /** workKinds maps staged titles to their corpus media kind, so a pending addition lands in the right group. */
  workKinds?: Record<string, string>
  /** collapsible folds a finished report's plan to its header, closed until the reader opens it. */
  collapsible?: boolean
}>(),
  { editable: true, glossary: () => [], collapsible: false },
)

const emit = defineEmits<{
  addWork: [title: string]
  removeWork: [title: string]
  'update:focusOnly': [value: boolean]
  excludeWork: [title: string]
  browseWorks: []
  modifySection: [section: 'questions' | 'ideas']
  'reveal-tick': []
  'reveal-done': []
  'reveal-progress': [value: number]
}>()

const PLAN_INTRO =
  'Read the plan below before anything is retrieved, and tell me if it points the wrong way.'
const PLAN_COMPLETE = 'This plan is complete and can no longer be modified.'
const glossaryEntries = computed(() => props.glossary ?? [])
const planGuideItems = [
  'What I will investigate — the sub-questions the research will answer.',
  'Key terms — a short glossary when the plan uses an unfamiliar acronym, actor or idea.',
  'The ideas in play — the concepts the plan treats as central and what each means here.',
  'How the ideas connect — the diagram and arrows showing how those concepts relate.',
  'Focus Works (optional) — specific books or articles to include or exclude, and the scope that follows from them.',
]

const pendingRemoval = ref('')
const pendingExclude = ref('')
const pendingUnexclude = ref('')
const RULES_OPEN_KEY = 'ui.plan.rules_open'
const GUIDE_OPEN_KEY = 'ui.plan.guide_open'

function readStoredOpen(key: string): boolean {
  try {
    return localStorage.getItem(key) !== 'false'
  } catch {
    return true
  }
}

const rulesOpen = ref(readStoredOpen(RULES_OPEN_KEY))
const guideOpen = ref(readStoredOpen(GUIDE_OPEN_KEY))

watch(rulesOpen, (value) => {
  try {
    localStorage.setItem(RULES_OPEN_KEY, String(value))
  } catch {
    return
  }
})

watch(guideOpen, (value) => {
  try {
    localStorage.setItem(GUIDE_OPEN_KEY, String(value))
  } catch {
    return
  }
})

const FOLD_OPEN_KEY = 'ui.plan.finished_open'

function readFinishedOpen(): boolean {
  try {
    return localStorage.getItem(FOLD_OPEN_KEY) === 'true'
  } catch {
    return false
  }
}

const foldOpen = ref(readFinishedOpen())

watch(foldOpen, (value) => {
  try {
    localStorage.setItem(FOLD_OPEN_KEY, String(value))
  } catch {
    return
  }
})

function toggleFold() {
  foldOpen.value = !foldOpen.value
}

const lock = computed(() => props.spent === true || props.failed === true || props.locked === true)
const canModify = computed(() => props.editable === true && !lock.value)
const modifyButtonClass =
  'shrink-0 rounded-md border border-blue-300/70 bg-blue-50 px-2 py-0.5 text-[0.7rem] font-medium tracking-[0.12em] text-blue-700 uppercase hover:bg-blue-100 dark:border-blue-400/40 dark:bg-blue-500/15 dark:text-blue-300 dark:hover:bg-blue-500/25'

function askRemove(title: string) {
  if (lock.value) return
  pendingRemoval.value = title
}

function confirmRemove() {
  const title = pendingRemoval.value
  pendingRemoval.value = ''
  if (title === '') return
  emit('removeWork', title)
}

function onRemoveDialogOpen(open: boolean) {
  if (!open) pendingRemoval.value = ''
}

function confirmExclude() {
  const title = pendingExclude.value
  pendingExclude.value = ''
  if (title === '') return
  emit('excludeWork', title)
}

function onExcludeDialogOpen(open: boolean) {
  if (!open) pendingExclude.value = ''
}

function askUnexclude(title: string) {
  if (lock.value) return
  pendingUnexclude.value = title
}

function confirmUnexclude() {
  const title = pendingUnexclude.value
  pendingUnexclude.value = ''
  if (title === '') return
  emit('excludeWork', title)
}

function onUnexcludeDialogOpen(open: boolean) {
  if (!open) pendingUnexclude.value = ''
}

const concepts = computed(() => props.concepts ?? [])
/** ideas are what the research is about; sources are what it reads. */
const ideas = computed(() => concepts.value.filter((concept) => !isSource(concept)))
const works = computed(() => props.works ?? [])
const pendingAdded = computed(() => props.pendingAdded ?? [])
const pendingRemoved = computed(() => props.pendingRemoved ?? [])
const pendingExcluded = computed(() => props.pendingExcluded ?? [])
const excludedWorks = computed(() => props.excludedWorks ?? [])
const excludedKeys = computed(
  () =>
    new Set(
      [...excludedWorks.value, ...pendingExcluded.value].map((title) => title.trim().toLowerCase()),
    ),
)
function isExcluded(title: string): boolean {
  return excludedKeys.value.has(title.trim().toLowerCase())
}
function onFocusOnly(value: boolean) {
  if (lock.value) return
  emit('update:focusOnly', value)
}

function onAddWork(title: string) {
  if (lock.value || atSourceCeiling.value) return
  emit('addWork', title)
}

function onBrowseWorks() {
  if (lock.value || atSourceCeiling.value) return
  emit('browseWorks')
}
const heldWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && !pendingRemoved.value.includes(work.title)),
)
const removedWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && pendingRemoved.value.includes(work.title)),
)
const addedWorks = computed(() => {
  const held = new Set(works.value.map((work) => work.title.toLowerCase()))
  const seen = new Set<string>()
  return pendingAdded.value.filter((title) => {
    const key = title.trim().toLowerCase()
    if (key === '' || held.has(key) || seen.has(key)) return false
    seen.add(key)
    return true
  })
})
const backgroundWorks = computed(() => works.value.filter((work) => !work.in_corpus))

const sourceCount = computed(() =>
  planSourceCount({
    concepts: concepts.value.map((concept) => ({
      id: concept.id ?? '',
      term: concept.term,
      kind: concept.kind ?? '',
    })),
    pendingAdded: pendingAdded.value,
    pendingRemoved: pendingRemoved.value,
  }),
)
const atSourceCeiling = computed(() => sourceCount.value >= PLAN_MAX_SOURCES)
const atSourceLimit = computed(() => sourceCount.value > PLAN_MAX_SOURCES)

function workGroup(work: PlanWork): 'book' | 'article' | 'other' {
  const kind = (work.kind ?? '').toLowerCase().trim()
  if (kind === 'article') return 'article'
  if (kind === 'book' || kind === '') return 'book'
  return 'other'
}

function groupWorks(list: PlanWork[]) {
  const books: PlanWork[] = []
  const articles: PlanWork[] = []
  const other: PlanWork[] = []
  for (const work of list) {
    const group = workGroup(work)
    if (group === 'article') articles.push(work)
    else if (group === 'other') other.push(work)
    else books.push(work)
  }
  return { books, articles, other }
}

const heldWorkGroups = computed(() => groupWorks(heldWorks.value))
const addedWorkGroups = computed(() => {
  const byTitle = new Map<string, PlanWork>()
  for (const work of [...works.value, ...(props.expected ?? []), ...suggestionWorks.value]) {
    byTitle.set(work.title.trim().toLowerCase(), work as PlanWork)
  }
  const kinds = props.workKinds ?? {}
  return groupWorks(
    addedWorks.value.map((title) => {
      const known = byTitle.get(title.trim().toLowerCase())
      if (known && known.kind) return known
      const kind = known?.kind ?? kinds[title.trim().toLowerCase()]
      return { ...(known ?? { title, in_corpus: true }), kind }
    }),
  )
})
const removedWorkGroups = computed(() => groupWorks(removedWorks.value))

/** excludedEntries are the excluded titles with whatever metadata the plan knows. */
const excludedEntries = computed<PlanWork[]>(() => {
  const byTitle = new Map<string, PlanWork>()
  for (const work of works.value) byTitle.set(work.title.trim().toLowerCase(), work)
  for (const work of props.expected ?? []) byTitle.set(work.title.trim().toLowerCase(), work)
  const seen = new Set<string>()
  const out: PlanWork[] = []
  for (const title of [...excludedWorks.value, ...pendingExcluded.value]) {
    const key = title.trim().toLowerCase()
    if (key === '' || seen.has(key)) continue
    seen.add(key)
    const known = byTitle.get(key)
    out.push(known ?? { title, in_corpus: true })
  }
  return out
})

/** suggestedBooks and suggestedArticles exclude works already named in the plan. */
const SUGGESTION_CAP = 5
const suggestedBooks = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.books ?? [])
    .filter((work) => !named.has(work.title.trim().toLowerCase()))
    .slice(0, SUGGESTION_CAP)
})
const suggestedArticles = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.articles ?? [])
    .filter((work) => !named.has(work.title.trim().toLowerCase()))
    .slice(0, SUGGESTION_CAP)
})


const graphConcepts = computed(() => {
  const related = new Set<string>()
  for (const relation of props.relations ?? []) {
    related.add(relation.from)
    related.add(relation.to)
  }
  return concepts.value.filter((concept) => concept.id !== undefined && related.has(concept.id))
})
const relations = computed(() => props.relations ?? [])
const subQuestions = computed(() => props.subQuestions ?? [])


type ResearchWork = { title: string; author?: string; year?: number; kind?: string; url?: string; why?: string; score?: number }

function toResearchWork(work: {
  title: string
  author?: string
  year?: number
  kind?: string
  url?: string
  why?: string
  score?: number
}): ResearchWork {
  return { title: work.title, author: work.author, year: work.year, kind: work.kind, url: work.url, why: work.why, score: work.score }
}

function dedupeWorks(works: ResearchWork[]): ResearchWork[] {
  const seen = new Set<string>()
  const out: ResearchWork[] = []
  for (const work of works) {
    const key = work.title.trim().toLowerCase()
    if (key === '' || seen.has(key)) continue
    seen.add(key)
    out.push(work)
  }
  return out
}

const suggestionDefaults = computed<ResearchWork[]>(() => [
  ...suggestedBooks.value.map((work) => ({ ...toResearchWork(work), kind: work.kind ?? 'book' })),
  ...suggestedArticles.value.map((work) => ({ ...toResearchWork(work), kind: work.kind ?? 'article' })),
])
const suggestionWorks = computed<ResearchWork[]>(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return dedupeWorks(suggestionDefaults.value).filter(
    (work) => !named.has(work.title.trim().toLowerCase()),
  )
})
const suggestionBooks = computed<ResearchWork[]>(() =>
  suggestionWorks.value.filter((work) => (work.kind ?? 'book') === 'book'),
)
const suggestionArticles = computed<ResearchWork[]>(() =>
  suggestionWorks.value.filter((work) => work.kind === 'article'),
)
const suggestionOther = computed<ResearchWork[]>(() =>
  suggestionWorks.value.filter((work) => {
    const kind = work.kind ?? 'book'
    return kind !== 'book' && kind !== 'article'
  }),
)

const planSettled = computed(() => props.spent === true)
const hasSuggestionsSection = computed(
  () =>
    !planSettled.value &&
    (suggestionWorks.value.length > 0 ||
      Boolean(props.focusSuggestions?.loading) ||
      Boolean(props.focusSuggestions?.none_reason)),
)
const hasChosenFocusWorks = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0 ||
    excludedEntries.value.length > 0,
)
const hasSourcesSection = computed(
  () => hasChosenFocusWorks.value || hasSuggestionsSection.value || planSettled.value,
)

function pendingFocus(title: string): boolean {
  return pendingAdded.value.some((t) => t.toLowerCase() === title.toLowerCase())
}

const terms = computed(() => {
  const byID = new Map<string, string>()
  for (const concept of concepts.value) {
    if (concept.id) byID.set(concept.id, concept.term)
  }
  return byID
})

/** readableRelations is what the "How the ideas connect" list renders. */
const readableRelations = computed(() =>
  relations.value.map((relation) => ({
    termFrom: terms.value.get(relation.from) ?? '',
    termTo: terms.value.get(relation.to) ?? '',
    relation: relation.relation,
    why: (relation.why ?? '').trim(),
    fallback: relation.sentence,
  })),
)

/** conceptDetail is the part of an idea worth reading beside its name. */
function conceptDetail(concept: PlanConcept): string {
  const parts: string[] = []
  if (concept.sense && concept.sense.trim() !== '') parts.push(concept.sense.trim())
  // The period is information when the plan recorded one, and it is short.
  if (concept.period && concept.period.trim() !== '') parts.push(concept.period.trim())
  return parts.join(' · ')
}

const revealEnabled = toRef(() => props.reveal === true)
const root = ref<HTMLElement | null>(null)
const { revealing } = useTopDownReveal(
  revealEnabled,
  root,
  () => emit('reveal-tick'),
  () => emit('reveal-done'),
  undefined,
  undefined,
  (value) => emit('reveal-progress', value),
)
const graphVisible = computed(() => !revealing.value)
</script>

<template>
  <section
    ref="root"
    data-testid="research-plan"
    :inert="lock && !collapsible ? true : undefined"
    :data-locked="lock ? 'true' : undefined"
    :class="[
      revealing ? 'answer-reveal' : '',
      collapsible && !foldOpen ? 'overflow-hidden rounded-lg' : collapsible ? 'rounded-lg' : 'border-border rounded-lg border p-4',
    ]"
  >
    <button
      v-if="collapsible"
      type="button"
      class="plan-fold-header sticky top-0 z-10 flex w-full items-start gap-2 border border-emerald-300/70 bg-emerald-50/50 p-4 text-left text-emerald-950 dark:border-emerald-700/60 dark:bg-emerald-950/30 dark:text-emerald-100"
      :class="foldOpen ? 'is-open' : ''"
      :aria-expanded="foldOpen"
      aria-controls="research-plan-fold"
      data-testid="research-plan-fold-trigger"
      @click="toggleFold"
    >
      <span
        class="mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50"
        aria-hidden="true"
        data-testid="research-plan-fold-check"
      >
        <CheckIcon class="size-3" aria-hidden="true" />
      </span>
      <span class="min-w-0 flex-1">
        <h2 class="font-display text-sm tracking-[0.18em] uppercase">Research Plan</h2>
        <p
          class="mt-1 text-xs italic text-emerald-950/80 dark:text-emerald-100/80"
          data-testid="research-plan-fold-complete"
        >
          {{ PLAN_COMPLETE }}
        </p>
      </span>
      <ChevronDownIcon
        aria-hidden="true"
        class="mt-0.5 size-3.5 shrink-0 transition-transform duration-500 ease-in-out motion-reduce:transition-none"
        :class="foldOpen ? 'rotate-180' : ''"
        data-testid="research-plan-fold-chevron"
      />
    </button>
    <div v-else>
      <h2 class="font-display text-sm tracking-[0.18em] uppercase">Research Plan</h2>
      <p class="text-muted-foreground mt-1 text-xs italic">
        {{ spent || failed ? PLAN_COMPLETE : PLAN_INTRO }}
      </p>
      <Collapsible
        v-if="!spent && !failed"
        v-model:open="guideOpen"
        class="mt-3 rounded-md border border-blue-300/70 bg-blue-50/70 text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100"
        data-testid="research-plan-guide"
      >
        <CollapsibleTrigger
          class="group flex w-full items-center justify-between gap-2 px-3 py-2.5 text-left text-[0.75rem] leading-relaxed"
          data-testid="research-plan-guide-trigger"
        >
          <span class="font-semibold" data-testid="research-plan-guide-callout">
            This plan is a draft you can steer: change any part of it, or redirect the inquiry, before retrieval starts.
          </span>
          <ChevronDownIcon
            aria-hidden="true"
            class="size-3.5 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
          />
        </CollapsibleTrigger>
        <CollapsibleContent
          class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none"
        >
          <div
            class="border-t border-blue-300/70 px-3 py-2.5 text-[0.75rem] leading-relaxed dark:border-blue-800/60"
            data-testid="research-plan-guide-body"
            data-reveal-skip="true"
          >
            <ul class="flex list-disc flex-col gap-1 pl-4">
              <li v-for="item in planGuideItems" :key="item">{{ item }}</li>
            </ul>
          </div>
        </CollapsibleContent>
      </Collapsible>
    </div>

    <div
      :id="collapsible ? 'research-plan-fold' : undefined"
      :class="collapsible ? ['plan-accordion', foldOpen ? 'is-open' : ''] : undefined"
      :inert="collapsible && !foldOpen ? true : undefined"
      :data-testid="collapsible ? 'research-plan-fold' : undefined"
    >
    <div :class="collapsible ? 'plan-accordion-inner' : undefined">
    <div
      :class="collapsible ? 'border-border rounded-b-lg border-x border-b p-4' : undefined"
      :data-testid="collapsible ? 'research-plan-fold-body' : undefined"
    >

    <div v-if="glossaryEntries.length > 0" class="mt-4" data-testid="research-plan-glossary">
      <SectionHeading title="Key terms" note="Terms the plan uses that may be unfamiliar." />
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm">
        <li v-for="entry in glossaryEntries" :key="entry.term">
          <span class="font-medium">{{ entry.term }}</span>
          <span class="text-muted-foreground"> — {{ entry.definition }}</span>
        </li>
      </ul>
    </div>

    <div class="mt-4">
      <SectionHeading title="What I will investigate">
        <template v-if="canModify" #action>
          <button
            type="button"
            :class="modifyButtonClass"
            data-testid="research-plan-modify-questions"
            @click="emit('modifySection', 'questions')"
          >
            Modify
          </button>
        </template>
      </SectionHeading>
      <ol
        class="mt-2 flex list-decimal flex-col gap-3 pl-5 text-sm"
        data-testid="research-plan-questions"
      >
        <li v-for="(sub, index) in subQuestions" :key="sub.id">
          <span>{{ sub.text }}</span>
          <span
            v-if="sub.rationale"
            class="text-muted-foreground mt-0.5 block text-xs"
            data-testid="research-plan-rationale"
          >
            {{ sub.rationale }}
          </span>
          <span class="sr-only">Question {{ index + 1 }}</span>
        </li>
      </ol>
    </div>

    <div v-if="ideas.length > 0" class="mt-6">
      <SectionHeading title="The ideas in play" note="Each term is what the plan means by it here.">
        <template v-if="canModify" #action>
          <button
            type="button"
            :class="modifyButtonClass"
            data-testid="research-plan-modify-ideas"
            @click="emit('modifySection', 'ideas')"
          >
            Modify
          </button>
        </template>
      </SectionHeading>
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-concepts">
        <li v-for="concept in ideas" :key="concept.term + (concept.sense ?? '')">
          <span class="font-medium">{{ concept.term }}</span>
          <span v-if="conceptDetail(concept)" class="text-muted-foreground"> — {{ conceptDetail(concept) }}</span>
          <!-- Shown rather than left blank: a missing definition is the plan
               being thin, and silently omitting it hides that. -->
          <span v-else class="text-muted-foreground/70 italic"> — no definition given</span>
        </li>
      </ul>
    </div>

    <div v-if="graphConcepts.length > 0 || relations.length > 0" class="mt-6">
      <SectionHeading
        title="How the ideas connect"
        note="The diagram is the shape of the argument; the list below says what each arrow claims."
      />
      <ResearchPlanGraph
        v-if="graphConcepts.length > 0 && graphVisible"
        :concepts="graphConcepts"
        :relations="relations"
        class="mt-3"
      />
      <ul v-if="relations.length > 0" class="mt-3 flex flex-col gap-2 text-sm" data-testid="research-plan-relations">
        <li v-for="relation in readableRelations" :key="relation.fallback">
          <template v-if="relation.termFrom && relation.termTo">
            <span class="flex flex-wrap items-baseline gap-1.5">
              <span class="font-medium">{{ relation.termFrom }}</span>
              <span class="text-muted-foreground flex items-baseline gap-1">
                <span aria-hidden="true">→</span>
                <span class="italic">{{ relationWords(relation.relation) }}</span>
                <span aria-hidden="true">→</span>
              </span>
              <span class="font-medium">{{ relation.termTo }}</span>
            </span>
            <span v-if="relation.why" class="text-muted-foreground mt-0.5 block text-xs">{{ relation.why }}</span>
          </template>
          <span v-else class="text-muted-foreground">{{ relation.fallback }}</span>
        </li>
      </ul>
    </div>

    <div
      v-if="hasSourcesSection"
      class="mt-6"
    >
      <div data-testid="research-plan-focus-combined">
        <div
          class="border-border bg-card flex flex-col rounded-lg border"
          data-testid="research-plan-suggestions"
        >
          <div
            class="border-border bg-card flex shrink-0 flex-col gap-3 p-3"
            :class="planSettled ? 'rounded-lg' : 'rounded-t-lg'"
            data-testid="research-plan-focus-header"
          >
            <div class="flex flex-col gap-0.5">
              <h3 class="font-display text-xs tracking-[0.14em] uppercase">
                {{ planSettled ? 'Focus Works' : 'Focus Works (optional)' }}
              </h3>
              <p class="text-muted-foreground text-xs italic">
                {{
                  planSettled
                    ? 'Works selected for this plan.'
                    : 'Works selected for this plan, and suggestions from the library.'
                }}
              </p>
              <p
                v-if="sourceCount > 0"
                class="text-muted-foreground text-[0.68rem]"
                data-testid="research-plan-source-count"
              >
                {{ sourceCount }} of {{ PLAN_MAX_SOURCES }} sources in this plan
              </p>
              <p
                v-if="atSourceLimit"
                class="text-destructive text-[0.68rem] font-medium"
                data-testid="research-plan-source-limit"
              >
                This plan already exceeds the {{ PLAN_MAX_SOURCES }}-source limit. Remove a source before
                adding or starting research.
              </p>
              <p
                v-else-if="atSourceCeiling"
                class="text-amber-700 text-[0.68rem] font-medium dark:text-amber-400"
                data-testid="research-plan-source-ceiling"
              >
                This plan has reached the {{ PLAN_MAX_SOURCES }}-source limit. Remove a source to add
                another.
              </p>
            </div>

            <p
              v-if="!planSettled"
              class="text-muted-foreground text-xs font-semibold"
              data-testid="research-plan-suggestions-subtitle"
            >Adding focus works is optional: without them, the research agent searches the whole corpus; adding them ensures specific works are included.</p>

            <Collapsible
              v-if="!planSettled"
              v-model:open="rulesOpen"
              :disabled="lock"
              class="rounded-md border border-blue-300/70 bg-blue-50/70 text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100"
              :class="lock ? 'pointer-events-none opacity-70' : ''"
              data-testid="research-plan-rules"
            >
              <CollapsibleTrigger
                class="group flex w-full items-center justify-between gap-2 px-3 py-2.5 text-left text-[0.75rem] leading-relaxed"
                data-testid="research-plan-rules-trigger"
              >
                <span class="font-semibold" data-testid="research-plan-rules-callout">
                  How focus works, suggestions and exclusions work:
                </span>
                <ChevronDownIcon
                  aria-hidden="true"
                  class="size-3.5 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
                />
              </CollapsibleTrigger>
              <CollapsibleContent
                class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none"
              >
                <div
                  class="border-t border-blue-300/70 px-3 py-2.5 text-[0.75rem] leading-relaxed dark:border-blue-800/60"
                  data-testid="research-plan-rules-body"
                  data-reveal-skip="true"
                >
                  <div class="flex flex-col gap-0.5">
                    <span>
                      • <span class="font-medium">Adding a focus work or suggestion</span> forces it to be
                      included in the research.
                    </span>
                    <span>
                      • <span class="font-medium">Leaving a suggestion unadded</span> means it may be
                      included by the wider corpus search, but that is not guaranteed.
                    </span>
                    <span>
                      • <span class="font-medium">Excluding a focus work or suggestion</span> guarantees it
                      is strictly left out of research.
                    </span>
                  </div>
                </div>
              </CollapsibleContent>
            </Collapsible>

            <div
              v-if="
                heldWorks.length + addedWorks.length + removedWorks.length > 0 ||
                (heldWorks.length + addedWorks.length > 0 && !spent && !failed)
              "
              class="flex flex-col overflow-hidden rounded-md border border-emerald-300/70 bg-emerald-50/50 text-emerald-950 dark:border-emerald-700/60 dark:bg-emerald-950/30 dark:text-emerald-100"
              data-testid="research-plan-focus-works-section"
            >
              <div
                v-if="editable && !spent && !failed"
                class="border-border bg-muted/30 flex flex-col gap-1 border-b px-2 py-1.5"
                data-testid="research-plan-focus-scope"
              >
                <div class="flex items-center gap-2">
                  <Switch
                    id="research-plan-focus-only"
                    :model-value="props.focusOnly === true"
                    :disabled="lock"
                    data-testid="research-plan-focus-only"
                    @update:model-value="onFocusOnly($event === true)"
                  />
                  <label for="research-plan-focus-only" class="text-xs font-medium" data-testid="research-plan-focus-only-label">
                    {{ props.focusOnly ? 'Only include these works' : 'Include these works' }}
                  </label>
                </div>
                <p class="text-muted-foreground text-xs" data-testid="research-plan-focus-only-hint">
                  {{
                    props.focusOnly
                      ? 'Searches these works and nothing else. Note that a question they do not answer will go unanswered.'
                      : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.'
                  }}
                </p>
              </div>

              <div class="flex flex-col gap-2 p-2" data-testid="research-plan-works">
                <div
                  v-if="removedWorkGroups.books.length > 0 || addedWorkGroups.books.length > 0 || heldWorkGroups.books.length > 0"
                  class="flex flex-col gap-1"
                  data-testid="research-plan-works-books"
                >
                  <span class="text-[0.62rem] font-medium tracking-[0.1em] uppercase">Books</span>
                  <ul class="flex flex-col gap-1.5 text-sm">
                    <li v-for="work in removedWorkGroups.books" :key="'rm-book-' + work.title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic line-through opacity-50">{{ work.title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">will be removed</span>
                      </span>
                    </li>
                    <li
                      v-for="work in heldWorkGroups.books"
                      :key="work.title"
                      class="flex items-center justify-between gap-2"
                      :class="
                        work.added_by_reader
                          ? '-mx-1.5 rounded border border-blue-300/70 bg-blue-50/70 px-1.5 py-0.5 text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100'
                          : ''
                      "
                    >
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ work.title }}</span>
                        <span
                          v-if="work.added_by_reader"
                          class="ml-1 rounded bg-blue-100 px-1 py-0.5 text-[0.62rem] font-medium text-blue-800 dark:bg-blue-900/60 dark:text-blue-200"
                        >
                          your pick
                        </span>
                        <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                        <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        :class="
                          work.added_by_reader
                            ? 'shrink-0 text-blue-800/80 hover:text-red-600 disabled:pointer-events-none disabled:opacity-50 dark:text-blue-200/80 dark:hover:text-red-400'
                            : 'text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400'
                        "
                        :disabled="lock"
                        :aria-label="`Remove ${work.title}`"
                        data-testid="research-plan-card-remove-work"
                        @click="askRemove(work.title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                    <li v-for="title in addedWorkGroups.books.map((work) => work.title)" :key="'add-book-' + title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        class="text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400"
                        :disabled="lock"
                        :aria-label="`Remove ${title}`"
                        data-testid="research-plan-card-remove-added"
                        @click="askRemove(title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                  </ul>
                </div>

                <div
                  v-if="removedWorkGroups.articles.length > 0 || addedWorkGroups.articles.length > 0 || heldWorkGroups.articles.length > 0"
                  class="flex flex-col gap-1"
                  data-testid="research-plan-works-articles"
                >
                  <span class="text-[0.62rem] font-medium tracking-[0.1em] uppercase">Articles</span>
                  <ul class="flex flex-col gap-1.5 text-sm">
                    <li v-for="work in removedWorkGroups.articles" :key="'rm-article-' + work.title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic line-through opacity-50">{{ work.title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">will be removed</span>
                      </span>
                    </li>
                    <li
                      v-for="work in heldWorkGroups.articles"
                      :key="work.title"
                      class="flex items-center justify-between gap-2"
                      :class="
                        work.added_by_reader
                          ? '-mx-1.5 rounded border border-blue-300/70 bg-blue-50/70 px-1.5 py-0.5 text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100'
                          : ''
                      "
                    >
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ work.title }}</span>
                        <span
                          v-if="work.added_by_reader"
                          class="ml-1 rounded bg-blue-100 px-1 py-0.5 text-[0.62rem] font-medium text-blue-800 dark:bg-blue-900/60 dark:text-blue-200"
                        >
                          your pick
                        </span>
                        <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                        <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        :class="
                          work.added_by_reader
                            ? 'shrink-0 text-blue-800/80 hover:text-red-600 disabled:pointer-events-none disabled:opacity-50 dark:text-blue-200/80 dark:hover:text-red-400'
                            : 'text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400'
                        "
                        :disabled="lock"
                        :aria-label="`Remove ${work.title}`"
                        data-testid="research-plan-card-remove-work"
                        @click="askRemove(work.title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                    <li v-for="title in addedWorkGroups.articles.map((work) => work.title)" :key="'add-article-' + title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        class="text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400"
                        :disabled="lock"
                        :aria-label="`Remove ${title}`"
                        data-testid="research-plan-card-remove-added"
                        @click="askRemove(title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                  </ul>
                </div>

                <div
                  v-if="removedWorkGroups.other.length > 0 || addedWorkGroups.other.length > 0 || heldWorkGroups.other.length > 0"
                  class="flex flex-col gap-1"
                  data-testid="research-plan-works-other"
                >
                  <span class="text-[0.62rem] font-medium tracking-[0.1em] uppercase">Other</span>
                  <ul class="flex flex-col gap-1.5 text-sm">
                    <li v-for="work in removedWorkGroups.other" :key="'rm-other-' + work.title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic line-through opacity-50">{{ work.title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">will be removed</span>
                      </span>
                    </li>
                    <li
                      v-for="work in heldWorkGroups.other"
                      :key="work.title"
                      class="flex items-center justify-between gap-2"
                      :class="
                        work.added_by_reader
                          ? '-mx-1.5 rounded border border-blue-300/70 bg-blue-50/70 px-1.5 py-0.5 text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100'
                          : ''
                      "
                    >
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ work.title }}</span>
                        <span
                          v-if="work.added_by_reader"
                          class="ml-1 rounded bg-blue-100 px-1 py-0.5 text-[0.62rem] font-medium text-blue-800 dark:bg-blue-900/60 dark:text-blue-200"
                        >
                          your pick
                        </span>
                        <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                        <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        :class="
                          work.added_by_reader
                            ? 'shrink-0 text-blue-800/80 hover:text-red-600 disabled:pointer-events-none disabled:opacity-50 dark:text-blue-200/80 dark:hover:text-red-400'
                            : 'text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400'
                        "
                        :disabled="lock"
                        :aria-label="`Remove ${work.title}`"
                        data-testid="research-plan-card-remove-work"
                        @click="askRemove(work.title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                    <li v-for="title in addedWorkGroups.other.map((work) => work.title)" :key="'add-other-' + title" class="flex items-center justify-between gap-2">
                      <span class="min-w-0">
                        <span class="font-medium italic">{{ title }}</span>
                        <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
                      </span>
                      <button
                        v-if="editable && !spent && !failed"
                        type="button"
                        class="text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400"
                        :disabled="lock"
                        :aria-label="`Remove ${title}`"
                        data-testid="research-plan-card-remove-added"
                        @click="askRemove(title)"
                      >
                        <Trash2Icon aria-hidden="true" class="size-3.5" />
                      </button>
                    </li>
                  </ul>
                </div>
              </div>
            </div>
            <div
              v-if="excludedEntries.length > 0"
              class="flex flex-col gap-1.5 rounded-md border border-red-300/70 bg-red-50/50 p-2 text-red-950 dark:border-red-700/60 dark:bg-red-950/30 dark:text-red-100"
              data-testid="research-plan-excluded-works-section"
            >
              <span class="text-[0.62rem] font-medium tracking-[0.1em] uppercase">Excluded works</span>
              <ul class="flex flex-col gap-1.5 text-sm" data-testid="research-plan-excluded-works">
                <li v-for="work in excludedEntries" :key="'ex-' + work.title" class="flex items-center justify-between gap-2">
                  <span class="min-w-0">
                    <span class="font-medium italic line-through opacity-80">{{ work.title }}</span>
                    <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                    <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                  </span>
                  <button
                    v-if="editable && !spent && !failed"
                    type="button"
                    class="text-red-800/80 hover:text-foreground shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-red-200/80"
                    :disabled="lock"
                    :aria-label="`Remove ${work.title} from exclusions`"
                    data-testid="research-plan-excluded-remove"
                    @click="askUnexclude(work.title)"
                  >
                    <Trash2Icon aria-hidden="true" class="size-3.5" />
                  </button>
                </li>
              </ul>
            </div>
            <p
              v-if="planSettled && !hasChosenFocusWorks"
              class="text-muted-foreground text-xs italic"
              data-testid="research-plan-no-focus-works"
            >
              No focus works
            </p>
            <p
              v-if="backgroundWorks.length > 0"
              class="text-muted-foreground text-xs italic"
              data-testid="research-plan-missing-works"
            >
              {{ scoped ? 'Not in this library, so they cannot be read:' : 'Not in this library, so they are not read directly:' }}
              <span v-for="(work, index) in backgroundWorks" :key="work.title">
                {{ work.title }}<span v-if="index < backgroundWorks.length - 1">, </span>
              </span>.
            </p>
          </div>

          <div
            v-if="!planSettled"
            class="border-border flex flex-col gap-2 border-t px-3 pt-3 pb-3"
            data-testid="research-plan-suggestions-body"
          >
            <div class="flex flex-col gap-2" data-testid="research-plan-suggestions-header">
              <div class="flex items-start justify-between gap-2">
                <div class="flex flex-col gap-0.5">
                  <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase" data-testid="research-plan-suggestions-heading">Suggestions</span>
                </div>
              </div>
            </div>

            <div class="flex flex-col gap-2" data-testid="research-plan-suggestions-list">
            <p
              v-if="focusSuggestions?.loading"
              class="text-muted-foreground text-xs"
              data-testid="research-plan-focus-card-loading"
            >
              Searching the library for relevant books and articles…
            </p>
            <p
              v-else-if="suggestionWorks.length === 0 && focusSuggestions?.none_reason"
              class="text-muted-foreground text-xs italic"
              data-testid="research-plan-focus-card-none"
            >
              {{ focusSuggestions.none_reason }}
            </p>

            <div
              v-if="suggestionBooks.length > 0"
              class="flex flex-col gap-1"
              data-testid="research-plan-suggestion-books"
            >
              <span class="text-muted-foreground text-[0.62rem] tracking-[0.1em] uppercase">Books</span>
              <ul class="flex flex-col gap-1.5 text-xs" data-testid="research-plan-expected-list">
                <ResearchWorkRow
                  v-for="work in suggestionBooks"
                  :key="'sb-' + work.title"
                  :work="work"
                  :excluded="isExcluded(work.title)"
                  :pending="pendingFocus(work.title)"
                  :disabled="lock || atSourceCeiling"
                  :allow-exclude="false"
                  @add="onAddWork"
                  @remove="(title) => emit('removeWork', title)"
                />
              </ul>
            </div>
            <div
              v-if="suggestionArticles.length > 0"
              class="flex flex-col gap-1"
              data-testid="research-plan-suggestion-articles"
            >
              <span class="text-muted-foreground text-[0.62rem] tracking-[0.1em] uppercase">Articles</span>
              <ul class="flex flex-col gap-1.5 text-xs" data-testid="research-plan-expected-list">
                <ResearchWorkRow
                  v-for="work in suggestionArticles"
                  :key="'sa-' + work.title"
                  :work="work"
                  :excluded="isExcluded(work.title)"
                  :pending="pendingFocus(work.title)"
                  :disabled="lock || atSourceCeiling"
                  :allow-exclude="false"
                  @add="onAddWork"
                  @remove="(title) => emit('removeWork', title)"
                />
              </ul>
            </div>
            <div class="flex flex-col gap-2">
              <div
                v-if="suggestionOther.length > 0"
                class="flex flex-col gap-1"
                data-testid="research-plan-suggestion-other"
              >
                <span class="text-muted-foreground text-[0.62rem] tracking-[0.1em] uppercase">Other</span>
                <ul class="flex flex-col gap-1.5 text-xs" data-testid="research-plan-expected-list">
                  <ResearchWorkRow
                    v-for="work in suggestionOther"
                    :key="'so-' + work.title"
                    :work="work"
                    :excluded="isExcluded(work.title)"
                    :pending="pendingFocus(work.title)"
                    :disabled="lock || atSourceCeiling"
                    :allow-exclude="false"
                    @add="onAddWork"
                    @remove="(title) => emit('removeWork', title)"
                  />
                </ul>
              </div>
            </div>
          </div>
          <div
            v-if="!spent && !failed"
            class="border-border flex shrink-0 flex-col border-t px-3 py-2"
            data-testid="research-plan-browse-works-pin"
          >
            <Button
              type="button"
              size="sm"
              class="w-full border border-blue-300/70 bg-blue-50 text-blue-700 hover:bg-blue-100 dark:border-blue-400/40 dark:bg-blue-500/15 dark:text-blue-300 dark:hover:bg-blue-500/25"
              :disabled="lock || atSourceCeiling"
              data-testid="research-plan-card-browse-works"
              @click="onBrowseWorks"
            >Search for more focus works</Button>
          </div>
          </div>
        </div>
      </div>
    </div>
    <ConfirmDialog
      :open="pendingRemoval !== ''"
      title="Remove this work from the plan?"
      :description="`${pendingRemoval} will be removed from the focus works for this research.`"
      confirm-label="Remove work"
      cancel-label="Keep work"
      destructive
      testid="research-plan-card-remove-confirm"
      @update:open="onRemoveDialogOpen"
      @confirm="confirmRemove"
    />
    <ConfirmDialog
      :open="pendingExclude !== ''"
      title="Exclude this work from the research?"
      :description="`${pendingExclude} will be excluded from this research: it will not be searched or cited, even if the wider corpus search finds it.`"
      confirm-label="Exclude work"
      cancel-label="Keep work"
      destructive
      testid="research-plan-card-exclude-confirm"
      @update:open="onExcludeDialogOpen"
      @confirm="confirmExclude"
    />
    <ConfirmDialog
      :open="pendingUnexclude !== ''"
      title="Remove this work from the exclusions?"
      :description="`${pendingUnexclude} will no longer be excluded, so the corpus search may include and cite it again.`"
      confirm-label="Remove exclusion"
      cancel-label="Keep excluded"
      testid="research-plan-card-unexclude-confirm"
      @update:open="onUnexcludeDialogOpen"
      @confirm="confirmUnexclude"
    />

    <p
      v-if="failed"
      class="text-muted-foreground mt-6 border-t pt-4 text-xs italic"
      data-testid="research-plan-failed"
    >
      This research stopped before it could finish, so this plan can no longer be
      started. Asking the question again is the way forward.
    </p>
    <p
      v-else-if="spent"
      class="text-muted-foreground mt-6 border-t pt-4 text-xs italic"
      data-testid="research-plan-spent"
    >
      This plan has been approved, so these controls no longer apply.
    </p>
    </div>
    </div>
    </div>
  </section>
</template>

<style scoped>
.plan-fold-header {
  border-radius: var(--radius);
  transition:
    border-bottom-left-radius 500ms ease-in-out,
    border-bottom-right-radius 500ms ease-in-out;
}

.plan-fold-header.is-open {
  border-bottom-left-radius: 0;
  border-bottom-right-radius: 0;
}

.plan-accordion {
  display: grid;
  grid-template-rows: 0fr;
  overflow: hidden;
  opacity: 0;
  overflow-anchor: none;
  transition:
    grid-template-rows 500ms ease-in-out,
    opacity 500ms ease-in-out;
}

.plan-accordion.is-open {
  grid-template-rows: 1fr;
  opacity: 1;
}

.plan-accordion-inner {
  min-height: 0;
  overflow: hidden;
  overflow-anchor: none;
}

@media (prefers-reduced-motion: reduce) {
  .plan-fold-header,
  .plan-accordion {
    transition: none;
  }
}
</style>
