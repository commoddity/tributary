<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { Trash2Icon } from '@lucide/vue'

import ResearchDock from '@/components/ResearchDock.vue'
import ResearchReportGaps from '@/components/ResearchReportGaps.vue'
import { Switch } from '@/components/ui/switch'
import type { CitationPayload } from '@/lib/api'
import { continueReportConfig } from '@/lib/continue-modal-config'
import { aimKind, FOLLOW_UP_AIMS_MAX, type ContinueTarget } from '@/lib/follow-up-aims'
import type { ReportContradiction, ReportSection } from '@/lib/report-view'

const props = withDefaults(
  defineProps<{
    /** contradictions are the newest report's disagreements, offered as one-tap aims. */
    contradictions: ReportContradiction[]
    /** openQuestions are the report's still-open questions, offered as one-tap aims. */
    openQuestions: string[]
    /** method keys the panel's copy and controls off the report's method. */
    method?: string
    /** sections let a timeline name each side of a disagreement by its period. */
    sections?: ReportSection[]
    /** editedQuestions maps an original open question to the reader's rewrite. */
    editedQuestions?: Record<string, string>
    /** dismissedQuestions lists the questions removed from future work. */
    dismissedQuestions?: string[]
    /** aims is the shared staged follow-up aims, lifted to the view from the report cards. */
    aims?: string[]
    /** citations are the newest report's citations, so claim markers resolve. */
    citations: CitationPayload[]
    /** Works already added to this follow-up, by title. */
    focusWorks: string[]
    focusOnly?: boolean
    busy?: boolean
    /** open mirrors the panel's state, so the view can disable the composer beside it. */
    open?: boolean
    /** disabled locks the strip shut with a tooltip when in clarify mode. */
    disabled?: boolean
    /** disabledTip explains why the strip is disabled. */
    disabledTip?: string
    /** reserveRight is the right sidebar width the floating panel must stay left of. */
    reserveRight?: number
    continueTarget?: ContinueTarget | null
  }>(),
  {
    method: undefined,
    sections: () => [],
    aims: undefined,
    focusOnly: false,
    busy: false,
    open: false,
    disabled: false,
    disabledTip: '',
    reserveRight: 0,
    continueTarget: null,
  },
)

const config = computed(() => continueReportConfig(props.method))

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'remove-work', title: string): void
  (e: 'update:aims', value: string[]): void
  (e: 'update:focus-only', value: boolean): void
  (e: 'open-citation', citation: CitationPayload): void
  /** The view opens the right sidebar's Browse/Search tab to pick focus works. */
  (e: 'browse-works'): void
  /** Save and close closes the panel, keeping the staged aims and focus works. */
  (e: 'save-close'): void
  (e: 'edit-question', from: string, to: string): void
  (e: 'dismiss-question', question: string): void
}>()

const expanded = ref(props.open)
const localAims = ref<string[]>([])
const focusBlock = ref<HTMLElement | null>(null)

/** scrollToNewestFocusWork keeps the work just added from the right panel in view:
 * the list can sit below the fold of the modal, so the reader would otherwise add
 * a work and see nothing change. */
watch(
  () => props.focusWorks.length,
  (next, previous) => {
    if (next <= (previous ?? 0)) return
    void nextTick(() => {
      const block = focusBlock.value
      if (!block) return
      const items = block.querySelectorAll('[data-testid="follow-up-focus-work"]')
      const newest = items[items.length - 1] as HTMLElement | undefined
      const target = newest ?? block
      target.scrollIntoView?.({ block: 'nearest', behavior: 'smooth' })
    })
  },
)

/** aims is the shared staged aims list when the view provides one, else local. */
const aims = computed(() => props.aims ?? localAims.value)

function setAims(next: string[]) {
  localAims.value = next
  emit('update:aims', next)
}

watch(
  () => props.open,
  (open) => {
    expanded.value = open
  },
)

const HELP =
  'A continuation lands in this thread with no plan review. Pick the gaps the next answer '
  + 'should close, or add works from the right panel to read.'

function setOpen(value: boolean) {
  expanded.value = value
  emit('update:open', value)
}

const AIMS_MAX = FOLLOW_UP_AIMS_MAX

