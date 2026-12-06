<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleHelpIcon, PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import type { SourceOption } from '@/lib/research'
import { METHOD_EXPLAINER, METHOD_HINT, methodLabel } from '@/lib/method-label'
import { relationWords } from '@/lib/plan-graph'

/**
 * A research plan, rendered as something a person reads rather than a database
 * form.
 *
 * The plan above the Modify section is read-only: it is what will be researched.
 * Everything a reader can change lives in the Modify plan section at the bottom,
 * which stages its edits and applies them only on a button. That split exists
 * because the checkpoint's job is to be judged, and a page of live inputs makes
 * it impossible to tell what is proposed from what is stored.
 *
 * The question is not repeated. The plan arrives directly under the reader's own
 * message, so restating it made the card look like a new question rather than an
 * answer to the one on screen.
 *
 * The search queries are not on the page. They are instructions to the
 * retrieval layer, and showing them made the checkpoint look like a technical
 * dump. Each sub-question carries a rationale instead, which is the part a
 * person can actually judge.
 */
type PlanSubQuestion = { id: string; text: string; rationale?: string }
// The kind is still part of the payload, because the server uses it to decide
// whether a concept is a named work worth scoping to. The card uses it to keep
// works and authors out of the ideas list: an author is not an idea to
// investigate, it is the source the ideas are read in.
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
type PlanMethod = { name: string; description?: string; when_to_use?: string }

/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = defineProps<{
  method: string
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
  /** Whether the job still waits for approval. */
  editable: boolean
  /** True once the plan has been approved and the buttons no longer act. */
  spent?: boolean
  busy?: boolean
  /** The methods the server will accept, for the picker. */
  methods?: PlanMethod[]
  /** Results of a source search, supplied by the parent. */
  sourceResults?: SourceOption[]
  /** True while a source search is in flight. */
  sourceSearching?: boolean
  /** Why a source search or a plan write failed. */
  sourceError?: string
}>()

const emit = defineEmits<{
  start: []
  /**
   * The staged plan, ready to write. The card owns what the reader changed; the
   * parent owns the request, because the parent is what knows the job id and
   * the revision.
   */
  modify: [change: PlanModification]
  /** A source search, as the reader types. */
  searchSources: [query: string]
}>()

/**
 * PlanModification is what the card hands the parent when the reader applies.
 *
 * It is a diff, not a whole plan: the card never holds the stored plan (the turn
 * payload omits the queries, so a plan rebuilt from it would fail validation).
 * The parent applies the diff to the stored plan it fetched.
 */
type PlanModification = {
  /** A different method, or the empty string when unchanged. */
  method: string
  /** Works the reader added, as titles. */
  addedSources: string[]
  /** Works the reader removed, as titles. */
  removedSources: string[]
  /** An instruction for the model, when the reader typed one. */
  instruction: string
  /**
   * Set when the reader pressed Start with changes staged: write them, then
   * approve. A flag rather than a second event so the two exits cannot diverge.
   */
  thenApprove?: boolean
}

const concepts = computed(() => props.concepts ?? [])
/** ideas are what the research is about; sources are what it reads. */
const ideas = computed(() => concepts.value.filter((concept) => !isSource(concept)))
const works = computed(() => props.works ?? [])
/**
 * Two lists, because they are two different promises. A work the corpus holds
 * will be read; a work it does not hold is named because the question turns on
 * it, and saying so plainly is the only honest way to list it. The old
 * "(not in the corpus)" read as a broken source.
 */
const heldWorks = computed(() => works.value.filter((work) => work.in_corpus))
const backgroundWorks = computed(() => works.value.filter((work) => !work.in_corpus))

/**
 * graphConcepts is what the diagram draws: the ideas a relation touches.
 *
 * A work, an author, and a concept the plan named but never used are not part of
 * the argument the diagram exists to show. They have their own sections, and
 * drawing them as dashed orphans made the picture mostly empty space with two
 * boxes cut off at the bottom.
 */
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
const methodChoices = computed(() => props.methods ?? [])

