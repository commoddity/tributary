<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { PlusIcon, Trash2Icon } from '@lucide/vue'

import PlanSection from '@/components/PlanSection.vue'
import PlanSkeletonEditor from '@/components/PlanSkeletonEditor.vue'
import MethodBadge from '@/components/MethodBadge.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import ResearchDock from '@/components/ResearchDock.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { methodLabel } from '@/lib/method-label'
import type { ResearchConcept, ResearchRelation } from '@/lib/research'

type PlanSubQuestion = { id: string; text: string; rationale?: string }
type PlanWork = {
  title: string
  author?: string
  year?: number
  in_corpus: boolean
  added_by_reader?: boolean
}

const props = withDefaults(defineProps<{
  method: string
  /** stagedMethod is the method the reader picked in the setup strip, empty when untouched. */
  stagedMethod?: string
  concepts: ResearchConcept[]
  relations?: ResearchRelation[]
  subQuestions: PlanSubQuestion[]
  works?: PlanWork[]
  busy?: boolean
  /** focusOnly is whether named works are the whole shelf rather than an addition. */
  focusOnly?: boolean
  suggestions?: PlanWork[]
  /** Suggested focus works found by the corpus during planning, split by kind. */
  focusSuggestions?: {
    books?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
    articles?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
    summary?: string
    loading?: boolean
    none_reason?: string
  } | null
  /** stagedSources are works staged for addition from outside the panel (right sidebar +). */
  stagedSources?: string[]
  /** stagedRemovals are works staged for removal from the card, restored on reload. */
  stagedRemovals?: string[]
  /** stagedExclusions are works the reader excluded from this research. */
  stagedExclusions?: string[]
  /** open mirrors the panel's state, so the view can disable the composer beside it. */
  open?: boolean
}>(), {
  stagedMethod: '',
  relations: () => [],
  works: () => [],
  busy: false,
  focusOnly: false,
  suggestions: () => [],
  focusSuggestions: null,
  stagedSources: () => [],
  stagedRemovals: () => [],
  stagedExclusions: () => [],
  open: false,
})

const emit = defineEmits<{
  start: []
  /** The staged plan, ready to write. */
  modify: [change: PlanModification]
  /** The view opens the right sidebar's Search/Browse tab to add focus works. */
  browseWorks: []
  /** stagedAdditions changed, so the view can sync its sidebar + target. */
  'update:stagedSources': [titles: string[]]
  /** stagedRemovals changed, so the view can persist removals across reloads. */
  'update:stagedRemovals': [titles: string[]]
  'update:stagedExclusions': [titles: string[]]
  /** The method the strip staged, or empty when the reader put it back. */
  'update:stagedMethod': [name: string]
  /** Whether this strip's panel is open, which the view needs to disable the composer. */
  'update:open': [value: boolean]
  clearSuggestions: []
}>()

type PlanModification = {
  method: string
  addedSources: string[]
  removedSources: string[]
  excludedSources?: string[]
  instruction: string
  /** subQuestions is every line with the reader's staged text applied, in plan order. */
  subQuestions: PlanSubQuestion[]
  /** skeleton is the concepts and relations the reader shaped, or null when untouched. */
  skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] } | null
  /** Set by Start: write the change, then approve. */
  thenApprove?: boolean
  /** focusOnly is the reader's scope choice when it differs from the plan's. */
  focusOnly?: boolean
}

const HELP =
  'Changes here are staged in the browser until you save them. Save modified plan writes them ' +
  'and leaves the plan on screen; Start research writes them and begins reading the corpus.'

/** expanded is the panel's own state. The dock owns the strip's toggle, so this
 * only has to mirror it and tell the view, which disables the composer beside it. */
const expanded = ref(props.open)

watch(
  () => props.open,
  (open) => {
    expanded.value = open
    if (open) resetToPrompt()
  },
)

watch(
  () => props.busy,
  (busy) => {
    if (busy) expanded.value = false
  },
)

function setOpen(value: boolean) {
  expanded.value = value
  if (!value) confirmStart.value = false
  emit('update:open', value)
}

/** closePanel is the dock's request to shut. Staged edits go with it, so a panel holding
 * unsaved changes asks first rather than dropping them on an X. */
function closePanel() {
  askDiscard()
}

/** openSection keeps one block open at a time: the panel is a list a reader scans,
 * and five expanded forms at once is the wall it was. */
type SectionName = 'change' | 'questions' | 'works' | 'ideas'
const openingSection: SectionName = 'change'
const openSection = ref<SectionName | ''>(openingSection)

function resetToPrompt() {
  openSection.value = openingSection
}

function chooseSection(name: string) {
  openSection.value = openSection.value === name ? '' : (name as SectionName)
}

