<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleHelpIcon, ChevronDownIcon, PlusIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import type { SourceOption } from '@/lib/research'
import { METHOD_EXPLAINER, METHOD_HINT, methodLabel } from '@/lib/method-label'

/**
 * The plan checkpoint's one editable surface, docked above the composer.
 *
 * It lives here rather than inside the plan card because the card scrolls away
 * with the transcript: a reader reviewing a long plan, or a long report above it,
 * loses the controls they need at exactly the moment they are deciding. Docked,
 * the next action is always on screen — collapsed to a chevron with a hint, or
 * open to edit.
 *
 * Start research is outside the collapsible content on purpose. It is the
 * decision the checkpoint exists for, so it is visible whether the panel is open
 * or closed, and it sits where the chat composer's submit button sits.
 */
type PlanSubQuestion = { id: string; text: string; rationale?: string }
type PlanConcept = { id?: string; term: string; kind?: string; period?: string; sense?: string; gloss?: string }
type PlanMethod = { name: string; description?: string; when_to_use?: string }
type PlanWork = {
  title: string
  author?: string
  year?: number
  in_corpus: boolean
  /**
   * True for a work the reader added. Only those can be taken back: the planner's
   * own choices are the plan's proposal about what to read.
   *
   * It comes from the plan rather than from this component's state, because a
   * reload clears local state and every work then looked planner-chosen.
   */
  added_by_reader?: boolean
}

const props = defineProps<{
  method: string
  methods?: PlanMethod[]
  concepts: PlanConcept[]
  subQuestions: PlanSubQuestion[]
  works?: PlanWork[]
  busy?: boolean
  /** Results of a source search, supplied by the parent. */
  sourceResults?: SourceOption[]
  /**
   * Works the corpus actually offers for this plan, from the same search the card
   * previews.
   *
   * The card shows these read-only, and the panel is the only place a source can be
   * added — so listing them here is what turns "here is what the corpus has" into
   * something the reader can act on. Without it the reader had to know a title and
   * type it into the search, while the app had already found the relevant works.
   */
  suggestions?: PlanWork[]
  sourceSearching?: boolean
}>()

const emit = defineEmits<{
  start: []
  /** The staged plan, ready to write. */
  modify: [change: PlanModification]
  /** A source search, when the reader asks for one. */
  searchSources: [query: string]
}>()

/**
 * PlanModification is what this panel hands the parent when the reader applies.
 *
 * A diff, not a whole plan: the turn payload omits the queries, so a plan rebuilt
 * from it fails the server's validator. The parent applies this to the stored
 * plan it fetched.
 */
type PlanModification = {
  method: string
  addedSources: string[]
  /**
   * Works the reader removed. Only a work the plan marks `added_by_reader` can
   * appear here, so this takes back a reader's own addition and never one the
   * planner chose.
   */
  removedSources: string[]
  instruction: string
  /** Set by Start: write the change, then approve. */
  thenApprove?: boolean
}

function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const heldWorks = computed(() => (props.works ?? []).filter((work) => work.in_corpus))
/** planWorks are the works the plan reads, with their origin. */
const planWorks = computed(() => heldWorks.value.filter((work) => !removedStaged.value.includes(work.title)))
/**
 * removedStaged holds works the reader removed from the plan.
 *
 * Only works the plan marks `added_by_reader` can enter this list, so a removal
 * here always takes back something the reader added. It is kept so the write can
 * send it, not so the UI can express arbitrary deletion.
 */
const removedStaged = ref<string[]>([])

/** removeStoredSource stages the removal of a work the reader added. */
function removeStoredSource(title: string) {
  const work = planWorks.value.find((item) => item.title === title)
  // Refused rather than trusted: only a reader-added work may be taken back, and
  // the flag lives on the plan so this cannot be spoofed by a stale view.
  if (!work?.added_by_reader) return
  if (!removedStaged.value.includes(title)) {
    removedStaged.value.push(title)
  }
}
/** missingWorks are the works the plan names that the library does not hold. */
const missingWorks = computed(() =>
  (props.works ?? []).filter((work) => !work.in_corpus).map((work) => work.title),
)
const methodChoices = computed(() => props.methods ?? [])

