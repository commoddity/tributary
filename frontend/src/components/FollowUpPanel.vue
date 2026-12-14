<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import ResearchDock from '@/components/ResearchDock.vue'
import type { CitationPayload } from '@/lib/api'
import type { SourceOption } from '@/lib/research'
import { citedWorks, comparisonHint } from '@/components/follow-up'
import { Switch } from '@/components/ui/switch'
import { methodLabel } from '@/lib/method-label'
const props = defineProps<{
  /** The report's still-open questions, offered as one-tap aims. */
  openQuestions: string[]
  /** Every citation in the thread; the compare section offers the report's works. */
  citations: CitationPayload[]
  method: string
  /** Works already added to this follow-up, by title. */
  focusWorks: string[]
  /** Title-search results for the work picker. */
  sourceResults?: SourceOption[]
  focusOnly?: boolean
  compareIds?: { leftId: string; rightId: string }
  busy?: boolean
  aimLimit?: number
  /** open mirrors the panel's state, so the view can disable the composer beside it. */
  open?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'add-work', title: string): void
  (e: 'remove-work', title: string): void
  (e: 'search-works', query: string): void
  /** Ticked aims changed, so the view can append them to the question. */
  (e: 'update:aims', value: string[]): void
  (e: 'update:compare', value: { leftId: string; rightId: string }): void
  (e: 'update:focus-only', value: boolean): void
}>()

const expanded = ref(props.open)
const aims = ref<string[]>([])

watch(
  () => props.open,
  (open) => {
    expanded.value = open
  },
)

const HELP =
  'A continuation lands in this thread with no plan review. Pick the gaps the next answer '
  + 'should close, name a work to read, or set two cited works beside each other.'

function setOpen(value: boolean) {
  expanded.value = value
  emit('update:open', value)
}

const compareLeft = computed(() => props.compareIds?.leftId ?? '')
const compareRight = computed(() => props.compareIds?.rightId ?? '')

function setCompare(leftId: string, rightId: string) {
  emit('update:compare', { leftId, rightId })
}

/** aimCap is the cap for the selected action. */
const aimCap = computed(() => props.aimLimit ?? 3)

/** addAim ticks a still-open question, or removes it when already ticked. */
function addAim(question: string) {
  if (aims.value.includes(question)) {
    removeAim(question)
    return
  }
  if (aims.value.length >= aimCap.value) {
    return
  }
  aims.value = [...aims.value, question]
  emit('update:aims', aims.value)
}

function removeAim(question: string) {
  aims.value = aims.value.filter((q) => q !== question)
  emit('update:aims', aims.value)
}

const aimsLeft = computed(() => props.openQuestions.filter((q) => !aims.value.includes(q)))

/** reportedWorks is the report's cited works, deduplicated, for the compare pickers. */
const reportedWorks = computed(() => citedWorks(props.citations))

const leftOptions = computed(() =>
  reportedWorks.value.filter((work) => String(work.documentId) !== compareRight.value),
)
const rightOptions = computed(() =>
  reportedWorks.value.filter((work) => String(work.documentId) !== compareLeft.value),
)

/** titleOf is the work a picker's value names, or empty. */
function titleOf(documentId: string): string {
  return reportedWorks.value.find((work) => String(work.documentId) === documentId)?.title ?? ''
}

/** comparePicked is the two works set side by side, in the order they were chosen. */
const comparePicked = computed(() => [titleOf(compareLeft.value), titleOf(compareRight.value)].filter((t) => t !== ''))

/** line is what the strip says the turn currently holds. */
const line = computed(() => {
  const parts: string[] = []
  if (aims.value.length > 0) parts.push(`${aims.value.length} aim${aims.value.length === 1 ? '' : 's'}`)
  if (props.focusWorks.length > 0) parts.push(`${props.focusWorks.length} work${props.focusWorks.length === 1 ? '' : 's'} added`)
  if (comparePicked.value.length > 0) parts.push(`${comparePicked.value.length} to compare`)
  return parts.length > 0 ? parts.join(' · ') : 'Answer from this report, or research further'
})

function setFocusOnly(value: boolean) {
  emit('update:focus-only', value)
}

/** clearCompare empties both pickers, so the next turn is not a comparison. */
function clearCompare() {
  setCompare('', '')
}

/** compareHint is the one line saying what the turn will compare, when both are set. */
const compareHint = computed(() => comparisonHint(titleOf(compareLeft.value), titleOf(compareRight.value)))

watch(reportedWorks, (works) => {
  const known = new Set(works.map((work) => String(work.documentId)))
  const leftStale = compareLeft.value !== '' && !known.has(compareLeft.value)
  const rightStale = compareRight.value !== '' && !known.has(compareRight.value)
  if (leftStale || rightStale) {
    setCompare(leftStale ? '' : compareLeft.value, rightStale ? '' : compareRight.value)
  }
})
</script>

