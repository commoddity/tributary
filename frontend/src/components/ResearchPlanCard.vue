<script setup lang="ts">
import { computed, nextTick, ref, toRef, watch } from 'vue'

import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import TypewriterText from '@/components/TypewriterText.vue'
import { Button } from '@/components/ui/button'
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
type PlanWork = { title: string; author?: string; year?: number; in_corpus: boolean }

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
    books?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
    articles?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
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
}>()

const emit = defineEmits<{
  addWork: [title: string]
  removeWork: [title: string]
  excludeWork: [title: string]
  clearSuggestions: []
  browseWorks: []
  'reveal-tick': []
  'reveal-done': []
}>()

const PLAN_INTRO =
  'Read the plan below before anything is retrieved, and tell me if it points the wrong way.'

const pendingRemoval = ref('')
const rulesOpen = ref(true)

function askRemove(title: string) {
  if (props.spent || props.failed) return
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
  if (props.spent || props.failed) return
  emit('excludeWork', title)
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
const hasFocusSuggestions = computed(
  () =>
    suggestedBooks.value.length > 0 ||
    suggestedArticles.value.length > 0 ||
    Boolean(props.focusSuggestions?.summary) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    Boolean(props.focusSuggestions?.loading),
)

const hasNamedWorks = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0,
)

const hasSourcesSection = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0 ||
    // The preview alone is reason enough to show the section. A survey plan names
    // no works at all, so without this the card hid the only list that told the
    // reader what would be read.
    expectedWorks.value.length > 0,
)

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

const researchWorks = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return [
    ...suggestedBooks.value.map((work) => ({ title: work.title, author: work.author, year: work.year })),
    ...suggestedArticles.value.map((work) => ({ title: work.title, author: work.author, year: work.year })),
    ...expectedWorks.value.filter((work) => !named.has(work.title.trim().toLowerCase())).map((work) => ({
      title: work.title,
      author: work.author,
      year: work.year,
    })),
  ]
})