/**
 * methodDescriptionOf is what a method does, for the option text and the tooltip.
 *
 * It reads `description`, not `when_to_use`: the picker's job is to say what each
 * method *is*, while "when to use it" is a judgement the reader is making.
 */
function methodDescriptionOf(choice: PlanMethod): string {
  const description = (choice.description ?? '').trim()
  return description !== '' ? description : (choice.when_to_use ?? '').trim()
}

/** open is whether the panel is expanded. Collapsed shows only the hint. */
const open = ref(false)

watch(
  () => props.busy,
  (busy) => {
    if (busy) open.value = false
  },
)

const stagedMethod = ref(props.method)
const addedSources = ref<string[]>([])
const instruction = ref('')
const sourceQuery = ref('')
const pickerOpen = ref(false)
const pickerQuery = ref('')

/**
 * Reset when the plan changes, so a refresh after applying does not leave a
 * phantom diff. The snapshot is a string because the props are fresh arrays on
 * every render, and watching them by reference fired on mount.
 */
const planFingerprint = computed(() =>
  JSON.stringify([props.method, props.works ?? [], props.subQuestions ?? []]),
)

watch(planFingerprint, () => {
  stagedMethod.value = props.method
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
})

const stagedMethodChange = computed(() =>
  stagedMethod.value !== props.method ? stagedMethod.value : '',
)

const dirty = computed(
  () =>
    stagedMethodChange.value !== '' ||
    addedSources.value.length > 0 ||
    removedStaged.value.length > 0 ||
    instruction.value.trim() !== '',
)

/** remainingSources is what the plan would read after the staged changes. */
const remainingSources = computed(
  () => Math.max(0, heldWorks.value.length - removedStaged.value.length + addedSources.value.length),
)

/**
 * canRemoveSources is false: a work the plan came with is fixed.
 *
 * The checkpoint is a proposal *about* what to read, made from the question. A
 * reader who could delete the book the question names would be turning the plan
 * into a way to ask a different question while looking like they were editing the
 * same one — and for a question about one book that book is the research.
 *
 * The earlier rule allowed removing anything as long as one work remained, which
 * meant adding a second source silently unlocked a remove button on the first.
 * That is the opposite of what the plan is for.
 *
 * Only works the reader added can be taken back, which is `removeSource`'s
 * first branch: undoing your own addition is not the same as deleting the plan's.
 */
const worksAreFixed = true
const WORKS_FIXED_HINT =
  'This work came with the plan, because the question is about it. Add another to read alongside it.'

/** suggestedWorks are preview hits the plan does not already read. */
const suggestedWorks = computed(() => {
  const already = new Set(
    [...heldWorks.value.map((w) => w.title), ...addedSources.value].map((t) => t.toLowerCase()),
  )
  return (props.suggestions ?? []).filter(
    (work) => work.in_corpus && !already.has(work.title.trim().toLowerCase()),
  )
})

/** addSuggested stages a preview work the same way a search hit is staged. */
function addSuggested(work: PlanWork) {
  addSource({ id: 0, title: work.title, authors: work.author ? [work.author] : [], year: work.year ?? 0 })
}

/** selectableResults are search hits the plan does not already read. */
const selectableResults = computed(() => {
  const already = new Set([...heldWorks.value.map((w) => w.title), ...addedSources.value].map((t) => t.toLowerCase()))
  return (props.sourceResults ?? []).filter((item) => !already.has(item.title.trim().toLowerCase()))
})

/**
 * comparisonNeedsAnotherSource is the one rule the server enforces per method.
 *
 * compare-sources says the report sets works beside each other, and one work
 * cannot be compared with anything. Saying so here — before the reader presses a
 * button and gets a rejection — is the difference between a rule and a trap. It
 * counts what the plan would read after the staged changes, so adding or removing
 * a work updates it immediately.
 */