/** toggleAim ticks a gap, or removes it when already ticked. */
function toggleAim(aim: string) {
  if (aims.value.includes(aim)) {
    setAims(aims.value.filter((item) => item !== aim))
    return
  }
  if (aims.value.length >= AIMS_MAX) {
    return
  }
  setAims([...aims.value, aim])
}

const gapCount = computed(() => props.contradictions.length + props.openQuestions.length)

const gapCounts = computed(() => {
  const parts: string[] = []
  if (props.contradictions.length > 0) {
    parts.push(`${props.contradictions.length} disagreement${props.contradictions.length === 1 ? '' : 's'}`)
  }
  if (props.openQuestions.length > 0) {
    parts.push(`${props.openQuestions.length} still open`)
  }
  return parts.join(' · ')
})

const stagedDisagreementCount = computed(
  () => aims.value.filter((aim) => aimKind(aim) === 'disagreement').length,
)
const stagedQuestionCount = computed(
  () => aims.value.filter((aim) => aimKind(aim) === 'open_question').length,
)

const stagedChip = computed(() => {
  const parts: string[] = []
  if (props.focusWorks.length > 0) {
    parts.push(`${props.focusWorks.length} work${props.focusWorks.length === 1 ? '' : 's'} added`)
  }
  if (stagedDisagreementCount.value > 0) {
    parts.push(
      `${stagedDisagreementCount.value} disagreement${stagedDisagreementCount.value === 1 ? '' : 's'} selected`,
    )
  }
  if (stagedQuestionCount.value > 0) {
    parts.push(
      `${stagedQuestionCount.value} open question${stagedQuestionCount.value === 1 ? '' : 's'} selected`,
    )
  }
  return parts.join(' · ')
})

const line = computed(() =>
  stagedChip.value === '' ? 'Answer from this report, or research further' : '',
)

const stagedSummary = computed(() =>
  stagedChip.value === '' ? '' : `${stagedChip.value} for the next research turn`,
)

function continueQuestionNeedle(question: string): string {
  return props.editedQuestions?.[question] ?? question
}

watch(
  () => [props.open, props.continueTarget] as const,
  async ([open, target]) => {
    if (!open || target === null || target === undefined) return
    await nextTick()
    const root = document.querySelector('[data-testid="follow-up-panel"]')
    if (!(root instanceof HTMLElement)) return
    const selector =
      target.kind === 'disagreement'
        ? `[data-continue-target="disagreement"][data-continue-aim="${CSS.escape(target.aim)}"]`
        : `[data-continue-target="question"][data-continue-question="${CSS.escape(continueQuestionNeedle(target.question))}"]`
    const match = root.querySelector(selector)
    if (match instanceof HTMLElement && typeof match.scrollIntoView === 'function') {
      match.scrollIntoView({ block: 'nearest' })
    }
  },
)

function setFocusOnly(value: boolean) {
  emit('update:focus-only', value)
}
</script>