/** stagedMethod is the strip's pick while it differs from the plan's own method. The
 * strip owns the control now, so the panel reads the stage instead of keeping one. */
const stagedMethod = computed(() => {
  const staged = (props.stagedMethod ?? '').trim()
  return staged !== '' ? staged : props.method
})

const instruction = ref('')
const addedSources = ref<string[]>([...(props.stagedSources ?? [])])
const removedStaged = ref<string[]>([...(props.stagedRemovals ?? [])])
const excludedStaged = ref<string[]>([...(props.stagedExclusions ?? [])])
/** stagedFocusOnly is null until the reader touches the scope switch. */
const stagedFocusOnly = ref<boolean | null>(null)

watch(
  () => props.stagedSources,
  (titles) => {
    if (!titles) return
    addedSources.value = titles.filter((title) => title.trim() !== '')
  },
)

watch(
  () => props.stagedRemovals,
  (titles) => {
    if (!titles) return
    removedStaged.value = titles.filter((title) => title.trim() !== '')
  },
)

watch(
  () => props.stagedExclusions,
  (titles) => {
    if (!titles) return
    excludedStaged.value = titles.filter((title) => title.trim() !== '')
  },
)

/** stagedTexts holds a rewritten line keyed by sub-question id, so a sibling
 * keeps the text it had rather than being resent from a stale copy. */
const stagedTexts = ref<Record<string, string>>({})

/** stagedAdded is the reader's own lines, typed into the block and sent as the whole
 * list on save. Nothing here is stored until Save modified plan. */
const stagedAdded = ref<PlanSubQuestion[]>([])

/** stagedRemoved is the stored lines the reader took out, kept by id so a row that
 * was rewritten before it was removed still removes the line it names. */
const stagedRemoved = ref<string[]>([])

/** stagedConcepts is the ideas the reader shaped, or null when untouched. Arrows are not
 * staged: the server redrafts them when the ideas changed. */
const stagedConcepts = ref<ResearchConcept[] | null>(null)

const skeletonConcepts = computed<ResearchConcept[]>(() => stagedConcepts.value ?? props.concepts)
const skeletonRelations = computed<ResearchRelation[]>(() => props.relations ?? [])

function stageConcepts(concepts: ResearchConcept[]) {
  stagedConcepts.value = concepts
}

const planFingerprint = computed(() =>
  JSON.stringify([
    props.method,
    props.focusOnly,
    props.works ?? [],
    props.subQuestions ?? [],
    props.concepts ?? [],
  ]),
)

watch(planFingerprint, () => {
  addedSources.value = []
  removedStaged.value = []
  excludedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
  stagedAdded.value = []
  stagedRemoved.value = []
  stagedConcepts.value = null
  stagedFocusOnly.value = null
  emit('update:stagedSources', [])
  emit('update:stagedRemovals', [])
  emit('update:stagedExclusions', [])
})

const focusOnlyEffective = computed(() => stagedFocusOnly.value ?? props.focusOnly)

function stageFocusOnly(value: boolean) {
  stagedFocusOnly.value = value
}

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

/** rows are the questions as the reader has them: the plan's own, less the ones taken
 * out, with the staged text, then the lines the reader added at the end. */
const rows = computed<PlanSubQuestion[]>(() => [
  ...(props.subQuestions ?? [])
    .filter((line) => !stagedRemoved.value.includes(line.id))
    .map((line) => ({ ...line, text: textOf(line) })),
  ...stagedAdded.value,
])

/** questionFloor is the plan validator's minimum, which a save below it cannot store. */
const questionFloor = 2
const questionCeiling = 20

const atFloor = computed(() => rows.value.length <= questionFloor)
const atCeiling = computed(() => rows.value.length >= questionCeiling)

function stageRowText(id: string, text: string) {
  if (stagedAdded.value.some((line) => line.id === id)) {
    stagedAdded.value = stagedAdded.value.map((line) => (line.id === id ? { ...line, text } : line))
    return
  }
  stageText(id, text)
}

function addQuestion() {
  if (atCeiling.value) return
  stagedAdded.value = [
    ...stagedAdded.value,
    { id: questionID([...(props.subQuestions ?? []), ...stagedAdded.value]), text: '', rationale: '' },
  ]
}

/** pendingQuestion is the line whose delete was pressed, awaiting a yes. */
const pendingQuestion = ref<PlanSubQuestion | null>(null)

/** askRemoveQuestion only opens the confirmation: removing a question drops a section of
 * the report, which is more than pressing an X may expect. */
function askRemoveQuestion(line: PlanSubQuestion) {
  if (atFloor.value) return
  pendingQuestion.value = line
}