const comparisonNeedsAnotherSource = computed(
  () => stagedMethod.value === 'compare-sources' && remainingSources.value === 1,
)

/** openSourcePicker runs the search and opens the results dialog. */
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
  if (!addedSources.value.some((t) => t.toLowerCase() === title.toLowerCase())) {
    addedSources.value.push(title)
  }
  // Close on a pick. Leaving it open looked like the click did nothing: the work
  // vanished from the results (it is filtered out now that it is staged) while
  // the list it joined was behind the dialog.
  pickerOpen.value = false
  sourceQuery.value = ''
}

/**
 * removeSource takes back an addition the reader made.
 *
 * That is the only removal there is: a work the plan came with has no remove
 * control, so this cannot be reached with one. It is called "remove" because that
 * is the word on the button, and it undoes staging rather than deleting anything
 * the plan proposed.
 */
function removeSource(title: string) {
  const at = addedSources.value.findIndex((t) => t.toLowerCase() === title.toLowerCase())
  if (at >= 0) {
    addedSources.value.splice(at, 1)
  }
}

function apply() {
  if (!dirty.value) return
  emit('modify', {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedStaged.value],
    instruction: instruction.value.trim(),
  })
}

const confirmStart = ref(false)

/** onStartClick asks for confirmation only when there is something to apply. */
function onStartClick() {
  // Refused, not only disabled. A control that merely looks disabled still fires
  // if the reader reaches it by accident, and this one starts a research job.
  if (props.busy) return
  if (!dirty.value) {
    collapseForStart()
    emit('start')
    return
  }
  confirmStart.value = true
}

/**
 * collapseForStart folds the panel away once the research begins.
 *
 * Starting is the end of the decision this panel exists for: the reader has
 * chosen, and an open editing panel over a running job invites changes that can no
 * longer be applied. Collapsing leaves the plan and the progress line as the
 * things on screen.
 */
function collapseForStart() {
  open.value = false
  confirmStart.value = false
}

function toggleOpen() {
  if (props.busy) return
  open.value = !open.value
}

function confirmStartAndStart() {
  collapseForStart()
  emit('modify', {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedStaged.value],
    instruction: instruction.value.trim(),
    thenApprove: true,
  })
}

/**
 * Start without applying: the plan goes as it stands.
 *
 * Its own exit because the alternative was cancel, watch the staged state clear,
 * then press Start — three actions for one decision.
 */
function confirmStartDiscarding() {
  collapseForStart()
  stagedMethod.value = props.method
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
  emit('start')
}

/** summary is the one-line hint shown when the panel is collapsed. */
const summary = computed(() => {
  if (dirty.value) return 'Unsaved changes — open to review or discard.'
  const parts: string[] = []
  if (heldWorks.value.length > 0) {
    parts.push(`${heldWorks.value.length} source${heldWorks.value.length === 1 ? '' : 's'}`)
  }
  parts.push(methodLabel(props.method))
  return parts.join(' · ')
})
</script>

