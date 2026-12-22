<script setup lang="ts">
import { computed, nextTick, ref, toRef, watch } from 'vue'

import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import TypewriterText from '@/components/TypewriterText.vue'
import ResearchWorkRow from '@/components/ResearchWorkRow.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { ChevronDownIcon, Trash2Icon } from '@lucide/vue'
import { useSequentialReveal } from '@/composables/useSequentialReveal'
import { relationWords } from '@/lib/plan-graph'
import { summaryPoints } from '@/lib/summary-points'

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
type PlanWork = { title: string; author?: string; year?: number; in_corpus: boolean; kind?: string; url?: string }

/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = defineProps<{
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
  /** scoped is whether the harvest searches only the named works. */
  scoped?: boolean
  /** focusOnly is the reader's own choice, which reports when it could not be honoured. */
  focusOnly?: boolean
  expected?: PlanWork[]
  /** focusSuggestions are corpus works found during planning, split by kind. */
  focusSuggestions?: {
    books?: { title: string; author?: string; year?: number; in_corpus?: boolean; kind?: string; url?: string }[]
    articles?: { title: string; author?: string; year?: number; in_corpus?: boolean; kind?: string; url?: string }[]
    summary?: string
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
  /** stickyFocus pins the Focus Works panel under the question while planning is active. */
  stickyFocus?: boolean
  /** locked disables every control on the card while the plan is running. */
  locked?: boolean
}>()

const emit = defineEmits<{
  addWork: [title: string]
  removeWork: [title: string]
  'update:focusOnly': [value: boolean]
  excludeWork: [title: string]
  browseWorks: []
  'reveal-tick': []
  'reveal-done': []
}>()

const PLAN_INTRO =
  'Read the plan below before anything is retrieved, and tell me if it points the wrong way.'

const pendingRemoval = ref('')
const pendingExclude = ref('')
const pendingUnexclude = ref('')
const RULES_OPEN_KEY = 'tributary.plan.rules_open'

function readRulesOpen(): boolean {
  try {
    return localStorage.getItem(RULES_OPEN_KEY) !== 'false'
  } catch {
    return true
  }
}

const rulesOpen = ref(readRulesOpen())

watch(rulesOpen, (value) => {
  try {
    localStorage.setItem(RULES_OPEN_KEY, String(value))
  } catch {
    return
  }
})

const lock = computed(() => props.spent === true || props.failed === true || props.locked === true)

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

function askExclude(title: string) {
  if (lock.value) return
  pendingExclude.value = title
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
function toggleExclude(title: string) {
  if (lock.value) return
  if (isExcluded(title)) {
    askUnexclude(title)
    return
  }
  askExclude(title)
}

function onFocusOnly(value: boolean) {
  if (lock.value) return
  emit('update:focusOnly', value)
}

function onAddWork(title: string) {
  if (lock.value) return
  emit('addWork', title)
}

function onBrowseWorks() {
  if (lock.value) return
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

/** expectedWorks excludes the reader's focus, and is empty under confinement: a
 * closed search cannot return anything the focus list does not already hold. */
const expectedWorks = computed(() => {
  if (props.scoped) return []
  const named = new Set(works.value.map((work) => work.title.toLowerCase()))
  return (props.expected ?? []).filter((work) => !named.has(work.title.toLowerCase()))
})

/** suggestedBooks and suggestedArticles exclude works already named in the plan. */
const suggestedBooks = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.books ?? []).filter((work) => !named.has(work.title.trim().toLowerCase()))
})
const suggestedArticles = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.articles ?? []).filter((work) => !named.has(work.title.trim().toLowerCase()))
})


const graphConcepts = computed(() => {
  const related = new Set<string>()
  for (const relation of props.relations ?? []) {
    related.add(relation.from)
    related.add(relation.to)
  }
  return ideas.value.filter((concept) => concept.id !== undefined && related.has(concept.id))
})
const relations = computed(() => props.relations ?? [])
const subQuestions = computed(() => props.subQuestions ?? [])

const summaryPointsList = computed(() => summaryPoints(props.focusSuggestions?.summary))

type ResearchWork = { title: string; author?: string; year?: number; kind?: string; url?: string }