<template>
  <ResearchDock
    :open="expanded"
    testid="follow-up-panel"
    title="Continue report"
    :line="line"
    :busy="busy"
    :help="HELP"
    keep-mounted
    @update:open="setOpen"
    @close="setOpen(false)"
  >
    <div id="follow-up-panel-body" class="flex flex-col gap-4 px-3 pt-1 pb-3">
              <p class="text-muted-foreground text-xs">
                This answer lands as a continuation in this thread, with no plan review.
              </p>

              <!-- Still open: added with the same chip control the work picker uses, not
                   checkboxes. A list of gaps under a report is something a reader builds
                   up, so it reads as "add this aim" rather than "tick every row". -->
              <div v-if="openQuestions.length > 0" class="flex flex-col gap-1">
                <p class="text-xs font-medium">Still open in the report</p>
                <div v-if="aims.length > 0" class="flex flex-wrap gap-1" data-testid="follow-up-aims">
                  <span
                    v-for="aim in aims"
                    :key="aim"
                    class="border-border bg-background flex max-w-full items-start gap-1 rounded-full border px-2 py-0.5 text-xs"
                    data-testid="follow-up-aim"
                  >
                    <span class="line-clamp-1">{{ aim }}</span>
                    <button type="button" :aria-label="`Remove aim: ${aim}`" @click="removeAim(aim)">×</button>
                  </span>
                </div>
                <div v-if="aimsLeft.length > 0" class="flex flex-wrap gap-1">
                  <button
                    v-for="gap in aimsLeft"
                    :key="gap"
                    type="button"
                    class="hover:bg-muted max-w-full truncate rounded-full border px-2 py-0.5 text-left text-xs disabled:cursor-not-allowed disabled:opacity-40"
                    :disabled="busy || aims.length >= aimCap"
                    data-testid="follow-up-gap-add"
                    @click="addAim(gap)"
                  >
                    + {{ gap }}
                  </button>
                </div>
                <p class="text-muted-foreground text-xs">
                  Answering from the report takes up to {{ aimCap }} aims. Choosing more is a new
                  research question, so choose Research further.
                </p>
              </div>

              <!-- Compare: pick two works the report cited and the next research turn sets
                   them beside each other. Two dropdowns, not a list of chips: a report can
                   cite twenty-five works, the comparison takes two, and the second picker
                   never offers what the first one chose. Choosing both is a parameter of the
                   turn the composer sends, not an action that starts one. -->
              <div v-if="reportedWorks.length >= 2" class="flex flex-col gap-2" data-testid="follow-up-compare">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-xs font-medium">Compare cited works</p>
                  <button
                    v-if="compareLeft !== '' || compareRight !== ''"
                    type="button"
                    class="text-muted-foreground hover:text-foreground text-xs underline"
                    :disabled="busy"
                    data-testid="follow-up-compare-clear"
                    @click="clearCompare"
                  >
                    Clear
                  </button>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <select
                    class="min-w-40 flex-1 rounded border bg-transparent px-2 py-1 text-sm"
                    :value="compareLeft"
                    :disabled="busy"
                    aria-label="First work to compare"
                    data-testid="follow-up-compare-left"
                    @change="setCompare(($event.target as HTMLSelectElement).value, compareRight)"
                  >
                    <option value="">Choose a work…</option>
                    <option v-for="work in leftOptions" :key="work.documentId" :value="String(work.documentId)">
                      [{{ work.firstN }}] {{ work.title }}
                    </option>
                  </select>
                  <span aria-hidden="true" class="text-muted-foreground text-xs">against</span>
                  <select
                    class="min-w-40 flex-1 rounded border bg-transparent px-2 py-1 text-sm"
                    :value="compareRight"
                    :disabled="busy"
                    aria-label="Second work to compare"
                    data-testid="follow-up-compare-right"
                    @change="setCompare(compareLeft, ($event.target as HTMLSelectElement).value)"
                  >
                    <option value="">Choose a work…</option>
                    <option v-for="work in rightOptions" :key="work.documentId" :value="String(work.documentId)">
                      [{{ work.firstN }}] {{ work.title }}
                    </option>
                  </select>
                </div>
                <!-- One line, only when both are set: it says what the turn will ask, which
                     is the only confirmation the reader needs now that nothing is pressed. -->
                <p
                  v-if="compareHint !== ''"
                  class="text-muted-foreground text-xs"
                  data-testid="follow-up-compare-hint"
                >
                  {{ compareHint }}
                </p>
              </div>

              <div class="flex flex-col gap-1">
                <span class="text-muted-foreground text-xs" data-testid="follow-up-method">
                  {{ methodLabel(method) }} — chosen in research setup above the prompt.
                </span>
              </div>

              <div class="flex flex-col gap-1">
                <input
                  type="search"
                  placeholder="Add a work to read"
                  class="min-w-40 flex-1 rounded border bg-transparent px-2 py-1 text-sm"
                  :disabled="busy"
                  @input="emit('search-works', ($event.target as HTMLInputElement).value)"
                />
                <div v-if="(sourceResults ?? []).length > 0" class="flex flex-wrap gap-1">
                  <button
                    v-for="work in sourceResults ?? []"
                    :key="work.id"
                    type="button"
                    class="hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                    @click="emit('add-work', work.title)"
                  >
                    + {{ work.title }}
                  </button>
                </div>
                <div v-if="focusWorks.length > 0" class="flex flex-wrap gap-1">
                  <span
                    v-for="work in focusWorks"
                    :key="work"
                    class="border-border bg-muted/40 flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs"
                  >
                    {{ work }}
                    <button type="button" :aria-label="`Remove ${work}`" @click="emit('remove-work', work)">×</button>
                  </span>
                </div>
                <!-- The scope switch: on, only the listed works are searched; off, they are
                     read as well as the corpus. A switch rather than a checkbox because the
                     setting is live: it decides what the next request does, and there is no
                     save beside it. -->
                <div class="mt-1 flex items-center gap-2">
                  <Switch
                    id="follow-up-focus-only"
                    aria-label="Only focus on these works"
                    :model-value="focusOnly ?? false"
                    :disabled="busy"
                    data-testid="follow-up-focus-only"
                    @update:model-value="setFocusOnly"
                  />
                  <label for="follow-up-focus-only" class="text-xs">Only focus on these works</label>
                </div>
              </div>
            </div>
  </ResearchDock>
</template>