<template>
  <div class="border-border bg-muted/40 rounded-lg border" data-testid="research-plan-modify">
    <!-- The header is the collapse control, and it always states the next action:
         a collapsed panel that says nothing reads as a finished screen. -->
    <button
      type="button"
      class="hover:bg-muted/60 flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left disabled:cursor-not-allowed disabled:opacity-50"
      :aria-expanded="open && !busy"
      aria-controls="research-plan-modify-body"
      data-testid="research-plan-modify-toggle"
      :disabled="busy"
      @click="toggleOpen"
    >
      <ChevronDownIcon
        aria-hidden="true"
        class="size-4 shrink-0 transition-transform duration-200"
        :class="open ? '' : '-rotate-90'"
      />
      <span class="font-display text-xs tracking-[0.14em] uppercase">Modify Research Plan</span>
      <span v-if="!open" class="text-muted-foreground truncate text-xs">{{ summary }}</span>
      <span
        v-if="dirty"
        class="bg-foreground text-background ml-auto shrink-0 rounded-full px-2 py-0.5 text-[10px]"
      >
        unsaved
      </span>
    </button>

    <!-- Grid-based animation rather than a fixed max-height: the panel's content
         height changes as sources are added, and a guessed max-height either cut
         it off or animated to a size it never reached. -->
    <div
      class="grid transition-[grid-template-rows,opacity] duration-200 ease-out"
      :class="open && !busy ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
    >
      <div class="overflow-hidden">
        <div id="research-plan-modify-body" class="flex flex-col gap-4 px-3 pt-1 pb-3">
          <!-- Method -->
          <div class="flex w-full flex-col gap-1.5" data-testid="research-plan-method">
            <span class="text-xs font-medium">Method</span>
            <p class="text-muted-foreground text-xs" data-testid="research-plan-method-explainer">
              {{ METHOD_EXPLAINER }}
            </p>
            <!-- Full width, and each option carries its own description, so the
                 choice explains itself without a second line beneath it. -->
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
            <span class="text-xs font-medium">Focus works</span>
            <p class="text-muted-foreground text-xs">
              The works this question is about. Add one from this library, or remove one the plan
              names. The last focus work cannot be removed: the research needs something to read.
            </p>
            <!-- The one place a reader can act on a work the plan named and the
                 library lacks. Saying it here, beside the control that searches,
                 is more use than a note in the read-only plan above. -->
            <p
              v-if="missingWorks.length > 0"
              class="text-muted-foreground text-xs italic"
              data-testid="research-plan-missing-hint"
            >
              This plan names {{ missingWorks.join(', ') }}, which the library does not hold. Search
              above to add a work it does have, or import the missing one first.
            </p>

            <!-- What the corpus offers on these ideas, one click each.
                 The card previews this list read-only; the panel is the only place
                 a source can be added. Showing it in both makes the preview
                 actionable instead of decorative. -->
            <div v-if="suggestedWorks.length > 0" data-testid="research-plan-suggestions">
              <p class="text-muted-foreground text-xs">
                Add a focus work — these were found in this library for this plan:
              </p>
              <ul class="mt-1 flex flex-wrap gap-1">
                <li v-for="work in suggestedWorks" :key="'sug-' + work.title">
                  <button
                    type="button"
                    class="border-border hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                    :title="work.author ? `${work.title} — ${work.author}` : work.title"
                    @click="addSuggested(work)"
                  >
                    + {{ work.title }}
                  </button>
                </li>
              </ul>
            </div>

            <!-- Every work the plan reads, with a control only where one is allowed.
                 A work the reader added is removable; a work the planner chose is
                 not.
                 The distinction comes from the plan (`added_by_reader`), not from
                 this component's staging state: staging clears on reload, so every
                 work then looked planner-chosen and a work the reader had added was
                 described as "from the plan". -->
            <ul
              v-if="planWorks.length > 0 || addedSources.length > 0"
              class="flex flex-col gap-1"
              data-testid="research-plan-source-list"
            >
              <li
                v-for="work in planWorks"
                :key="'src-' + work.title"
                class="border-border bg-background flex items-baseline justify-between gap-2 rounded-md border px-2 py-1 text-sm"
              >
                <span class="text-muted-foreground min-w-0">
                  <span class="italic">{{ work.title }}</span>
                  <span v-if="work.year" class="text-xs">, {{ work.year }}</span>
                </span>
                <button
                  v-if="work.added_by_reader"
                  type="button"
                  class="text-muted-foreground hover:text-foreground shrink-0 text-xs underline-offset-2 hover:underline whitespace-nowrap"
                  :aria-label="`Remove ${work.title}`"
                  data-testid="research-plan-remove-source"
                  @click="removeStoredSource(work.title)"
                >
                  remove
                </button>
                <span
                  v-else
                  class="text-muted-foreground/60 shrink-0 text-xs italic whitespace-nowrap"
                  data-testid="research-plan-fixed-source"
                  :title="WORKS_FIXED_HINT"
                >
                  from the plan
                </span>
              </li>
              <li
                v-for="title in addedSources"
                :key="'added-' + title"
                class="border-border bg-background flex items-baseline justify-between gap-2 rounded-md border border-dashed px-2 py-1 text-sm"
                data-testid="research-plan-added-source"
              >
                <span class="text-muted-foreground min-w-0">
                  <span class="italic">{{ title }}</span>
                  <span class="text-muted-foreground/70 ml-1 text-xs">(will be added)</span>
                </span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-foreground shrink-0 text-xs underline-offset-2 hover:underline whitespace-nowrap"
                  data-testid="research-plan-undo-add"
                  @click="removeSource(title)"
                >
                  undo
                </button>
              </li>
            </ul>

            <!-- A search button, not search-as-you-type: typing into a live search
                 moved the page under the cursor on every keystroke and asked the
                 server a question nobody had finished. -->
            <div class="flex items-center gap-1.5">
              <input
                v-model="sourceQuery"
                type="search"
                class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-2 py-1.5 text-sm"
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
            <!-- The compare-sources rule, said before the button rather than
                 after it. A rejection on apply is a rule the reader only meets by
                 breaking it. -->
            <p
              v-if="comparisonNeedsAnotherSource"
              class="text-destructive text-xs"
              role="status"
              data-testid="research-plan-compare-warning"
            >
              Compare Sources needs at least two works to compare. Add another, or switch to
              Literature Review to read just this one.
            </p>

            <Dialog v-model:open="pickerOpen">
              <DialogContent class="sm:max-w-lg">
                <DialogHeader>
                  <DialogTitle>Add a work</DialogTitle>
                  <DialogDescription>
                    Works in this library whose title matches “{{ pickerQuery }}”. Adding one closes
                    this dialog and stages it for the plan.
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
                        <!--
                          One line per result, always: the title truncates and the
                          author never wraps. Giving the author a flexible column
                          broke names mid-surname ("— Walter / Rodney") while the
                          middle of the row stayed empty, which reads as a
                          formatting error rather than a long title.
                        -->
                        <span class="min-w-0 flex-1 truncate">
                          <span class="font-medium italic">{{ option.title }}</span>
                        </span>
                        <span
                          v-if="option.authors?.length || option.year"
                          class="text-muted-foreground shrink-0 text-xs whitespace-nowrap"
                        >
                          <template v-if="option.authors?.length">— {{ option.authors.join(', ') }}</template>
                          <template v-if="option.authors?.length && option.year">, </template>
                          <template v-if="option.year">{{ option.year }}</template>
                        </span>
                      </button>
                    </li>
                  </ul>
                  <p v-else class="text-muted-foreground py-2 text-sm" data-testid="research-plan-source-empty">
                    No work in this library matches that.
                  </p>
                </div>
                <DialogFooter>
                  <Button type="button" variant="outline" @click="pickerOpen = false">Close</Button>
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
        </div>
      </div>
    </div>

    <!-- The two exits. Start is outside the collapsible content: it is the
         decision this checkpoint exists for, so it is visible either way, and it
         sits where the chat composer's submit button sits. -->
    <div class="border-border flex flex-wrap items-center justify-end gap-2 border-t px-3 py-2">
      <span v-if="dirty" class="text-muted-foreground mr-auto text-xs italic" data-testid="research-plan-dirty">
        Unsaved changes
      </span>
      <Button
        type="button"
        variant="outline"
        size="sm"
        :disabled="busy || !dirty"
        data-testid="research-plan-modify-apply"
        @click="apply"
      >
        Modify plan
      </Button>
      <Dialog v-model:open="confirmStart">
        <!--
          Start is disabled, not merely dimmed, while something else is running.
          A `Button` renders a real <button disabled>, so the click cannot fire —
          but `onStartClick` also refuses on `busy` itself, because a control that
          only *looks* disabled is worse than one that looks enabled: the reader
          presses it by accident and a research job starts.
        -->
        <Button
          type="button"
          size="sm"
          :disabled="busy"
          data-testid="research-plan-start"
          @click="onStartClick"
        >
          Start research
        </Button>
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
</template>