/** removeLabel names the line an icon delete takes out, which the icon cannot say. */
function removeLabel(index: number, line: PlanSubQuestion): string {
  const named = line.text.trim().slice(0, 60)
  return named === '' ? `Remove question ${index + 1}` : `Remove question ${index + 1}: ${named}`
}

function confirmRemoveQuestion() {
  const line = pendingQuestion.value
  pendingQuestion.value = null
  if (line === null) return
  if (stagedAdded.value.some((added) => added.id === line.id)) {
    stagedAdded.value = stagedAdded.value.filter((added) => added.id !== line.id)
    return
  }
  if (!stagedRemoved.value.includes(line.id)) {
    stagedRemoved.value = [...stagedRemoved.value, line.id]
  }
}

/** blankLines are rows with no text, which the server's validator refuses. */
const blankLines = computed(() => rows.value.filter((line) => line.text.trim() === ''))

/** blocked is the sentence that holds Save while a row has no text. */
const blocked = computed(() =>
  blankLines.value.length > 0 ? 'Every question needs its text: type the one you left blank, or remove it.' : '',
)

/** questionID makes an id the plan validator accepts and cannot collide with. */
function questionID(existing: { id: string }[]): string {
  const taken = new Set(existing.map((line) => line.id))
  let n = 1
  while (taken.has(`sq_reader_${n}`)) n += 1
  return `sq_reader_${n}`
}

const questionsChanged = computed(
  () => stagedAdded.value.length > 0 || stagedRemoved.value.length > 0,
)

const stagedMethodChange = computed(() =>
  stagedMethod.value !== props.method ? stagedMethod.value : '',
)

/** conceptsChanged is whether the reader altered the ideas, which is what makes the
 * server redraft the arrows. Reordering counts: it changes the order the report uses. */
const conceptsChanged = computed(
  () => stagedConcepts.value !== null && JSON.stringify(stagedConcepts.value) !== JSON.stringify(props.concepts),
)

const focusOnlyChanged = computed(
  () => stagedFocusOnly.value !== null && stagedFocusOnly.value !== props.focusOnly,
)

const dirty = computed(
  () =>
    stagedMethodChange.value !== '' ||
    addedSources.value.length > 0 ||
    removedStaged.value.length > 0 ||
    excludedStaged.value.length > 0 ||
    instruction.value.trim() !== '' ||
    rewrittenLines.value.length > 0 ||
    questionsChanged.value ||
    conceptsChanged.value ||
    focusOnlyChanged.value,
)

/** heldWorks are the works the library holds, with the ones staged for removal dropped. */
const heldWorks = computed(() =>
  (props.works ?? []).filter(
    (work) => work.in_corpus && !removedStaged.value.includes(work.title),
  ),
)

/** planWorks are the works the plan came with: the ones a reader may now take back. */
const removedWorks = computed(() =>
  (props.works ?? []).filter((work) => removedStaged.value.includes(work.title)),
)
const planWorks = computed(() => heldWorks.value.filter((work) => !work.added_by_reader))
const readerWorks = computed(() => heldWorks.value.filter((work) => work.added_by_reader))
const missingWorks = computed(() =>
  (props.works ?? []).filter((work) => !work.in_corpus).map((work) => work.title),
)

/** isSourceKind names a concept that is a work or a person rather than an idea. The Focus
 * works block owns those, so a count of the ideas must not include them. */
function isSourceKind(kind: string | undefined): boolean {
  const normal = (kind ?? '').toLowerCase().trim()
  return normal === 'work' || normal === 'actor'
}

/** ideaCount is the ideas the block actually lists, which is what its badge claims. */
const ideaCount = computed(
  () => skeletonConcepts.value.filter((concept) => !isSourceKind(concept.kind)).length,
)

/** suggestedWorks are preview hits the plan does not already read. */
const suggestedWorks = computed(() => {
  const already = new Set(
    [...heldWorks.value.map((work) => work.title), ...addedSources.value].map((title) => title.toLowerCase()),
  )
  return (props.suggestions ?? []).filter(
    (work) => work.in_corpus && !already.has(work.title.trim().toLowerCase()),
  )
})

/** focusSuggestedBooks and focusSuggestedArticles are suggested corpus works not already on the plan. */
const focusSuggestedBooks = computed(() => {
  const already = new Set(
    [...heldWorks.value.map((work) => work.title), ...addedSources.value].map((title) => title.toLowerCase()),
  )
  return (props.focusSuggestions?.books ?? []).filter(
    (work) => !already.has(work.title.trim().toLowerCase()),
  )
})
const focusSuggestedArticles = computed(() => {
  const already = new Set(
    [...heldWorks.value.map((work) => work.title), ...addedSources.value].map((title) => title.toLowerCase()),
  )
  return (props.focusSuggestions?.articles ?? []).filter(
    (work) => !already.has(work.title.trim().toLowerCase()),
  )
})