const hasResearchWorks = computed(
  () =>
    researchWorks.value.length > 0 ||
    Boolean(props.focusSuggestions?.loading) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    Boolean(props.focusSuggestions?.summary),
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
  if (hasSourcesSection.value || hasFocusSuggestions.value) keys.push('sources')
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
  <section class="border-border rounded-lg border p-4" data-testid="research-plan">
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

    <div v-show="blockVisible('questions')" class="mt-4">
      <SectionHeading title="What I will investigate" />
      <ol
        v-show="!reveal || questionsUnveiled"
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

    <div v-if="ideas.length > 0" v-show="blockVisible('ideas')" class="mt-6">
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

    <div v-if="graphConcepts.length > 0 || relations.length > 0" v-show="blockVisible('relations')" class="mt-6">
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
      v-if="hasNamedWorks || hasResearchWorks"
      v-show="blockVisible('sources')"
      class="mt-6"
    >
      <SectionHeading
        title="Focus works and search results"
        note="Works already in this plan, suggestions from the library, and what the corpus search would offer right now."
      />
      <div class="border-border mt-2 flex flex-col gap-3 rounded-lg border p-3" data-testid="research-plan-focus-combined">
        <div class="flex items-start justify-between gap-2">
          <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">Active focus works</span>
          <Button
            v-if="!spent && !failed"
            type="button"
            variant="outline"
            size="sm"
            class="h-6 shrink-0 px-2 text-xs"
            data-testid="research-plan-card-browse-works"
            @click="emit('browseWorks')"
          >
            + Add works
          </Button>
        </div>
        <ul v-if="hasNamedWorks" class="flex flex-col gap-1.5 text-sm" data-testid="research-plan-works">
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
              class="text-muted-foreground hover:text-destructive shrink-0"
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
              class="text-muted-foreground hover:text-destructive shrink-0"
              :aria-label="`Remove ${title}`"
              data-testid="research-plan-card-remove-added"
              @click="askRemove(title)"
            >
              <Trash2Icon aria-hidden="true" class="size-3.5" />
            </button>
          </li>
        </ul>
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

        <div v-if="hasResearchWorks" class="border-border border-t pt-3" data-testid="research-plan-research-block">
          <div class="flex items-center justify-between gap-2">
            <span v-if="!spent && !failed" class="flex shrink-0 items-center gap-1">
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="h-6 shrink-0 px-2 text-xs"
                data-testid="research-plan-clear-suggestions"
                @click="emit('clearSuggestions')"
              >
                Clear
              </Button>
            </span>
            <Collapsible v-model:open="rulesOpen" class="min-w-0 flex-1">
              <CollapsibleTrigger
                class="group flex w-full items-center gap-2 text-left"
                data-testid="research-plan-rules-trigger"
              >
                <div
                  class="min-w-0 flex-1 rounded-md border border-blue-300/70 bg-blue-50/70 px-3 py-2.5 text-[0.75rem] leading-relaxed text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100"
                  data-testid="research-plan-rules-callout"
                >
                  <span class="flex items-center justify-between gap-2 font-semibold">
                    How focus works, search results and exclusions work:
                    <ChevronDownIcon
                      aria-hidden="true"
                      class="size-3.5 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
                    />
                  </span>
                </div>
              </CollapsibleTrigger>
              <CollapsibleContent class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none">
                <div
                  class="mt-2 rounded-md border border-blue-300/70 bg-blue-50/70 px-3 py-2.5 text-[0.75rem] leading-relaxed text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100"
                  data-testid="research-plan-rules-body"
                >
                  <div class="flex flex-col gap-0.5">
                    <span>
                      • <span class="font-medium">Adding a focus work or search result</span> forces it to be
                      included in the research.
                    </span>
                    <span>
                      • <span class="font-medium">Leaving a search result unadded</span> means it may be
                      included by the wider corpus search, but that is not guaranteed.
                    </span>
                    <span>
                      • <span class="font-medium">Excluding a focus work or search result</span> guarantees it
                      is left out of the research.
                    </span>
                  </div>
                </div>
              </CollapsibleContent>
            </Collapsible>
          </div>
          <div
            v-if="summaryPointsList.length > 0"
            class="border-border bg-muted/30 mt-2 rounded-md border p-2.5 text-xs"
            data-testid="research-plan-focus-card-summary"
          >
            <ul class="text-muted-foreground flex list-disc flex-col gap-1 pl-4">
              <li v-for="(point, index) in summaryPointsList" :key="index">{{ point }}</li>
            </ul>
          </div>
          <p
            v-if="focusSuggestions?.loading"
            class="text-muted-foreground mt-2 text-xs"
            data-testid="research-plan-focus-card-loading"
          >
            Searching the library for relevant books and articles…
          </p>
          <p
            v-else-if="researchWorks.length === 0 && focusSuggestions?.none_reason"
            class="text-muted-foreground mt-2 text-xs italic"
            data-testid="research-plan-focus-card-none"
          >
            {{ focusSuggestions.none_reason }}
          </p>
          <ul
            v-if="researchWorks.length > 0"
            class="mt-2.5 flex flex-col gap-1.5 text-xs"
            data-testid="research-plan-expected-list"
          >
            <li
              v-for="work in researchWorks"
              :key="work.title"
              class="flex items-start justify-between gap-2 rounded-md border px-2 py-1.5 transition-colors"
              :class="
                isExcluded(work.title)
                  ? 'border-red-300 bg-red-50/80 text-red-950 dark:border-red-600/50 dark:bg-red-950/35 dark:text-red-100'
                  : 'border-border/60 bg-muted/20 text-muted-foreground'
              "
            >
              <span class="flex min-w-0 gap-1.5">
                <span aria-hidden="true" class="shrink-0">·</span>
                <span class="flex min-w-0 flex-col">
                  <span class="min-w-0">
                    <span class="italic" :class="isExcluded(work.title) ? 'line-through opacity-70' : ''">{{ work.title }}</span>
                    <span
                      v-if="isExcluded(work.title)"
                      class="ml-1 rounded bg-red-100 px-1 py-0.5 text-[0.65rem] font-medium text-red-900 dark:bg-red-900/60 dark:text-red-100"
                    >
                      Excluded
                    </span>
                  </span>
                  <span
                    v-if="work.author || work.year"
                    class="text-muted-foreground mt-0.5 text-[0.68rem]"
                    data-testid="research-plan-expected-meta"
                  >
                    <span v-if="work.author">{{ work.author }}</span>
                    <span v-if="work.author && work.year">, </span>
                    <span v-if="work.year">{{ work.year }}</span>
                  </span>
                </span>
              </span>
              <span class="flex shrink-0 items-center gap-1">
                <button
                  type="button"
                  class="inline-flex items-center gap-0.5 rounded border border-blue-300 bg-blue-50 px-1.5 py-0.5 text-[0.68rem] leading-none text-blue-800 transition-colors hover:bg-blue-100 disabled:cursor-default disabled:opacity-50 dark:border-blue-800/60 dark:bg-blue-950/40 dark:text-blue-200"
                  :disabled="spent || failed || pendingFocus(work.title)"
                  :aria-label="`Add ${work.title} as a focus work`"
                  data-testid="research-plan-expected-add"
                  @click="emit('addWork', work.title)"
                >
                  {{ pendingFocus(work.title) ? '✓ Focus' : '+ Focus' }}
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-0.5 rounded border px-1.5 py-0.5 text-[0.68rem] leading-none transition-colors disabled:cursor-default disabled:opacity-50"
                  :class="
                    isExcluded(work.title)
                      ? 'border-red-500 bg-red-100 font-medium text-red-900 dark:border-red-500/80 dark:bg-red-900/50 dark:text-red-100'
                      : 'border-red-300/70 bg-red-50/40 text-red-700 hover:bg-red-100/60 dark:border-red-700/50 dark:bg-red-950/20 dark:text-red-300'
                  "
                  :disabled="spent || failed"
                  :aria-label="isExcluded(work.title) ? `Unexclude ${work.title}` : `Exclude ${work.title} from the research`"
                  data-testid="research-plan-expected-exclude"
                  @click="toggleExclude(work.title)"
                >
                  {{ isExcluded(work.title) ? '✕ Excluded' : '− Exclude' }}
                </button>
              </span>
            </li>
          </ul>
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