function toResearchWork(work: {
  title: string
  author?: string
  year?: number
  kind?: string
  url?: string
}): ResearchWork {
  return { title: work.title, author: work.author, year: work.year, kind: work.kind, url: work.url }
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
const suggestionSearchHits = computed<ResearchWork[]>(() =>
  expectedWorks.value.map((work) => ({ ...toResearchWork(work), kind: work.kind ?? 'book' })),
)
const suggestionWorks = computed<ResearchWork[]>(() =>
  dedupeWorks([...suggestionDefaults.value, ...suggestionSearchHits.value]),
)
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

const hasSuggestionsSection = computed(
  () =>
    suggestionWorks.value.length > 0 ||
    Boolean(props.focusSuggestions?.loading) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    Boolean(props.focusSuggestions?.summary),
)
const hasSourcesSection = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0 ||
    hasSuggestionsSection.value,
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

const revealBlocks = computed(() => {
  const keys: ('questions' | 'ideas' | 'relations' | 'sources')[] = ['questions']
  if (ideas.value.length > 0) keys.push('ideas')
  if (graphConcepts.value.length > 0 || relations.value.length > 0) keys.push('relations')
  if (hasSourcesSection.value) keys.push('sources')
  return keys
})

const revealEnabled = toRef(() => props.reveal === true)
const sectionCount = computed(() => revealBlocks.value.length)
const sequential = useSequentialReveal(revealEnabled, sectionCount)

const questionsUnveiled = ref(false)
const graphUnveiled = ref(false)

function blockIndex(key: (typeof revealBlocks.value)[number]): number {
  return revealBlocks.value.indexOf(key)
}

function blockVisible(key: (typeof revealBlocks.value)[number]): boolean {
  const index = blockIndex(key)
  return index === -1 || sequential.visible(index)
}

function blockActive(key: (typeof revealBlocks.value)[number]): boolean {
  const index = blockIndex(key)
  return index !== -1 && sequential.sectionActive(index)
}

function finishBlock(key: (typeof revealBlocks.value)[number]) {
  const index = blockIndex(key)
  if (index === -1) return
  sequential.completeSection(index)
  emit('reveal-tick')
}

function onIntroTyped() {
  questionsUnveiled.value = true
  void nextTick(() => finishBlock('questions'))
}

watch(
  () => props.reveal,
  (on) => {
    if (!on) {
      questionsUnveiled.value = true
      graphUnveiled.value = true
    }
  },
  { immediate: true },
)

watch(
  () => sequential.step.value,
  (step) => {
    if (!revealEnabled.value) return
    const key = revealBlocks.value[step]
    if (key === 'relations') {
      graphUnveiled.value = false
      window.setTimeout(() => {
        graphUnveiled.value = true
      }, 400)
      window.setTimeout(() => finishBlock('relations'), 1200)
      return
    }
    if (key === 'ideas' || key === 'sources') {
      window.setTimeout(() => finishBlock(key), 600)
    }
  },
  { immediate: true },
)

watch(
  () => sequential.done.value,
  (complete) => {
    if (complete && props.reveal) emit('reveal-done')
  },
)
</script>

<template>
  <section
    class="border-border rounded-lg border p-4"
    data-testid="research-plan"
    :inert="lock ? true : undefined"
    :data-locked="lock ? 'true' : undefined"
  >
    <div>
      <h2 class="font-display text-sm tracking-[0.18em] uppercase">Research Plan</h2>
      <p class="text-muted-foreground mt-1 text-xs italic">
        <TypewriterText
          v-if="reveal"
          :text="PLAN_INTRO"
          :active="blockActive('questions')"
          data-testid="research-plan-intro-typewriter"
          @done="onIntroTyped"
        />
        <template v-else>{{ PLAN_INTRO }}</template>
      </p>
    </div>

    <div v-if="blockVisible('questions')" class="plan-reveal-block mt-4">
      <SectionHeading title="What I will investigate" />
      <ol
        v-if="!reveal || questionsUnveiled"
        class="plan-reveal-block mt-2 flex list-decimal flex-col gap-3 pl-5 text-sm"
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

    <div v-if="ideas.length > 0 && blockVisible('ideas')" class="plan-reveal-block mt-6">
      <SectionHeading title="The ideas in play" note="Each term is what the plan means by it here." />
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

    <div v-if="(graphConcepts.length > 0 || relations.length > 0) && blockVisible('relations')" class="plan-reveal-block mt-6">
      <SectionHeading
        title="How the ideas connect"
        note="The diagram is the shape of the argument; the list below says what each arrow claims."
      />
      <ResearchPlanGraph
        v-if="graphConcepts.length > 0"
        :concepts="graphConcepts"
        :relations="relations"
        class="mt-3 transition-opacity duration-700 motion-reduce:transition-none"
        :class="reveal && !graphUnveiled ? 'opacity-0' : 'opacity-100'"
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
      v-if="hasSourcesSection && blockVisible('sources')"
      class="plan-reveal-block mt-6"
    >
      <div data-testid="research-plan-focus-combined">
        <div
          class="border-border bg-card flex flex-col rounded-lg border"
          :class="stickyFocus ? 'max-h-[70vh]' : ''"
          data-testid="research-plan-suggestions"
        >
          <div
            class="border-border bg-card flex shrink-0 flex-col gap-3 rounded-t-lg p-3"
            :class="stickyFocus ? 'sticky top-0 z-20' : ''"
            data-testid="research-plan-focus-header"
          >
            <div class="flex flex-col gap-0.5">
              <h3 class="font-display text-xs tracking-[0.14em] uppercase">Focus Works</h3>
              <p class="text-muted-foreground text-xs italic">Works selected for this plan, and suggestions from the library.</p>
            </div>

            <div
              v-if="heldWorks.length + addedWorks.length > 0 && !spent && !failed"
              class="flex flex-col gap-1 rounded-md border border-emerald-300/70 bg-emerald-50/50 px-2 py-1.5 text-emerald-950 dark:border-emerald-700/60 dark:bg-emerald-950/30 dark:text-emerald-100"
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
                    ? 'Searches these works and nothing else. Every claim cites one of them, so a question they do not answer goes unanswered.'
                    : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.'
                }}
              </p>
            </div>

            <div
              v-if="heldWorks.length + addedWorks.length + removedWorks.length > 0"
              class="flex flex-col gap-1.5 rounded-md border border-emerald-300/70 bg-emerald-50/50 p-2 text-emerald-950 dark:border-emerald-700/60 dark:bg-emerald-950/30 dark:text-emerald-100"
              data-testid="research-plan-focus-works-section"
            >
              <span class="text-[0.62rem] font-medium tracking-[0.1em] uppercase">Focus</span>
            <ul class="flex flex-col gap-1.5 text-sm" data-testid="research-plan-works">
              <li v-for="work in removedWorks" :key="'rm-' + work.title" class="flex items-center justify-between gap-2">
                <span class="min-w-0">
                  <span class="font-medium italic line-through opacity-50">{{ work.title }}</span>
                  <span class="text-muted-foreground/70 ml-1 text-xs italic">will be removed</span>
                </span>
              </li>
              <li v-for="work in heldWorks" :key="work.title" class="flex items-center justify-between gap-2">
                <span class="min-w-0">
                  <span class="font-medium italic">{{ work.title }}</span>
                  <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                  <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                </span>
                <button
                  v-if="!spent && !failed"
                  type="button"
                  class="text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400"
                  :disabled="lock"
                  :aria-label="`Remove ${work.title}`"
                  data-testid="research-plan-card-remove-work"
                  @click="askRemove(work.title)"
                >
                  <Trash2Icon aria-hidden="true" class="size-3.5" />
                </button>
              </li>
              <li v-for="title in addedWorks" :key="'add-' + title" class="flex items-center justify-between gap-2">
                <span class="min-w-0">
                  <span class="font-medium italic">{{ title }}</span>
                  <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
                </span>
                <button
                  v-if="!spent && !failed"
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
                    v-if="!spent && !failed"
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
            class="border-border flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto overscroll-contain border-t px-3 pt-3 pb-3 [scrollbar-color:var(--muted-foreground)_transparent] [scrollbar-width:thin]"
            data-testid="research-plan-suggestions-scroll"
          >
            <div class="flex flex-col gap-2" data-testid="research-plan-suggestions-header">
              <div class="flex items-start justify-between gap-2">
                <div class="flex flex-col gap-0.5">
                  <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase" data-testid="research-plan-suggestions-heading">Suggestions</span>
                  <p class="text-muted-foreground text-xs" data-testid="research-plan-suggestions-subtitle">To search the entire corpus for focus works</p>
                </div>
                <Button
                  v-if="!spent && !failed"
                  type="button"
                  variant="outline"
                  size="sm"
                  class="h-6 shrink-0 px-2 text-xs"
                  :disabled="lock"
                  data-testid="research-plan-card-browse-works"
                  @click="onBrowseWorks"
                >+ Add works</Button>
              </div>

              <Collapsible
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
                        is strictly left out: it is not searched, read, or cited in the research.
                      </span>
                    </div>
                  </div>
                </CollapsibleContent>
              </Collapsible>

              <div
                v-if="summaryPointsList.length > 0"
                class="border-border bg-muted/30 rounded-md border p-2.5 text-xs"
                data-testid="research-plan-focus-card-summary"
              >
                <ul class="text-muted-foreground flex list-disc flex-col gap-1 pl-4">
                  <li v-for="(point, index) in summaryPointsList" :key="index">{{ point }}</li>
                </ul>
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
                  :disabled="lock"
                  @add="onAddWork"
                  @exclude="toggleExclude"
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
                  :disabled="lock"
                  @add="onAddWork"
                  @exclude="toggleExclude"
                />
              </ul>
            </div>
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
                  :disabled="lock"
                  @add="onAddWork"
                  @exclude="toggleExclude"
                />
              </ul>
            </div>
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
  </section>
</template>
