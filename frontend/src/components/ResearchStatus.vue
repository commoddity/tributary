<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Shimmer } from '@/components/ai-elements/shimmer'
import {
  researchDetail,
  researchLabel,
  type ResearchPlanShape,
  type ResearchProgressFacts,
} from '@/lib/research-narration'
import { flavourKey, flavourLines } from '@/lib/research-flavour'
import SwapLine from '@/components/SwapLine.vue'

const props = defineProps<{
  state: string
  /** Sub-questions finished so far, and how many there are in total. */
  finished?: number
  total?: number
  /** The sub-question being worked on now, when the stream named one. */
  current?: string
  /** questions are the plan's lines, in order, so a node can say what it stands for. */
  questions?: string[]
  /** revision is which write of the report is running, so a rewrite says so. */
  revision?: number
  /** The reason a job stopped, when it did. */
  error?: string
  /** The plan the job is following, mined for concepts, relations, and question text. */
  plan?: ResearchPlanShape | null
  /** Structured details from the latest streamed progress event. */
  facts?: ResearchProgressFacts | null
}>()

/** rev is the revision being worked on, defaulting to the first draft. */
const rev = computed(() => Math.max(props.revision ?? 1, 1))

const input = computed(() => ({
  state: props.state,
  finished: props.finished ?? 0,
  total: props.total ?? 0,
  current: props.current ?? '',
  questions: props.questions ?? [],
  plan: props.plan,
  facts: props.facts,
  revision: rev.value,
}))

const label = computed(() => {
  switch (props.state) {
    case 'planning':
      return researchLabel(input.value) || 'Working out how to answer this…'
    case 'awaiting_review':
      return 'The plan is ready to read.'
    case 'harvesting':
      return researchLabel(input.value) || 'Reading the corpus…'
    case 'writing':
      return researchLabel(input.value) || 'Writing the report from what it read…'
    case 'reviewing':
      return researchLabel(input.value) || `Checking version ${rev.value} of the report…`
    case 'switching':
      return researchLabel(input.value) || 'Reworking the plan for the new method…'
    case 'editing':
      return researchLabel(input.value) || 'Applying your change to the plan…'
    case 'done':
      return 'Done.'
    case 'failed':
      return props.error !== '' && props.error !== undefined
        ? props.error
        : 'The research stopped before it finished. Trying again is the first thing to do.'
    case 'cancelled':
      return 'Cancelled.'
    default:
      return props.state
  }
})

const failed = computed(() => props.state === 'failed' || props.state === 'cancelled')
const running = computed(
  () =>
    props.state === 'planning' ||
    props.state === 'harvesting' ||
    props.state === 'writing' ||
    props.state === 'reviewing' ||
    props.state === 'switching' ||
    props.state === 'editing',
)

const steps = computed(() => {
  if (failed.value) {
    return 0
  }
  return Math.max(0, props.total ?? 0)
})
const done = computed(() => Math.min(props.finished ?? 0, steps.value))

const indeterminate = computed(() => steps.value === 0)

/** showBar is true whenever work is happening or has been counted, and never failed. */
const showBar = computed(() => running.value || steps.value > 0)

/** questionFor is what a node stands for. The plan's own line where the service has it,
 * because "question 4" tells a reader nothing about what is being read. */
function questionFor(step: number): string {
  const line = props.questions?.[step - 1]
  if (line !== undefined && line.trim() !== '') {
    return line.trim()
  }
  return `Question ${step} of ${steps.value}`
}

/** detail is the second line: the live thing being done (query, passages, works), or what
 * the stage is doing when no single action names it. */
const detail = computed(() => researchDetail(input.value) || (props.current ?? '').trim())

const flavourIndex = ref(0)
let flavourTimer: ReturnType<typeof setInterval> | undefined
const flavourPhase = computed(() =>
  flavourKey(props.state, (props.facts?.phase ?? '').trim(), rev.value),
)
const flavourContext = computed(() => ({
  plan: props.plan,
  questions: props.questions ?? [],
  finished: props.finished ?? 0,
}))
const flavour = computed(() => {
  const lines = flavourLines(flavourPhase.value, flavourContext.value)
  if (lines.length === 0 || !running.value) return ''
  return lines[flavourIndex.value % lines.length] ?? ''
})

