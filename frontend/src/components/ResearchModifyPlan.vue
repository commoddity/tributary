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
import MethodPicker from '@/components/MethodPicker.vue'
import PlanSkeletonEditor from '@/components/PlanSkeletonEditor.vue'
import type { PlanSkeleton, SourceOption, ResearchConcept, ResearchRelation } from '@/lib/research'
import { METHOD_EXPLAINER, METHOD_HINT, methodLabel } from '@/lib/method-label'
type PlanSubQuestion = { id: string; text: string; rationale?: string }
type PlanMethod = { name: string; description?: string; when_to_use?: string }
type PlanWork = {
  title: string
  author?: string
  year?: number
  in_corpus: boolean
  added_by_reader?: boolean
}

const props = defineProps<{
  method: string
  methods?: PlanMethod[]
  concepts: ResearchConcept[]
  relations?: ResearchRelation[]
  subQuestions: PlanSubQuestion[]
  works?: PlanWork[]
  busy?: boolean
  /** Results of a source search, supplied by the parent. */
  sourceResults?: SourceOption[]
  suggestions?: PlanWork[]
  sourceSearching?: boolean
  /** Other skeletons the server drafted for this plan, once the reader asks. */
  skeletonAlternatives?: PlanSkeleton[]
  skeletonDrafting?: boolean
}>()

const emit = defineEmits<{
  start: []
  /** The staged plan, ready to write. */
  modify: [change: PlanModification]
  /** A source search, when the reader asks for one. */
  searchSources: [query: string]
  /** Other skeletons to choose between, when the reader asks for them. */
  draftSkeletons: []
}>()

type PlanModification = {
  method: string
  addedSources: string[]
  removedSources: string[]
  instruction: string
  /** subQuestions is every line with the reader's staged text applied, in plan order. */
  subQuestions: PlanSubQuestion[]
  /** skeleton is the concepts and relations the reader shaped, or null when untouched. */
  skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] } | null
  /** Set by Start: write the change, then approve. */
  thenApprove?: boolean
}

const heldWorks = computed(() => (props.works ?? []).filter((work) => work.in_corpus))
/** planWorks are the works the plan reads, with their origin. */
const planWorks = computed(() => heldWorks.value.filter((work) => !removedStaged.value.includes(work.title)))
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

/** stagedTexts holds a rewritten line keyed by sub-question id, so a sibling
 * keeps the text it had rather than being resent from a stale copy. */
const stagedTexts = ref<Record<string, string>>({})

/** stagedSkeleton is the whole concepts-and-relations set the reader shaped, or
 * null when they have not touched it. Kept whole rather than as a diff: the
 * validator's rules are about the set, not about which row moved. */
const stagedSkeleton = ref<{ concepts: ResearchConcept[]; relations: ResearchRelation[] } | null>(null)
const planFingerprint = computed(() =>
  JSON.stringify([props.method, props.works ?? [], props.subQuestions ?? []]),
)

watch(planFingerprint, () => {
  stagedMethod.value = props.method
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
})

/** rewrittenLines are the sub-questions whose text the reader changed, in plan order. */
const rewrittenLines = computed(() =>
  (props.subQuestions ?? []).filter(
    (line) => stagedTexts.value[line.id] !== undefined && stagedTexts.value[line.id] !== line.text,
  ),
)

function textOf(line: PlanSubQuestion): string {
  return stagedTexts.value[line.id] ?? line.text
}

function stageText(id: string, text: string) {
  stagedTexts.value = { ...stagedTexts.value, [id]: text }
}

const stagedMethodChange = computed(() =>
  stagedMethod.value !== props.method ? stagedMethod.value : '',
)

const dirty = computed(
  () =>
    stagedMethodChange.value !== '' ||
    addedSources.value.length > 0 ||
    removedStaged.value.length > 0 ||
    instruction.value.trim() !== '' ||
    rewrittenLines.value.length > 0 ||
    skeletonChanged.value,
)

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

function removeSource(title: string) {
  const at = addedSources.value.findIndex((t) => t.toLowerCase() === title.toLowerCase())
  if (at >= 0) {
    addedSources.value.splice(at, 1)
  }
}

/** stagedLines is every sub-question with the reader's text applied, in plan order. */
const stagedLines = computed(() =>
  (props.subQuestions ?? []).map((line) => ({ ...line, text: textOf(line) })),
)

const skeletonConcepts = computed<ResearchConcept[]>(() => stagedSkeleton.value?.concepts ?? props.concepts)
const skeletonRelations = computed<ResearchRelation[]>(
  () => stagedSkeleton.value?.relations ?? props.relations ?? [],
)