/** focusCount is the active plus staged focus works, shown on the section badge. */
const focusCount = computed(() => heldWorks.value.length + addedSources.value.length)

/** hasFocusPanelContent decides whether the merged Focus works area has anything to say. */

const summaryPoints = computed(() => {
  const raw = (props.focusSuggestions?.summary ?? '').trim()
  if (raw === '') return []
  return raw
    .split(/\n+/)
    .map((line) => line.replace(/^[-•*]\s*/, '').trim())
    .filter((line) => line !== '')
})

const hasFocusSuggestionsToClear = computed(
  () =>
    Boolean(props.focusSuggestions?.loading) ||
    Boolean(props.focusSuggestions?.summary) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    (props.focusSuggestions?.books?.length ?? 0) > 0 ||
    (props.focusSuggestions?.articles?.length ?? 0) > 0,
)

const hasFocusPanelContent = computed(
  () =>
    suggestedWorks.value.length > 0 ||
    focusSuggestedBooks.value.length > 0 ||
    focusSuggestedArticles.value.length > 0 ||
    Boolean(props.focusSuggestions?.summary) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    Boolean(props.focusSuggestions?.loading),
)

/** addFocusWorkByTitle stages any work by title, from a suggestion or the sidebar. */
function addFocusWorkByTitle(work: { title: string; author?: string; year?: number }) {
  stageAddition(work.title)
}

function stageAddition(title: string) {
  const trimmed = title.trim()
  if (trimmed === '') return
  if (!addedSources.value.some((t) => t.toLowerCase() === trimmed.toLowerCase())) {
    addedSources.value.push(trimmed)
    emit('update:stagedSources', [...addedSources.value])
  }
}

function undoAddition(title: string) {
  addedSources.value = addedSources.value.filter((t) => t !== title)
  emit('update:stagedSources', [...addedSources.value])
}

function restoreRemoval(title: string) {
  removedStaged.value = removedStaged.value.filter((t) => t !== title)
  emit('update:stagedRemovals', [...removedStaged.value])
}

/** pendingRemoval is the work whose delete was pressed, awaiting a yes. */
const pendingRemoval = ref('')

function askRemove(title: string) {
  pendingRemoval.value = title
}

function confirmRemove() {
  const title = pendingRemoval.value
  pendingRemoval.value = ''
  if (title === '') return
  undoAddition(title)
  if (!removedStaged.value.includes(title)) {
    removedStaged.value = [...removedStaged.value, title]
  }
  emit('update:stagedRemovals', [...removedStaged.value])
}

/** line is the strip summary: the questions, the works, and whether edits are pending. */
const line = computed(() => {
  const parts: string[] = []
  const questions = rows.value.length
  if (questions > 0) {
    parts.push(`${questions} question${questions === 1 ? '' : 's'}`)
  }
  const held = heldWorks.value.length + addedSources.value.length
  if (held > 0) {
    parts.push(`${held} source${held === 1 ? '' : 's'}`)
    parts.push(focusOnlyEffective.value ? 'only these works' : 'include these works')
  }
  if (dirty.value) {
    parts.push('unsaved changes')
  }
  return parts.join(' · ')
})

/** modification is what both exits emit. One builder, because a staged field added
 * to one emit site and not the other silently drops the reader's edit. */
function modification(thenApprove = false): PlanModification {
  const change: PlanModification = {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedStaged.value],
    excludedSources: [...excludedStaged.value],
    instruction: instruction.value.trim(),
    subQuestions: rows.value.map((line) => ({
      id: line.id,
      text: line.text,
      rationale: line.rationale ?? '',
    })),
    skeleton: conceptsChanged.value
      ? { concepts: skeletonConcepts.value, relations: skeletonRelations.value }
      : null,
    thenApprove,
  }
  if (focusOnlyChanged.value) {
    change.focusOnly = focusOnlyEffective.value
  }
  return change
}

function apply() {
  if (!dirty.value || blocked.value !== '') return
  emit('modify', modification())
}

const confirmStart = ref(false)
const confirmDiscard = ref(false)

/** clearStaged drops every staged edit without writing any of it. One function, because
 * the two ways out that discard must clear the same fields. */
function clearStaged() {
  emit('update:stagedMethod', '')
  addedSources.value = []
  removedStaged.value = []
  excludedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
  stagedAdded.value = []
  stagedRemoved.value = []
  stagedConcepts.value = null
  stagedFocusOnly.value = null
  emit('update:stagedSources', [])
  emit('update:stagedRemovals', [])
  emit('update:stagedExclusions', [])
}