function restartFlavour() {
  flavourIndex.value = 0
  clearInterval(flavourTimer)
  const lines = flavourLines(flavourPhase.value, flavourContext.value)
  if (lines.length <= 1 || !running.value) return
  flavourTimer = setInterval(() => {
    flavourIndex.value = (flavourIndex.value + 1) % lines.length
  }, 4800)
}

watch(
  () => [props.state, flavourPhase.value, props.finished ?? 0] as const,
  () => restartFlavour(),
)
onMounted(restartFlavour)
onBeforeUnmount(() => clearInterval(flavourTimer))
</script>

<template>
    <!-- While a job runs, the block is bottom-aligned in the dock so height changes
         collect above the status rows instead of moving the composer. Every row shows
         its whole text; SwapLine animates the row height as the line changes. A
         finished or failed job is not clamped either. -->
  <div
    class="flex flex-col gap-0.5 text-sm"
    :class="[
      failed ? 'text-destructive' : 'text-muted-foreground',
      running ? 'justify-end' : '',
    ]"
    :role="failed ? 'alert' : 'status'"
    data-testid="research-status"
  >
    <p class="flex items-center gap-2 leading-snug">
      <!-- A moving mark, not just pulsing text: the point is that a stalled job
           and a working one look different at a glance. -->
      <span
        v-if="running"
        aria-hidden="true"
        class="border-muted-foreground/40 border-t-foreground inline-block size-3 shrink-0 animate-spin rounded-full border-2"
      />
      <!-- The label shimmers while the job is working, which is the same treatment
           a streaming answer uses: motion says "this is live" without needing a
           word for it. It stops the moment the job stops being live, so a finished
           or failed job is still text. -->
      <Shimmer v-if="running" :duration="2.4" class="min-w-0" :title="label">{{ label }}</Shimmer>
      <span v-else>{{ label }}</span>
    </p>
    <TooltipProvider :ignore-non-keyboard-focus="true">
      <div
        v-if="showBar"
        class="mt-2 flex min-h-4 w-full max-w-full items-center"
        role="progressbar"
        :aria-valuenow="indeterminate ? undefined : done"
        aria-valuemin="0"
        :aria-valuemax="indeterminate ? undefined : steps"
        data-testid="research-progress-dots"
      >
      <!-- No sub-question count yet: one sweeping segment, which says "working"
           without claiming a size the page does not have. -->
        <span
          v-if="indeterminate"
          class="bg-muted-foreground/25 relative h-2 w-full overflow-hidden rounded-full"
          data-testid="research-progress-indeterminate"
        >
          <span class="progress-sweep bg-foreground/70 absolute inset-y-0 w-1/3 rounded-full" />
        </span>
        <template v-else>
          <template v-for="step in steps" :key="step">
            <span class="bg-muted-foreground/25 relative h-2 min-w-2 flex-1 rounded-full">
              <span
                class="bg-foreground absolute inset-y-0 left-0 rounded-full transition-[width] duration-500 ease-out"
                :style="{ width: done >= step ? '100%' : '0%' }"
              />
            </span>
            <!-- The node is larger than the line it joins, because it is the thing a
                 reader aims at: a tooltip on a 10px dot is unhittable. The line keeps its
                 thickness so the bar still reads as one rail rather than a chain. -->
            <Tooltip>
              <TooltipTrigger as-child>
                <span
                  class="size-4 shrink-0 rounded-full border-2 transition-colors"
                  :class="done >= step ? 'border-foreground bg-foreground' : 'border-muted-foreground/50 bg-background'"
                  :data-testid="`research-progress-node-${step}`"
                  tabindex="0"
                  :aria-label="questionFor(step)"
                />
              </TooltipTrigger>
              <TooltipContent class="max-w-72" :data-testid="`research-progress-node-tip-${step}`">
                {{ questionFor(step) }}
              </TooltipContent>
            </Tooltip>
          </template>
        </template>
      </div>
    </TooltipProvider>
    <!-- What the researcher is doing right now, replaced as it moves. Each line shows
         its full text; SwapLine animates the row height between a one-line and a
         two-line question so the composer eases instead of jumping. -->
    <div v-if="running" class="mt-1 flex flex-col gap-0.5" data-testid="research-status-current-box">
      <SwapLine
        :text="detail"
        class="text-muted-foreground text-xs leading-snug"
        :title="detail"
        test-id="research-status-current"
      />
      <SwapLine
        :text="flavour"
        class="text-muted-foreground/80 text-[11px] italic leading-snug"
        :title="flavour"
        test-id="research-status-flavour"
      />
    </div>
  </div>
</template>