function stageSkeleton(skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] }) {
  stagedSkeleton.value = skeleton
}

function chooseSkeleton(alternative: PlanSkeleton) {
  stagedSkeleton.value = { concepts: alternative.concepts, relations: alternative.relations }
}

const skeletonChanged = computed(() => {
  if (stagedSkeleton.value === null) return false
  return JSON.stringify(stagedSkeleton.value.concepts) !== JSON.stringify(props.concepts)
    || JSON.stringify(stagedSkeleton.value.relations) !== JSON.stringify(props.relations ?? [])
})

/** modification is what both exits emit. One builder, because a staged field added
 * to one emit site and not the other silently drops the reader's edit. */
function modification(thenApprove = false): PlanModification {
  return {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedStaged.value],
    instruction: instruction.value.trim(),
    subQuestions: stagedLines.value,
    skeleton: skeletonChanged.value ? stagedSkeleton.value : null,
    thenApprove,
  }
}

function apply() {
  if (!dirty.value) return
  emit('modify', modification())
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
  emit('modify', modification(true))
}

function confirmStartDiscarding() {
  collapseForStart()
  stagedMethod.value = props.method
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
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
            <p class="text-muted-foreground text-xs" data-testid="research-plan-method-explainer">
              {{ METHOD_EXPLAINER }}
            </p>
            <MethodPicker
              :methods="methodChoices"
              :model-value="stagedMethod"
              :disabled="busy"
              @update:model-value="stagedMethod = $event"
            />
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

          <!-- Sub-questions. Before this, the only way to change a line was the
               prose box below, which the model may or may not honour. -->
          <div
            v-if="(subQuestions ?? []).length > 0"
            class="flex w-full flex-col gap-1.5"
            data-testid="research-plan-subquestions"
          >
            <span class="text-xs font-medium">The questions</span>
            <p class="text-muted-foreground text-xs">
              Rewrite a line and only that line's searches are redrawn. Reordering or adding a line
              is the box at the bottom.
            </p>
            <div
              v-for="(line, index) in subQuestions"
              :key="line.id"
              class="flex items-start gap-1.5"
            >
              <span class="text-muted-foreground w-4 shrink-0 pt-1.5 text-xs">{{ index + 1 }}.</span>
              <textarea
                :value="textOf(line)"
                :aria-label="`Question ${index + 1}`"
                :data-testid="`research-plan-subquestion-${line.id}`"
                :disabled="busy"
                rows="2"
                class="border-input focus-visible:border-ring w-full resize-y rounded-md border bg-transparent px-2 py-1.5 text-sm"
                @input="stageText(line.id, ($event.target as HTMLTextAreaElement).value)"
              />
            </div>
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
            <!-- The requirement is rendered by MethodPicker from the declaration the
                 server sends, so the client holds no rule of its own. -->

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

          <!-- The skeleton. T68's close-out said a sub-question was editable here;
               this is the rest of the plan the reader was promised a say in. -->
          <div v-if="(concepts ?? []).length > 0" class="flex flex-col gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                :disabled="busy === true || skeletonDrafting === true"
                data-testid="plan-skeleton-other"
                @click="emit('draftSkeletons')"
              >
                {{ skeletonDrafting === true ? 'Drafting…' : 'Show me other arguments' }}
              </Button>
              <p class="text-muted-foreground text-xs">
                A different reading of the same question, drafted for you to compare.
              </p>
            </div>
            <ul
              v-if="(skeletonAlternatives ?? []).length > 0"
              class="flex flex-col gap-1.5"
              data-testid="plan-skeleton-alternatives"
            >
              <li
                v-for="(alternative, index) in skeletonAlternatives"
                :key="alternative.name ?? index"
                class="border-border bg-background flex items-baseline justify-between gap-2 rounded-md border px-2 py-1.5"
              >
                <span class="min-w-0">
                  <span class="text-sm font-medium">{{ alternative.name ?? `Argument ${index + 1}` }}</span>
                  <span class="text-muted-foreground block text-xs">
                    {{ alternative.concepts.length }} ideas, {{ alternative.relations.length }} relations
                  </span>
                </span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-foreground shrink-0 text-xs underline-offset-2 hover:underline"
                  :disabled="busy === true"
                  data-testid="plan-skeleton-choose"
                  @click="chooseSkeleton(alternative)"
                >
                  use this
                </button>
              </li>
            </ul>
            <PlanSkeletonEditor
              :concepts="skeletonConcepts"
              :relations="skeletonRelations"
              :busy="busy"
              @update="stageSkeleton"
            />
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
