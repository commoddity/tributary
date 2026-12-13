<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Trash2Icon } from '@lucide/vue'

import PlanRelations from '@/components/PlanRelations.vue'
import PlanSection from '@/components/PlanSection.vue'
import PlanSkeletonEditor from '@/components/PlanSkeletonEditor.vue'
import ResearchDock from '@/components/ResearchDock.vue'
import WorksSearchDialog from '@/components/WorksSearchDialog.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { methodLabel } from '@/lib/method-label'
import type { SourceOption, ResearchConcept, ResearchRelation } from '@/lib/research'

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
  /** Results of a source search, supplied by the parent. */
  sourceResults?: SourceOption[]
  suggestions?: PlanWork[]
  sourceSearching?: boolean
  /** sourceTotal is every match excluding the works already on the plan. */
  sourceTotal?: number
  /** sourceMatched counts every match, including works the plan already reads. */
  sourceMatched?: number
  /** open mirrors the panel's state, so the view can disable the composer beside it. */
  open?: boolean
}>(), {
  stagedMethod: '',
  relations: () => [],
  works: () => [],
  busy: false,
  sourceResults: () => [],
  suggestions: () => [],
  sourceSearching: false,
  sourceTotal: 0,
  sourceMatched: 0,
  open: false,
})

const emit = defineEmits<{
  start: []
  /** The staged plan, ready to write. */
  modify: [change: PlanModification]
  /** A source search, when the reader asks for one, for the page they asked for. */
  searchSources: [query: string, page: number]
  /** The method the strip staged, or empty when the reader put it back. */
  'update:stagedMethod': [name: string]
  /** Whether this strip's panel is open, which the view needs to disable the composer. */
  'update:open': [value: boolean]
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

const HELP =
  'Changes here are staged in the browser until you apply them. Modify plan writes them ' +
  'and leaves the plan on screen; Start research writes them and begins reading the corpus.'

/** expanded is the panel's own state. The dock owns the strip's toggle, so this
 * only has to mirror it and tell the view, which disables the composer beside it. */
const expanded = ref(props.open)

watch(
  () => props.open,
  (open) => {
    expanded.value = open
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

/** closePanel is the dock's request to shut: closing an unapplied plan loses nothing
 * that was written, but the staged edits go, so the reader is told rather than asked. */
function closePanel() {
  setOpen(false)
}

/** openSection keeps one block open at a time: the panel is a list a reader scans,
 * and four expanded forms at once is the wall it was. Every block starts shut. */
type SectionName = 'questions' | 'works' | 'ideas' | 'connections'
const openSection = ref<SectionName | ''>('')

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
const addedSources = ref<string[]>([])
const removedStaged = ref<string[]>([])
const worksDialogOpen = ref(false)

/** stagedTexts holds a rewritten line keyed by sub-question id, so a sibling
 * keeps the text it had rather than being resent from a stale copy. */
const stagedTexts = ref<Record<string, string>>({})

/** stagedSkeleton is the whole concepts-and-relations set the reader shaped, or
 * null when they have not touched it. Kept whole rather than as a diff: the
 * validator's rules are about the set, not about which row moved. */
const stagedSkeleton = ref<{ concepts: ResearchConcept[]; relations: ResearchRelation[] } | null>(null)

const skeletonConcepts = computed<ResearchConcept[]>(() => stagedSkeleton.value?.concepts ?? props.concepts)
const skeletonRelations = computed<ResearchRelation[]>(
  () => stagedSkeleton.value?.relations ?? props.relations ?? [],
)

function stageConcepts(skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] }) {
  stagedSkeleton.value = skeleton
}

function stageRelations(relations: ResearchRelation[]) {
  stagedSkeleton.value = { concepts: skeletonConcepts.value, relations }
}

const planFingerprint = computed(() =>
  JSON.stringify([props.method, props.works ?? [], props.subQuestions ?? [], props.concepts ?? []]),
)

watch(planFingerprint, () => {
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
  stagedSkeleton.value = null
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

const skeletonChanged = computed(() => {
  if (stagedSkeleton.value === null) return false
  return JSON.stringify(stagedSkeleton.value.concepts) !== JSON.stringify(props.concepts)
    || JSON.stringify(stagedSkeleton.value.relations) !== JSON.stringify(props.relations ?? [])
})

const dirty = computed(
  () =>
    stagedMethodChange.value !== '' ||
    addedSources.value.length > 0 ||
    removedStaged.value.length > 0 ||
    instruction.value.trim() !== '' ||
    rewrittenLines.value.length > 0 ||
    skeletonChanged.value,
)

/** heldWorks are the works the library holds, with the ones staged for removal dropped. */
const heldWorks = computed(() =>
  (props.works ?? []).filter(
    (work) => work.in_corpus && !removedStaged.value.includes(work.title),
  ),
)

/** planWorks are the works the plan came with: the ones a reader may now take back. */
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

/** arrowCount is the arrows the block actually lists: an arrow whose endpoint is gone is
 * dropped by the list, so counting it here would overstate the block. */
const arrowCount = computed(() => {
  const known = new Set(skeletonConcepts.value.map((concept) => concept.id ?? ''))
  return skeletonRelations.value.filter((rel) => known.has(rel.from) && known.has(rel.to)).length
})

/** suggestedWorks are preview hits the plan does not already read. */
const suggestedWorks = computed(() => {
  const already = new Set(
    [...heldWorks.value.map((work) => work.title), ...addedSources.value].map((title) => title.toLowerCase()),
  )
  return (props.suggestions ?? []).filter(
    (work) => work.in_corpus && !already.has(work.title.trim().toLowerCase()),
  )
})

function addSuggested(work: PlanWork) {
  stageAddition(work.title)
}

/** selectableResults are what the parent returned. The server already excludes the
 * works the plan reads, so the page and its totals describe the same list. */
const selectableResults = computed(() => props.sourceResults ?? [])

function stageAddition(title: string) {
  const trimmed = title.trim()
  if (trimmed === '') return
  if (!addedSources.value.some((t) => t.toLowerCase() === trimmed.toLowerCase())) {
    addedSources.value.push(trimmed)
  }
  worksDialogOpen.value = false
}

function addSource(option: SourceOption) {
  stageAddition(option.title)
}

function undoAddition(title: string) {
  addedSources.value = addedSources.value.filter((t) => t !== title)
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
}

/** line is the strip's one-line hint: the method, how many works, and whether edits are pending. */
const line = computed(() => {
  const parts: string[] = [methodLabel(props.method)]
  const held = heldWorks.value.length + addedSources.value.length
  if (held > 0) {
    parts.push(`${held} source${held === 1 ? '' : 's'}`)
  }
  if (dirty.value) {
    parts.push('unsaved changes')
  }
  return parts.join(' · ')
})

/** modification is what both exits emit. One builder, because a staged field added
 * to one emit site and not the other silently drops the reader's edit. */
function modification(thenApprove = false): PlanModification {
  return {
    method: stagedMethodChange.value,
    addedSources: [...addedSources.value],
    removedSources: [...removedStaged.value],
    instruction: instruction.value.trim(),
    subQuestions: (props.subQuestions ?? []).map((line) => ({ ...line, text: textOf(line) })),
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
  expanded.value = false
  confirmStart.value = false
}

function confirmStartAndStart() {
  collapseForStart()
  emit('modify', modification(true))
}

function confirmStartDiscarding() {
  collapseForStart()
  emit('update:stagedMethod', '')
  addedSources.value = []
  removedStaged.value = []
  instruction.value = ''
  stagedTexts.value = {}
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
    keep-mounted
    @update:open="setOpen"
    @close="closePanel"
  >
    <template #actions>
      <span v-if="dirty" class="text-muted-foreground text-xs italic" data-testid="research-plan-dirty">
        unsaved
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
      <!-- Start is disabled, not merely dimmed, while something else is running: a
           control that only looks disabled fires when the reader reaches it. -->
      <Button
        type="button"
        size="sm"
        :disabled="busy"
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

    <div class="flex flex-col gap-3 p-4">
      <!-- The prose box is first because it is the whole plan in one sentence: a
           reader who knows what is wrong says so, rather than hunting for the field
           that says it. -->
      <div class="flex flex-col gap-1">
        <label class="font-display text-xs tracking-[0.14em] uppercase" for="research-change">
          What should change?
        </label>
        <p class="text-muted-foreground text-xs">
          Say it in your own words and the model rewrites the plan to match. This is the plainest way
          to change a plan; the sections below let you correct one part without rewriting the rest.
        </p>
        <textarea
          id="research-change"
          v-model="instruction"
          data-testid="research-plan-instruction"
          rows="2"
          class="border-input focus-visible:border-ring mt-1 w-full resize-y rounded-md border bg-transparent px-3 py-2 text-sm"
          placeholder="Drop the third question and ask about the chapter instead."
        />
        <span class="text-muted-foreground text-xs" data-testid="research-plan-method-summary">
          {{ methodLabel(stagedMethod) }} — chosen in research setup above the prompt.
        </span>
      </div>

      <PlanSection
        name="questions"
        title="The questions"
        note="The lines the research will read for."
        :count="(subQuestions ?? []).length"
        :open="openSection === 'questions'"
        @open="chooseSection"
      >
        <div v-if="(subQuestions ?? []).length > 0" class="flex flex-col gap-1.5" data-testid="research-plan-subquestions">
          <p class="text-muted-foreground text-xs">
            Rewrite a line and only that line's searches are redrawn. Reordering or adding a line
            is the box above.
          </p>
          <div
            v-for="(sub, index) in subQuestions"
            :key="sub.id"
            class="flex items-start gap-1.5"
          >
            <span class="text-muted-foreground w-4 shrink-0 pt-1.5 text-xs">{{ index + 1 }}.</span>
            <textarea
              :value="textOf(sub)"
              :aria-label="`Question ${index + 1}`"
              :data-testid="`research-plan-subquestion-${sub.id}`"
              :disabled="busy"
              rows="1"
              class="border-input focus-visible:border-ring field-sizing-content min-h-8 w-full resize-y rounded-md border bg-transparent px-2 py-1.5 text-sm"
              @input="stageText(sub.id, ($event.target as HTMLTextAreaElement).value)"
            />
          </div>
        </div>
        <p v-else class="text-muted-foreground text-xs italic" data-testid="research-plan-subquestions-empty">
          This plan has no questions yet. Use the box above to ask for them.
        </p>
      </PlanSection>

      <PlanSection
        name="works"
        title="Focus works"
        note="What the research reads."
        :count="heldWorks.length + addedSources.length"
        :open="openSection === 'works'"
        @open="chooseSection"
      >
        <div class="flex flex-col gap-2" data-testid="research-plan-sources">
          <p class="text-muted-foreground text-xs">
            These works are read as well as the corpus, so the report may also cite what else it
            finds.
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
            below to add a work it does have, or import the missing one first.
          </p>

          <div class="flex flex-col gap-1.5" data-testid="research-plan-source-list">
            <div class="flex items-center gap-2">
              <span class="text-muted-foreground shrink-0 text-[0.65rem] tracking-[0.12em] uppercase">
                From the plan
              </span>
              <span class="border-border flex-1 border-t" />
            </div>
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
              The plan names no works. The search ranges over the whole library.
            </p>
          </div>

          <div v-if="suggestedWorks.length > 0" class="flex flex-col gap-1.5" data-testid="research-plan-suggestions">
            <div class="flex items-center gap-2">
              <span class="text-muted-foreground shrink-0 text-[0.65rem] tracking-[0.12em] uppercase">
                Add focus works
              </span>
              <span class="border-border flex-1 border-t" />
            </div>
            <p class="text-muted-foreground text-xs">Found in this library for this plan.</p>
            <ul class="flex flex-wrap gap-1">
              <li v-for="work in suggestedWorks" :key="'sug-' + work.title">
                <button
                  type="button"
                  class="border-border hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                  :title="work.author ? `${work.title} — ${work.author}` : work.title"
                  :disabled="busy"
                  @click="addSuggested(work)"
                >
                  + {{ work.title }}
                </button>
              </li>
            </ul>
          </div>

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

          <div class="flex flex-col gap-1.5">
            <div class="flex items-center gap-2">
              <span class="text-muted-foreground shrink-0 text-[0.65rem] tracking-[0.12em] uppercase">
                Search the library
              </span>
              <span class="border-border flex-1 border-t" />
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="self-start"
              :disabled="busy"
              data-testid="research-plan-choose-works"
              @click="worksDialogOpen = true"
            >
              Search works
            </Button>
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
          :relations="skeletonRelations"
          :busy="busy"
          @update="stageConcepts"
        />
      </PlanSection>

      <PlanSection
        v-if="arrowCount > 0"
        name="connections"
        title="How they connect"
        note="The arrows between the ideas, and what each one claims."
        :count="arrowCount"
        :open="openSection === 'connections'"
        @open="chooseSection"
      >
        <PlanRelations
          :concepts="skeletonConcepts"
          :relations="skeletonRelations"
          :busy="busy"
          @update="stageRelations"
        />
      </PlanSection>
    </div>

    <Dialog :open="pendingRemoval !== ''" @update:open="pendingRemoval = ''">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Remove this work from the plan?</DialogTitle>
          <DialogDescription>
            <span class="font-medium italic">{{ pendingRemoval }}</span> will be taken out of the
            plan, along with any arrows that point at it, when you press Modify plan or Start
            research. Nothing is written until then.
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button type="button" variant="ghost" @click="pendingRemoval = ''">Keep it</Button>
          <Button type="button" variant="destructive" data-testid="research-plan-remove-confirm" @click="confirmRemove">
            Remove
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- The same picker the setup panel uses, so a work is searched for one way in
         both places rather than two lists that drift apart. The media-type filter is
         hidden here: the plan's scope is already fixed, so pills would offer a choice
         the harvest cannot honour. -->
    <WorksSearchDialog
      v-model:open="worksDialogOpen"
      :kinds="[]"
      :selected-kinds="[]"
      :works="heldWorks.map((work) => work.title)"
      :source-results="selectableResults"
      :searching="sourceSearching"
      :source-total="sourceTotal"
      :source-matched="sourceMatched"
      label="Focus works"
      :filterable="false"
      @add-work="addSource"
      @remove-work="askRemove"
      @search="(query, page) => emit('searchSources', query, page)"
    />
  </ResearchDock>
</template>