/** askDiscard only asks when there is something to lose; a clean panel just shuts. */
function askDiscard() {
  if (props.busy) return
  if (!dirty.value) {
    setOpen(false)
    return
  }
  confirmDiscard.value = true
}

function discardChanges() {
  confirmDiscard.value = false
  clearStaged()
  resetToPrompt()
  setOpen(false)
}

/** onStartClick asks for confirmation only when there is something to apply. */
function onStartClick() {
  // Refused, not only disabled. A control that merely looks disabled still fires
  // if the reader reaches it by accident, and this one starts a research job.
  if (props.busy || blocked.value !== '') return
  if (!dirty.value) {
    collapseForStart()
    emit('start')
    return
  }
  confirmStart.value = true
}

function collapseForStart() {
  expanded.value = false
  confirmStart.value = false
}

function confirmStartAndStart() {
  collapseForStart()
  emit('modify', modification(true))
}

function confirmStartDiscarding() {
  collapseForStart()
  clearStaged()
  emit('start')
}
</script>

<template>
  <ResearchDock
    :open="expanded"
    testid="research-plan-modify"
    title="Modify research plan"
    :line="line"
    :busy="busy"
    :help="HELP"
    :attached="false"
    raised
    keep-mounted
    @update:open="setOpen"
    @close="closePanel"
  >
    <template #label>
      <MethodBadge :name="stagedMethod" testid="research-plan-method-label" />
    </template>

    <template #actions>
      <!-- Start is disabled, not merely dimmed, while something else is running: a
           control that only looks disabled fires when the reader reaches it. -->
      <Button
        type="button"
        size="sm"
        class="bg-start text-start-foreground hover:bg-start/90"
        :disabled="busy || blocked !== ''"
        data-testid="research-plan-start"
        @click="onStartClick"
      >
        Start research
      </Button>
    </template>

    <Dialog v-model:open="confirmStart">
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
              class="hover:bg-start/10 hover:text-start"
              data-testid="research-plan-start-discard"
              @click="confirmStartDiscarding"
            >
              Start without applying
            </Button>
            <Button
              type="button"
              class="bg-start text-start-foreground hover:bg-start/90"
              data-testid="research-plan-start-confirm"
              @click="confirmStartAndStart"
            >
              Apply and start
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <div class="flex flex-col gap-3 p-4">
      <!-- The prose box is first because it is the whole plan in one sentence: a
           reader who knows what is wrong says so, rather than hunting for the field
           that says it. It is the one block that opens on arrival. -->
      <PlanSection
        name="change"
        title="What should change?"
        note="The model rewrites the plan to match what you say."
        :open="openSection === 'change'"
        @open="chooseSection"
      >
        <div class="flex flex-col gap-1">
          <textarea
            id="research-change"
            v-model="instruction"
            aria-label="What should change?"
            data-testid="research-plan-instruction"
            rows="2"
            class="border-input focus-visible:border-ring w-full resize-y rounded-md border bg-transparent px-3 py-2 text-sm"
            placeholder="Drop the third question and ask about the chapter instead."
          />
          <p class="text-muted-foreground text-xs">
            Write what should be different and the model rewrites the whole plan to match, including
            how the ideas connect. This is the place to change any part of the plan: the questions,
            the works it reads, and the ideas each have their own section below. Nothing is written
            until you press Save modified plan.
          </p>
          <span class="text-muted-foreground text-xs" data-testid="research-plan-method-summary">
            {{ methodLabel(stagedMethod) }} — chosen in research setup above the prompt.
          </span>
        </div>
      </PlanSection>

      <PlanSection
        name="questions"
        title="The questions"
        note="The lines the research will read for."
        :count="rows.length"
        :open="openSection === 'questions'"
        @open="chooseSection"
      >
        <div class="flex flex-col gap-1.5" data-testid="research-plan-subquestions">
          <p class="text-muted-foreground text-xs">
            Rewrite a line and only that line's searches are redrawn. A line you add has its
            searches written when you save.
          </p>
          <div
            v-for="(sub, index) in rows"
            :key="sub.id"
            class="flex items-start gap-1.5"
          >
            <span class="text-muted-foreground w-4 shrink-0 pt-1.5 text-xs">{{ index + 1 }}.</span>
            <textarea
              :value="sub.text"
              :aria-label="`Question ${index + 1}`"
              :data-testid="`research-plan-subquestion-${sub.id}`"
              :disabled="busy"
              rows="1"
              class="border-input focus-visible:border-ring field-sizing-content min-h-8 w-full resize-y rounded-md border bg-transparent px-2 py-1.5 text-sm"
              @input="stageRowText(sub.id, ($event.target as HTMLTextAreaElement).value)"
            />
            <button
              type="button"
              class="text-muted-foreground hover:text-destructive mt-1.5 shrink-0 disabled:opacity-40"
              :aria-label="removeLabel(index, sub)"
              :disabled="busy === true || atFloor"
              data-testid="research-plan-remove-question"
              @click="askRemoveQuestion(sub)"
            >
              <Trash2Icon aria-hidden="true" class="size-3.5" />
            </button>
          </div>
          <p v-if="rows.length === 0" class="text-muted-foreground text-xs italic" data-testid="research-plan-subquestions-empty">
            This plan has no questions yet. Add one below, or use the box above to ask for them.
          </p>
          <p v-if="rows.length > 0 && atFloor" class="text-muted-foreground text-xs italic" data-testid="research-plan-question-floor">
            A plan reads for at least {{ questionFloor }} questions, so none can be removed below that.
          </p>
          <p v-if="atCeiling" class="text-muted-foreground text-xs italic" data-testid="research-plan-question-ceiling">
            A plan reads for at most {{ questionCeiling }} questions, so no more can be added.
          </p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="self-start"
            :disabled="busy === true || atCeiling"
            data-testid="research-plan-add-question"
            @click="addQuestion"
          >
            <PlusIcon class="size-3.5" aria-hidden="true" /> Add question
          </Button>
        </div>
      </PlanSection>

      <PlanSection
        name="works"
        title="Focus works"
        note="The works the research reads, with suggestions the library offers."
        :count="focusCount"
        :open="openSection === 'works'"
        @open="chooseSection"
      >
        <div class="flex flex-col gap-2" data-testid="research-plan-sources">
          <div class="flex items-start justify-between gap-2">
            <p class="text-muted-foreground text-xs">
              {{
                focusOnlyEffective
                  ? 'Searches these works and nothing else. Every claim cites one of them.'
                  : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.'
              }}
            </p>
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="shrink-0"
              :disabled="busy"
              data-testid="research-plan-choose-works"
              @click="emit('browseWorks')"
            >
              <PlusIcon class="size-3.5" aria-hidden="true" /> Add works
            </Button>
          </div>
          <div
            v-if="focusCount > 0"
            class="border-border flex flex-col gap-1 rounded-md border px-2 py-1.5"
            data-testid="research-plan-focus-scope"
          >
            <div class="flex items-center gap-2">
              <Switch
                id="research-plan-focus-only"
                :model-value="focusOnlyEffective === true"
                :disabled="busy"
                data-testid="research-plan-focus-only"
                @update:model-value="stageFocusOnly($event === true)"
              />
              <label for="research-plan-focus-only" class="text-xs font-medium" data-testid="research-plan-focus-only-label">
                {{ focusOnlyEffective ? 'Only include these works' : 'Include these works' }}
              </label>
            </div>
            <p class="text-muted-foreground text-xs" data-testid="research-plan-focus-only-hint">
              {{
                focusOnlyEffective
                  ? 'Searches these works and nothing else. Every claim cites one of them, so a question they do not answer goes unanswered.'
                  : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.'
              }}
            </p>
          </div>
          <!-- The one place a reader can act on a work the plan named and the
               library lacks. Saying it here, beside the control that searches,
               is more use than a note in the read-only plan above. -->
          <p
            v-if="missingWorks.length > 0"
            class="text-muted-foreground text-xs italic"
            data-testid="research-plan-missing-hint"
          >
            This plan names {{ missingWorks.join(', ') }}, which the library does not hold. Search
            below to add a work it does have, or import the missing one first.
          </p>

          <div class="border-border flex flex-col gap-1.5 rounded-md border p-2" data-testid="research-plan-focus-combined">
            <div class="flex items-center gap-2">
              <span class="text-muted-foreground shrink-0 text-[0.65rem] tracking-[0.12em] uppercase">
                Active focus works
              </span>
              <span class="border-border flex-1 border-t" />
            </div>
            <div class="flex flex-col gap-1.5" data-testid="research-plan-source-list">
            <ul v-if="removedWorks.length > 0" class="flex flex-col gap-1" data-testid="research-plan-removed-sources">
              <li
                v-for="work in removedWorks"
                :key="'rm-' + work.title"
                class="border-border bg-background flex items-baseline justify-between gap-2 rounded-md border px-2 py-1 text-sm"
              >
                <span class="text-muted-foreground min-w-0">
                  <span class="italic line-through opacity-60">{{ work.title }}</span>
                  <span class="ml-1 text-xs italic">will be removed</span>
                </span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-foreground shrink-0 text-xs"
                  :aria-label="`Keep ${work.title}`"
                  :disabled="busy"
                  data-testid="research-plan-restore-source"
                  @click="restoreRemoval(work.title)"
                >
                  Undo
                </button>
              </li>
            </ul>
            <ul v-if="planWorks.length > 0 || readerWorks.length > 0" class="flex flex-col gap-1">
              <li
                v-for="work in [...planWorks, ...readerWorks]"
                :key="'src-' + work.title"
                class="border-border bg-background flex items-baseline justify-between gap-2 rounded-md border px-2 py-1 text-sm"
              >
                <span class="text-muted-foreground min-w-0">
                  <span class="italic">{{ work.title }}</span>
                  <span v-if="work.year" class="text-xs">, {{ work.year }}</span>
                </span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-destructive shrink-0"
                  :aria-label="`Remove ${work.title}`"
                  :disabled="busy"
                  data-testid="research-plan-remove-source"
                  @click="askRemove(work.title)"
                >
                  <Trash2Icon aria-hidden="true" class="size-3.5" />
                </button>
              </li>
            </ul>
            <p v-else class="text-muted-foreground text-xs italic" data-testid="research-plan-no-sources">
              No focus works yet. The search ranges over the whole library.
            </p>

            <div
              v-if="addedSources.length > 0"
              class="border-border flex flex-col gap-1.5 border-t pt-2"
              data-testid="research-plan-added-sources"
            >
              <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">
                Will be added
              </span>
              <ul class="flex flex-wrap gap-1">
                <li
                  v-for="title in addedSources"
                  :key="'added-' + title"
                  class="border-border bg-background flex items-center gap-1 rounded-full border border-dashed px-2 py-0.5 text-xs"
                  data-testid="research-plan-added-source"
                >
                  <span class="italic">{{ title }}</span>
                  <button
                    type="button"
                    :aria-label="`Undo adding ${title}`"
                    :disabled="busy"
                    data-testid="research-plan-undo-add"
                    @click="undoAddition(title)"
                  >
                    ×
                  </button>
                </li>
              </ul>
            </div>
            </div>
          </div>

          <div
            v-if="hasFocusPanelContent"
            class="border-border flex flex-col gap-1.5 rounded-md border p-2"
            data-testid="research-plan-suggestions"
          >
            <div class="flex items-start justify-between gap-2">
              <span class="text-muted-foreground shrink-0 text-[0.65rem] tracking-[0.12em] uppercase">
                Suggested from the library
              </span>
              <Button
                v-if="hasFocusSuggestionsToClear"
                type="button"
                variant="outline"
                size="sm"
                class="h-6 shrink-0 px-2 text-xs"
                :disabled="busy"
                data-testid="research-plan-modify-clear-suggestions"
                @click="emit('clearSuggestions')"
              >
                Clear
              </Button>
            </div>
            <p v-if="focusSuggestions?.loading" class="text-muted-foreground text-xs" data-testid="research-plan-focus-loading">
              Searching the library for relevant books and articles…
            </p>
            <div
              v-else-if="focusSuggestions?.summary"
              class="border-border bg-muted/30 rounded-md border p-2.5 text-xs"
              data-testid="research-plan-focus-summary"
            >
              <ul class="text-muted-foreground flex list-disc flex-col gap-1 pl-4">
                <li v-for="(point, index) in summaryPoints" :key="index">{{ point }}</li>
              </ul>
            </div>
            <p
              v-else-if="(focusSuggestions?.books?.length ?? 0) === 0 && (focusSuggestions?.articles?.length ?? 0) === 0 && suggestedWorks.length === 0 && focusSuggestions?.none_reason"
              class="text-muted-foreground text-xs italic"
              data-testid="research-plan-focus-none"
            >
              {{ focusSuggestions.none_reason }}
            </p>
            <div v-if="focusSuggestedBooks.length > 0" class="flex flex-col gap-1" data-testid="research-plan-focus-books">
              <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">Books</span>
              <ul class="flex flex-col gap-1">
                <li v-for="work in focusSuggestedBooks" :key="'fb-' + work.title" class="flex items-start justify-between gap-2 text-xs">
                  <span class="min-w-0">
                    <span class="italic">{{ work.title }}</span>
                    <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                    <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                  </span>
                  <button
                    type="button"
                    class="border-border hover:bg-muted shrink-0 rounded-full border px-2 py-0.5 text-xs"
                    :aria-label="`Add ${work.title} as a focus work`"
                    :disabled="busy"
                    data-testid="research-plan-focus-add-book"
                    @click="addFocusWorkByTitle(work)"
                  >
                    +
                  </button>
                </li>
              </ul>
            </div>
            <div v-if="focusSuggestedArticles.length > 0" class="flex flex-col gap-1" data-testid="research-plan-focus-articles">
              <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">Articles</span>
              <ul class="flex flex-col gap-1">
                <li v-for="work in focusSuggestedArticles" :key="'fa-' + work.title" class="flex items-start justify-between gap-2 text-xs">
                  <span class="min-w-0">
                    <span class="italic">{{ work.title }}</span>
                    <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                    <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
                  </span>
                  <button
                    type="button"
                    class="border-border hover:bg-muted shrink-0 rounded-full border px-2 py-0.5 text-xs"
                    :aria-label="`Add ${work.title} as a focus work`"
                    :disabled="busy"
                    data-testid="research-plan-focus-add-article"
                    @click="addFocusWorkByTitle(work)"
                  >
                    +
                  </button>
                </li>
              </ul>
            </div>
            <ul v-if="suggestedWorks.length > 0" class="flex flex-wrap gap-1">
              <li v-for="work in suggestedWorks" :key="'sug-' + work.title">
                <button
                  type="button"
                  class="border-border hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                  :title="work.author ? `${work.title} — ${work.author}` : work.title"
                  :disabled="busy"
                  @click="addFocusWorkByTitle(work)"
                >
                  + {{ work.title }}
                </button>
              </li>
            </ul>
          </div>
        </div>
      </PlanSection>

      <PlanSection
        v-if="ideaCount > 0"
        name="ideas"
        title="The ideas"
        note="The terms the argument turns on."
        :count="ideaCount"
        :open="openSection === 'ideas'"
        @open="chooseSection"
      >
        <PlanSkeletonEditor
          :concepts="skeletonConcepts"
          :busy="busy"
          @update="stageConcepts"
        />
      </PlanSection>

      <div class="border-border bg-popover sticky bottom-0 -mx-4 -mb-4 mt-1 flex items-center justify-between gap-2 border-t px-4 py-3">
        <span
          v-if="blocked !== ''"
          class="text-destructive text-xs"
          role="status"
          data-testid="research-plan-questions-blocked"
        >
          {{ blocked }}
        </span>
        <span
          v-else-if="dirty"
          class="text-muted-foreground text-xs italic"
          data-testid="research-plan-unsaved"
        >
          You have unsaved changes.
        </span>
        <span v-else class="text-muted-foreground text-xs" data-testid="research-plan-unchanged">
          No changes yet.
        </span>
        <div class="flex shrink-0 items-center gap-2">
          <Button type="button" variant="ghost" size="sm" :disabled="busy" data-testid="research-plan-discard" @click="askDiscard">
            Discard
          </Button>
          <Button
            type="button"
            size="sm"
            :disabled="busy || !dirty || blocked !== ''"
            data-testid="research-plan-modify-apply"
            @click="apply"
          >
            Save modified plan
          </Button>
        </div>
      </div>
    </div>

    <ConfirmDialog
      :open="confirmDiscard"
      title="Discard your unsaved changes?"
      description="The changes you staged in this panel will be thrown away, and the plan will stay as it is. Nothing has been written yet."
      confirm-label="Discard changes"
      cancel-label="Keep editing"
      destructive
      confirm-testid="research-plan-discard-confirm"
      cancel-testid="research-plan-discard-cancel"
      @update:open="confirmDiscard = $event"
      @confirm="discardChanges"
      @cancel="confirmDiscard = false"
    />

    <ConfirmDialog
      :open="pendingRemoval !== ''"
      title="Remove this work from the plan?"
      :description="`${pendingRemoval} will be taken out of the plan when you press Save modified plan or Start research. The plan's connections are redrawn from the ideas that remain, so an arrow that depended on this one goes with it. Nothing is written until then.`"
      confirm-label="Remove"
      cancel-label="Keep it"
      destructive
      confirm-testid="research-plan-remove-confirm"
      @update:open="pendingRemoval = $event ? pendingRemoval : ''"
      @confirm="confirmRemove"
      @cancel="pendingRemoval = ''"
    />

    <ConfirmDialog
      :open="pendingQuestion !== null"
      title="Remove this question from the plan?"
      :description="`${pendingQuestion?.text || 'This line'} will be taken out of the plan when you press Save modified plan or Start research. The report will no longer answer it. Nothing is written until then.`"
      confirm-label="Remove"
      cancel-label="Keep it"
      destructive
      confirm-testid="research-plan-remove-question-confirm"
      cancel-testid="research-plan-remove-question-cancel"
      @update:open="pendingQuestion = $event ? pendingQuestion : null"
      @confirm="confirmRemoveQuestion"
      @cancel="pendingQuestion = null"
    />
  </ResearchDock>
</template>