<template>
  <ResearchDock
    :open="expanded"
    testid="follow-up-panel"
    title="Continue report"
    :line="line"
    :busy="busy"
    :disabled="disabled"
    :disabled-tip="disabledTip"
    :help="HELP"
    :reserve-right="reserveRight"
    keep-mounted
    @update:open="setOpen"
    @close="setOpen(false)"
  >
    <template v-if="gapCount > 0 || stagedChip !== ''" #label>
      <span
        v-if="gapCount > 0"
        class="rounded-full border border-sky-300/70 bg-sky-100 px-2 py-0.5 text-[10px] font-medium text-sky-900 dark:border-sky-800/60 dark:bg-sky-900/50 dark:text-sky-100"
        data-testid="follow-up-gap-counts"
      >{{ gapCounts }}</span>
      <span
        v-if="stagedChip !== ''"
        class="ml-1 rounded-full border border-emerald-500 bg-emerald-100 px-2.5 py-1 text-xs font-medium text-emerald-900 dark:border-emerald-400 dark:bg-emerald-900/60 dark:text-emerald-50"
        data-testid="follow-up-staged-chip"
      >{{ stagedChip }}</span>
    </template>
    <template v-if="stagedSummary !== ''" #summary>
      <span
        class="pointer-events-none block text-sm font-medium leading-snug text-emerald-800 dark:text-emerald-200"
        data-testid="follow-up-staged-summary"
      >{{ stagedSummary }}</span>
    </template>
    <div id="follow-up-panel-body" class="flex flex-col gap-4 px-3 pt-1 pb-3">
      <p class="text-muted-foreground text-xs">
        This answer lands as a continuation in this thread, with no plan review.
      </p>

      <ResearchReportGaps
        :contradictions="contradictions"
        :questions="openQuestions"
        :citations="citations"
        :method="method"
        :sections="sections"
        :staged-aims="aims"
        :aim-limit="AIMS_MAX"
        :edited-questions="editedQuestions"
        :dismissed-questions="dismissedQuestions"
        @toggle-aim="toggleAim"
        @edit-question="(from, to) => emit('edit-question', from, to)"
        @dismiss-question="(question) => emit('dismiss-question', question)"
        @open="(citation) => emit('open-citation', citation)"
      />

      <div v-if="config.showFocusWorks" class="flex flex-col gap-2">
        <div
          v-if="focusWorks.length > 0"
          ref="focusBlock"
          class="flex flex-col overflow-hidden rounded-md border border-emerald-300/70 bg-emerald-50/50 text-emerald-950 dark:border-emerald-700/60 dark:bg-emerald-950/30 dark:text-emerald-100"
          data-testid="follow-up-focus-works"
        >
          <div class="border-border bg-muted/30 flex flex-col gap-1 border-b px-2 py-1.5">
            <div class="flex items-center gap-2">
              <Switch
                id="follow-up-focus-only"
                aria-label="Only focus on these works"
                :model-value="focusOnly"
                :disabled="busy"
                data-testid="follow-up-focus-only"
                @update:model-value="setFocusOnly"
              />
              <label for="follow-up-focus-only" class="text-xs font-medium">Only focus on these works</label>
            </div>
            <p class="text-muted-foreground text-xs">
              {{
                focusOnly
                  ? 'Searches these works and nothing else. Note that a question they do not answer will go unanswered.'
                  : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.'
              }}
            </p>
          </div>
          <ul class="flex flex-col gap-1.5 p-2 text-sm" data-testid="follow-up-focus-works-list">
            <li
              v-for="title in focusWorks"
              :key="title"
              class="flex items-center justify-between gap-2"
              data-testid="follow-up-focus-work"
            >
              <span class="min-w-0">
                <span class="font-medium italic">{{ title }}</span>
                <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
              </span>
              <button
                type="button"
                class="text-emerald-800/80 hover:text-red-600 shrink-0 disabled:pointer-events-none disabled:opacity-50 dark:text-emerald-200/80 dark:hover:text-red-400"
                :disabled="busy"
                :aria-label="`Remove ${title}`"
                data-testid="follow-up-focus-remove"
                @click="emit('remove-work', title)"
              >
                <Trash2Icon aria-hidden="true" class="size-3.5" />
              </button>
            </li>
          </ul>
        </div>

      </div>
    </div>
    <template #footer>
      <div class="flex flex-col gap-2 px-3 py-2">
        <button
          v-if="config.showFocusWorks"
          type="button"
          class="inline-flex h-8 w-full items-center justify-center rounded-md border border-blue-300/70 bg-blue-50 px-3 text-xs font-medium text-blue-700 transition-colors hover:bg-blue-100 disabled:pointer-events-none disabled:opacity-50 dark:border-blue-400/40 dark:bg-blue-500/15 dark:text-blue-300 dark:hover:bg-blue-500/25"
          :disabled="busy"
          data-testid="follow-up-browse-works"
          @click="emit('browse-works')"
        >
          Search for more focus works
        </button>
        <button
          type="button"
          class="border-border hover:bg-muted inline-flex h-8 w-full items-center justify-center rounded-md border px-3 text-xs font-medium transition-colors disabled:pointer-events-none disabled:opacity-50"
          :disabled="busy"
          data-testid="follow-up-save-close"
          @click="emit('save-close')"
        >
          Save and close
        </button>
      </div>
    </template>
  </ResearchDock>
</template>