/**
 * terms resolves a relation's concept ids to the words the reader saw.
 *
 * A relation arrives as `{from: "c3", to: "c5"}`. Showing either id would be the
 * old failure — `c_two_mechanisms` on the page — so the sentence is built from
 * the concepts, and a relation whose endpoints are missing falls back to the
 * server's own sentence rather than printing an id.
 */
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
    // A relation whose ends did not resolve keeps the server's sentence, which
    // was written from the stored plan and therefore has the words.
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

/**
 * methodDescriptionOf is what a method does, for the tooltip's list.
 *
 * It reads `description`, not `when_to_use`: the tooltip's job is to say what
 * each method *is*, while "when to use it" is a judgement the reader is making
 * for themselves. Falling back to `when_to_use` keeps an operator's file useful
 * when it supplies only one of the two.
 */
function methodDescriptionOf(choice: PlanMethod): string {
  const description = (choice.description ?? '').trim()
  return description !== '' ? description : (choice.when_to_use ?? '').trim()
}

/**
 * Staged changes live here until the reader presses a button.
 *
 * `stagedMethod` starts at the plan's own method, so the select shows the truth
 * and "changed" is a comparison rather than a sentinel empty string. The other
 * two are diffs against the plan as stored, which is why they are title lists
 * rather than a whole plan: the turn payload omits `queries`, and a plan rebuilt
 * from it fails the server's validator.
 */
const stagedMethod = ref(props.method)
const addedSources = ref<string[]>([])
const removedSources = ref<string[]>([])
const instruction = ref('')
const sourceQuery = ref('')

/**
 * Reset the staged state when the plan itself changes, so a refresh after
 * applying does not leave a phantom diff on screen.
 *
 * It watches a serialised snapshot rather than the props directly: `works` and
 * `subQuestions` are fresh arrays on every render, so watching them by reference
 * fired on mount and would have cleared a staged change the moment anything
 * re-rendered.
 */
const planFingerprint = computed(() =>
  JSON.stringify([props.method, props.works ?? [], props.subQuestions ?? []]),
)

watch(planFingerprint, () => {
  stagedMethod.value = props.method
  addedSources.value = []
  removedSources.value = []
  instruction.value = ''
})

/** dirty is whether anything is staged, so the buttons can say so. */
const dirty = computed(
  () =>
    stagedMethod.value !== props.method ||
    addedSources.value.length > 0 ||
    removedSources.value.length > 0 ||
    instruction.value.trim() !== '',
)

/** stagedMethodChange is the method to send, empty when it did not change. */
const stagedMethodChange = computed(() =>
  stagedMethod.value !== props.method ? stagedMethod.value : '',
)

/** currentSources is the works the plan reads, as the reader sees them. */
const currentSources = computed(() => heldWorks.value.map((work) => work.title))

/**
 * remainingSources is how many works the plan would read if the staged changes
 * were applied.
 *
 * The remove affordance keys on this rather than on the current count: removing
 * the second-to-last work leaves one, and that one must become non-removable in
 * the same click that removed its neighbour. Using the current list would leave
 * "remove" showing on the final source until the write came back.
 */
const remainingSources = computed(
  () => Math.max(0, heldWorks.value.length - removedSources.value.length + addedSources.value.length),
)

/**
 * canRemoveSources is whether a further removal is allowed.
 *
 * The last source is not removable. For a question about one book that book *is*
 * the research, and a plan that reads nothing can only fail: the harvest finds no
 * evidence and the job dies where the reader could have been told to add
 * something instead.
 *
 * It counts what the plan would read after the staged changes, not what it reads
 * now, so removing the second-to-last work makes the final one non-removable in
 * the same click rather than after a reload. A plan that legitimately names no
 * work — an open question searches the whole corpus — has no remove controls to
 * disable, so this rule does not apply to it.
 */
const canRemoveSources = computed(() => remainingSources.value > 1)

/** LAST_SOURCE_HINT says why a work is not removable. */
const LAST_SOURCE_HINT = 'The research needs at least one work to read.'

/** selectableResults are search hits the plan does not already read. */
const selectableResults = computed(() => {
  const already = new Set([...currentSources.value, ...addedSources.value].map((t) => t.toLowerCase()))
  return (props.sourceResults ?? []).filter((item) => !already.has(item.title.trim().toLowerCase()))
})

/** searchSources asks the parent for matches, when the reader asks for them. */
const pickerOpen = ref(false)
const pickerQuery = ref('')

/**
 * openSourcePicker runs the search and opens the results dialog.
 *
 * Not on input: a request per keystroke both moved the page under the reader and
 * asked the server a question nobody had finished asking.
 */
function openSourcePicker() {
  const query = sourceQuery.value.trim()
  if (query === '') return
  pickerQuery.value = query
  pickerOpen.value = true
  emit('searchSources', query)
}

function addSource(option: SourceOption) {
  const title = option.title.trim()
  if (title === '') return
  // Re-adding a work the reader just removed is an undo, not an addition.
  const at = removedSources.value.findIndex((t) => t.toLowerCase() === title.toLowerCase())
  if (at >= 0) {
    removedSources.value.splice(at, 1)
  } else if (!addedSources.value.some((t) => t.toLowerCase() === title.toLowerCase())) {
    addedSources.value.push(title)
  }
  // The dialog stays open so a reader can add several works in one search; the
  // added one disappears from the list because selectableResults filters it out.
}

function removeSource(title: string) {
  const at = addedSources.value.findIndex((t) => t.toLowerCase() === title.toLowerCase())
  if (at >= 0) {
    // Undoing an addition is not a removal of a source the plan started with, so
    // it is always allowed: the plan already reads the rest.
    addedSources.value.splice(at, 1)
    return
  }
  // Refused rather than merely hidden. A plan with no sources cannot harvest
  // anything, and a UI that offers the action is a UI that promises a broken job.
  if (!canRemoveSources.value) return
  if (!removedSources.value.some((t) => t.toLowerCase() === title.toLowerCase())) {
    removedSources.value.push(title)
  }
}

function undoRemove(title: string) {
  removedSources.value = removedSources.value.filter((t) => t !== title)
}

/** apply hands the parent the diff, which writes it and re-reads the turn. */
function apply() {
  if (!dirty.value) return
  emit('modify', {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedSources.value],
    instruction: instruction.value.trim(),
  })
  // The parent clears these through the watch once the plan comes back; clearing
  // here too would blank the fields before the request even reached the server
  // if it failed.
}

/**
 * startWithChanges is Start research when something is staged.
 *
 * The dialog is not decoration: "Start research" normally means "go", and a
 * reader who staged a source needs to know it is about to be written before the
 * job runs, not after.
 */
const confirmStart = ref(false)

/** onStartClick opens the confirmation only when there is something to apply. */
function onStartClick() {
  if (!dirty.value) {
    // Nothing staged, so there is nothing to confirm and nothing to write.
    confirmStart.value = false
    emit('start')
    return
  }
  confirmStart.value = true
}

function confirmStartAndStart() {
  confirmStart.value = false
  emit('modify', {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedSources.value],
    instruction: instruction.value.trim(),
    thenApprove: true,
  })
}

/**
 * confirmStartDiscarding starts the job as the plan already stands.
 *
 * The staged change is dropped rather than written, which is what the button
 * says. It needs its own exit: the alternative was cancel, watch the staged state
 * clear, then press Start — three actions for one decision.
 */
function confirmStartDiscarding() {
  confirmStart.value = false
  // Clear the staged state so the card does not keep showing a change that was
  // deliberately not applied.
  stagedMethod.value = props.method
  addedSources.value = []
  removedSources.value = []
  instruction.value = ''
  emit('start')
}
</script>

<template>
  <section class="border-border rounded-lg border p-4" data-testid="research-plan">
    <div>
      <h2 class="font-display text-sm tracking-[0.18em] uppercase">Research Plan</h2>
      <p class="text-muted-foreground mt-1 text-xs italic">
        Read the plan below before anything is retrieved, and tell me if it points the wrong way.
      </p>
    </div>

    <div class="mt-4">
      <SectionHeading title="What I will investigate" />
      <ol class="mt-2 flex list-decimal flex-col gap-3 pl-5 text-sm" data-testid="research-plan-questions">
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

    <div v-if="graphConcepts.length > 0 || relations.length > 0" class="mt-6">
      <SectionHeading
        title="How the ideas connect"
        note="The diagram is the shape of the argument; the list below says what each arrow claims."
      />
      <ResearchPlanGraph
        v-if="graphConcepts.length > 0"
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

    <div v-if="heldWorks.length > 0 || addedSources.length > 0 || removedSources.length > 0" class="mt-6">
      <SectionHeading title="Sources it will read" note="Works in this library. Each claim in the report cites one." />
      <!-- Read-only, like every other section above the Modify plan panel. Every
           control lives in that panel, so "what the plan says" and "what I can
           change" are never mixed on the page. -->
      <ul class="mt-2 flex flex-col gap-1.5 text-sm" data-testid="research-plan-works">
        <!-- Removed-but-not-yet-applied works stay visible, struck through: hiding
             them immediately would make the pending change invisible and make the
             section disagree with the panel that staged it. -->
        <li v-for="title in removedSources" :key="'rm-' + title" class="flex items-baseline gap-2">
          <span class="font-medium italic line-through opacity-50">{{ title }}</span>
          <span class="text-muted-foreground/70 text-xs italic">will be removed</span>
        </li>
        <li v-for="work in heldWorks.filter((w) => !removedSources.includes(w.title))" :key="work.title">
          <span class="font-medium italic">{{ work.title }}</span>
          <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
          <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
        </li>
        <li v-for="title in addedSources" :key="'add-' + title">
          <span class="font-medium italic">{{ title }}</span>
          <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
        </li>
      </ul>
    </div>

    <div v-if="backgroundWorks.length > 0" class="mt-6">
      <SectionHeading
        title="Background"
        note="Named because the question turns on it, but not in this library — it will not be searched."
      />
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-background">
        <li v-for="work in backgroundWorks" :key="work.title">
          <span class="font-medium italic">{{ work.title }}</span>
          <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
        </li>
      </ul>
    </div>

    <!-- Modify plan. Always open, because the checkpoint exists to be changed and
         a collapsed editor is a screen that looks finished when it is not.

         Tinted and bordered on purpose: everything above it is the plan as it
         stands, and this is the one area that accepts input. Without the tint the
         boundary between "read this" and "change this" was invisible. -->
    <div
      v-if="editable"
      class="bg-muted/40 border-border mt-6 flex flex-col gap-4 rounded-lg border p-4"
      data-testid="research-plan-modify"
    >
      <div>
        <span class="font-display text-xs tracking-[0.14em] uppercase">Modify plan</span>
        <p class="text-muted-foreground mt-1 text-xs italic">
          Nothing changes until you apply it. Edit any of the three, then press Modify plan.
        </p>
      </div>

      <!-- Method -->
      <div class="flex w-full flex-col gap-1.5" data-testid="research-plan-method">
        <span class="text-xs font-medium">Method</span>
        <p class="text-muted-foreground text-xs" data-testid="research-plan-method-explainer">
          {{ METHOD_EXPLAINER }}
        </p>
        <!-- Full width, and each option carries its own description, so the
             choice explains itself without a second line of text beneath. The
             list comes from the server's own method list, so there is no
             separate "(current)" entry to collide with the real one. -->
        <select
          id="research-method"
          v-model="stagedMethod"
          class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-2 py-1.5 text-sm"
          :disabled="busy"
        >
          <option v-for="choice in methodChoices" :key="choice.name" :value="choice.name">
            {{ methodLabel(choice.name) }} — {{ methodDescriptionOf(choice) }}
          </option>
        </select>
        <TooltipProvider :ignore-non-keyboard-focus="true">
          <Tooltip>
            <TooltipTrigger as-child>
              <button
                type="button"
                class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 flex w-full items-center gap-1 text-left text-xs underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:outline-none"
                aria-label="What each method does"
                data-testid="research-plan-method-hint"
              >
                <CircleHelpIcon class="size-3.5 shrink-0" aria-hidden="true" />
                <span>{{ METHOD_HINT }}</span>
              </button>
            </TooltipTrigger>
            <TooltipContent class="max-w-80" data-testid="research-plan-method-tooltip">
              <ul class="flex flex-col gap-1.5">
                <li v-for="choice in methodChoices" :key="choice.name" class="text-xs leading-snug">
                  <span class="font-medium">{{ methodLabel(choice.name) }}</span>
                  <span class="text-background/70"> — {{ methodDescriptionOf(choice) }}</span>
                </li>
              </ul>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      <!-- Sources -->
      <div class="flex w-full flex-col gap-1.5" data-testid="research-plan-sources">
        <span class="text-xs font-medium">Sources</span>
        <p class="text-muted-foreground text-xs">
          Add a work from this library, or remove one the plan reads. The last source cannot be
          removed: the research needs something to read.
        </p>

        <!-- The works the plan reads, each with its own control. This is the only
             place a source is removed, so the plan above stays a description and
             this stays the one place that changes it. -->
        <ul v-if="heldWorks.length > 0" class="flex flex-col gap-0.5" data-testid="research-plan-source-list">
          <li
            v-for="work in heldWorks"
            :key="'src-' + work.title"
            class="flex items-baseline justify-between gap-2 text-sm"
          >
            <span class="text-muted-foreground">
              <span class="italic">{{ work.title }}</span>
              <span v-if="work.year" class="text-xs">, {{ work.year }}</span>
            </span>
            <button
              v-if="removedSources.includes(work.title)"
              type="button"
              class="text-muted-foreground hover:text-foreground shrink-0 text-xs underline-offset-2 hover:underline"
              data-testid="research-plan-undo-remove"
              @click="undoRemove(work.title)"
            >
              undo
            </button>
            <span
              v-else-if="!canRemoveSources"
              class="text-muted-foreground/60 shrink-0 text-xs italic"
              data-testid="research-plan-last-source"
              :title="LAST_SOURCE_HINT"
            >
              required
            </span>
            <button
              v-else
              type="button"
              class="text-muted-foreground hover:text-destructive shrink-0 text-xs underline-offset-2 hover:underline"
              :aria-label="`Remove ${work.title}`"
              data-testid="research-plan-remove-source"
              @click="removeSource(work.title)"
            >
              remove
            </button>
          </li>
        </ul>

        <!-- A search button rather than search-as-you-type. Typing into a live
             search made the results list grow and shrink under the cursor on
             every keystroke, which moved the page while the reader was still
             typing; and it issued a request per character to answer a question
             nobody had finished asking. -->
        <div class="flex items-center gap-1.5">
          <input
            v-model="sourceQuery"
            type="search"
            class="border-input focus-visible:border-ring w-full max-w-xs rounded-md border bg-transparent px-2 py-1.5 text-sm"
            placeholder="Search works by title…"
            :disabled="busy"
            aria-label="Search works by title"
            data-testid="research-plan-source-search"
            @keydown.enter.prevent="openSourcePicker"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            :disabled="busy || sourceQuery.trim() === ''"
            data-testid="research-plan-source-search-button"
            @click="openSourcePicker"
          >
            Search
          </Button>
        </div>

        <p v-if="sourceError" class="text-destructive text-xs" role="alert" data-testid="research-plan-source-error">
          {{ sourceError }}
        </p>

        <!-- The results live in a dialog, so the list has a stable home and the
             card below it never reflows while the reader is choosing. -->
        <Dialog v-model:open="pickerOpen">
          <DialogContent class="sm:max-w-lg">
            <DialogHeader>
              <DialogTitle>Add a work</DialogTitle>
              <DialogDescription>
                Works in this library whose title matches “{{ pickerQuery }}”. The plan reads only what
                you add here, so nothing outside the corpus can be selected.
              </DialogDescription>
            </DialogHeader>
            <div class="max-h-80 overflow-y-auto">
              <p v-if="sourceSearching" class="text-muted-foreground py-2 text-sm">Searching…</p>
              <ul v-else-if="selectableResults.length > 0" class="flex flex-col gap-0.5" data-testid="research-plan-source-results">
                <li v-for="option in selectableResults" :key="option.id">
                  <button
                    type="button"
                    class="hover:bg-muted flex w-full items-baseline gap-1.5 rounded px-2 py-1.5 text-left text-sm"
                    :disabled="busy"
                    data-testid="research-plan-source-result"
                    @click="addSource(option)"
                  >
                    <PlusIcon class="size-3.5 shrink-0" aria-hidden="true" />
                    <span class="font-medium italic">{{ option.title }}</span>
                    <span v-if="option.authors?.length" class="text-muted-foreground text-xs">
                      — {{ option.authors.join(', ') }}
                    </span>
                    <span v-if="option.year" class="text-muted-foreground text-xs">, {{ option.year }}</span>
                  </button>
                </li>
              </ul>
              <p v-else class="text-muted-foreground py-2 text-sm" data-testid="research-plan-source-empty">
                No work in this library matches that.
              </p>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" @click="pickerOpen = false">Done</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      <!-- Instruction -->
      <div class="flex w-full flex-col gap-1.5">
        <label class="text-xs font-medium" for="research-change">
          What should change? <span class="text-muted-foreground/80 font-normal italic">(optional)</span>
        </label>
        <p class="text-muted-foreground text-xs">
          Use this to change the questions themselves — drop one, add one, or ask about a different
          angle. It is sent to the model, which rewrites the sub-questions above; the method and
          sources you picked are kept. Without it, only the method and sources change.
        </p>
        <textarea
          id="research-change"
          v-model="instruction"
          data-testid="research-plan-instruction"
          rows="2"
          class="border-input focus-visible:border-ring w-full resize-y rounded-md border bg-transparent px-3 py-2 text-sm"
          placeholder="Drop the third question and ask about the chapter instead."
        />
      </div>

      <!-- The two exits. Start research applies the diff first, so a reader who
           staged a source and then pressed Start is not refused and does not lose
           the change. A dialog says so before anything is written, because
           "Start" normally means "go", not "save and go". -->
      <div class="flex flex-wrap items-center justify-end gap-2">
        <span v-if="dirty" class="text-muted-foreground mr-auto text-xs italic" data-testid="research-plan-dirty">
          Unsaved changes
        </span>
        <Button
          type="button"
          variant="outline"
          :disabled="busy || !dirty"
          data-testid="research-plan-modify-apply"
          @click="apply"
        >
          Modify plan
        </Button>
        <Dialog v-model:open="confirmStart">
          <DialogTrigger as-child>
            <Button type="button" :disabled="busy" data-testid="research-plan-start" @click="onStartClick">
              Start research
            </Button>
          </DialogTrigger>
          <DialogContent class="sm:max-w-md">
            <DialogHeader>
              <DialogTitle>Apply your changes and start?</DialogTitle>
              <DialogDescription>
                Your changes to the plan will be applied, and then the research will start reading the
                corpus. Nothing has been written yet.
              </DialogDescription>
            </DialogHeader>
            <DialogFooter class="flex-wrap sm:justify-between">
              <Button type="button" variant="ghost" @click="confirmStart = false">Cancel</Button>
              <div class="flex flex-wrap justify-end gap-2">
                <!-- A reader who staged something and then decided it should not
                     block the run needs a way through. Making them cancel,
                     discard the change and press Start again is two decisions
                     dressed as one. -->
                <Button
                  type="button"
                  variant="outline"
                  data-testid="research-plan-start-discard"
                  @click="confirmStartDiscarding"
                >
                  Start without applying
                </Button>
                <Button type="button" data-testid="research-plan-start-confirm" @click="confirmStartAndStart">
                  Apply and start
                </Button>
              </div>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>
    </div>

    <p
      v-else-if="spent"
      class="text-muted-foreground mt-6 border-t pt-4 text-xs italic"
      data-testid="research-plan-spent"
    >
      This plan has been approved, so these controls no longer apply.
    </p>
  </section>
</template>
