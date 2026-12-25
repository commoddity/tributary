<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Shimmer } from '@/components/ai-elements/shimmer'
import {
  planRowTitle,
  planningStatusText,
  researchLabel,
  reviewRowTitle,
  writingRowTitle,
  type ResearchPlanShape,
  type ResearchProgressFacts,
} from '@/lib/research-narration'

const props = defineProps<{
  state: string
  finished?: number
  total?: number
  current?: string
  questions?: string[]
  revision?: number
  error?: string
  plan?: ResearchPlanShape | null
  facts?: ResearchProgressFacts | null
  startedAt?: number
  pinnedBar?: boolean
  question?: string
  method?: string
}>()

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
  method: props.method || props.plan?.method,
}))

const label = computed(() => {
  switch (props.state) {
    case 'planning':
      return researchLabel(input.value) || `${planningStatusText(input.value.method)}…`
    case 'awaiting_review':
      return 'The plan is ready to read. You may make changes to any of the questions or ideas by clicking Modify Research Plan below.'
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

type FlowNode = {
  key: string
  title: string
  detail: string
}

const subQuestions = computed(() => {
  const lines = props.questions ?? []
  if (lines.length > 0) return lines
  return props.plan?.sub_questions?.map((sub) => sub.text) ?? []
})

const subCount = computed(() => Math.max(0, props.total ?? subQuestions.value.length))

const flowNodes = computed<FlowNode[]>(() => {
  if (failed.value) return []
  const nodes: FlowNode[] = []
  const asked = (props.question ?? '').trim()
  nodes.push({
    key: 'plan',
    title: planRowTitle(props.plan, subCount.value, asked),
    detail: asked !== '' ? `The plan reads: ${asked}` : 'Work out the plan and its sub-questions.',
  })
  const count = subCount.value
  for (let step = 1; step <= count; step++) {
    const line = subQuestions.value[step - 1]
    const text = line !== undefined && line.trim() !== '' ? line.trim() : `Sub-question ${step}`
    nodes.push({
      key: `sub-${step}`,
      title: `Sub-question ${step}`,
      detail: text,
    })
  }
  nodes.push({
    key: 'write',
    title: writingRowTitle(rev.value, props.plan, subCount.value),
    detail: 'Write the report from the passages the harvest kept.',
  })
  nodes.push({
    key: 'review',
    title: reviewRowTitle(rev.value, props.plan),
    detail: 'Check the draft against its own evidence and send it back if a claim is unsupported.',
  })
  return nodes
})

const activeKey = computed(() => {
  switch (props.state) {
    case 'planning':
    case 'switching':
    case 'editing':
    case 'awaiting_review':
      return 'plan'
    case 'harvesting': {
      const done = Math.min(props.finished ?? 0, subCount.value)
      const step = Math.min(done + 1, Math.max(1, subCount.value))
      return `sub-${step}`
    }
    case 'writing':
      return 'write'
    case 'reviewing':
    case 'done':
      return 'review'
    default:
      return ''
  }
})

const completedUpTo = computed(() => {
  if (failed.value) return 0
  const nodes = flowNodes.value
  if (props.state === 'done') return nodes.length
  if (props.state === 'awaiting_review') return 1
  if (props.state === 'planning' || props.state === 'switching' || props.state === 'editing') return 0
  if (props.state === 'writing') return 1 + subCount.value
  if (props.state === 'reviewing') return nodes.length - 1
  const active = nodes.findIndex((node) => node.key === activeKey.value)
  if (active === -1) return Math.min(props.finished ?? 0, subCount.value)
  if (activeKey.value.startsWith('sub-')) return active
  return Math.max(0, active)
})

function isDone(index: number): boolean {
  return index < completedUpTo.value
}

function isActive(key: string): boolean {
  return key === activeKey.value && running.value
}

const steps = computed(() => flowNodes.value.length)
const done = computed(() => completedUpTo.value)
const indeterminate = computed(() => steps.value === 0)
const planningLike = computed(
  () =>
    props.state === 'planning' || props.state === 'switching' || props.state === 'editing',
)
const planSizeKnown = computed(
  () => subCount.value > 0 || (props.plan?.sub_questions?.length ?? 0) > 0,
)
const showBar = computed(() => {
  if (props.pinnedBar === true) return true
  if (planningLike.value && !planSizeKnown.value) return false
  return running.value || steps.value > 0
})
const showShimmer = computed(() => running.value)

const now = ref(Date.now())
let timer: ReturnType<typeof setInterval> | undefined

onMounted(() => {
  timer = setInterval(() => {
    now.value = Date.now()
  }, 1000)
})
onBeforeUnmount(() => {
  if (timer !== undefined) clearInterval(timer)
})

const PLAN_FALLBACK_SECONDS = 35
const HARVEST_PER_SUB_SECONDS = 24
const FIRST_WRITE_SECONDS = 245
const REVIEW_SECONDS = 56
const REWRITE_SECONDS = 115
const MIN_REMAINING_SECONDS = 5

const phaseStartedAt = ref(Date.now())

function phaseElapsedSeconds(): number {
  return Math.max(0, (now.value - phaseStartedAt.value) / 1000)
}

function tailSeconds(): number {
  const rewriting = (props.revision ?? 1) > 1
  if (props.state === 'reviewing') {
    return rewriting
      ? REVIEW_SECONDS
      : REVIEW_SECONDS + REWRITE_SECONDS + REVIEW_SECONDS
  }
  if (rewriting) return REWRITE_SECONDS + REVIEW_SECONDS
  return FIRST_WRITE_SECONDS + REVIEW_SECONDS + REWRITE_SECONDS + REVIEW_SECONDS
}

function phaseEstimateSeconds(elapsedSeconds: number): number {
  const subs = subCount.value
  const finished = Math.min(props.finished ?? 0, subs)
  const tail = tailSeconds()
  if (props.state === 'planning' || props.state === 'switching' || props.state === 'editing') {
    const planLeft = Math.max(0, PLAN_FALLBACK_SECONDS - elapsedSeconds)
    const harvest = subs > 0 ? subs * HARVEST_PER_SUB_SECONDS : 0
    return planLeft + harvest + tail
  }
  if (props.state === 'writing' || props.state === 'reviewing') {
    return tail - phaseElapsedSeconds()
  }
  const remainingSubs = Math.max(0, subs - finished)
  let perSub = HARVEST_PER_SUB_SECONDS
  if (finished > 0) {
    const observed = elapsedSeconds / finished
    perSub = Math.min(60, Math.max(10, (observed + HARVEST_PER_SUB_SECONDS) / 2))
  }
  const harvestLeft = remainingSubs * perSub
  return Math.max(MIN_REMAINING_SECONDS, harvestLeft + tail)
}

function formatClock(totalSeconds: number): string {
  const secs = Math.max(0, Math.round(totalSeconds))
  if (secs < 60) return `${secs}s`
  const minutes = Math.floor(secs / 60)
  const rest = secs % 60
  return rest === 0 ? `${minutes}m` : `${minutes}m ${rest}s`
}

const elapsedLabel = computed(() => {
  const started = props.startedAt ?? 0
  if (started <= 0) return ''
  return formatClock((now.value - started) / 1000)
})

const remainingLabel = computed(() => {
  const started = props.startedAt ?? 0
  if (started <= 0 || !running.value) return ''
  const elapsed = (now.value - started) / 1000
  const remaining = phaseEstimateSeconds(elapsed)
  if (remaining <= 0) return 'taking longer than expected'
  return `~${formatClock(remaining)}`
})

const estimateText = computed(() => {
  if (!running.value || (props.startedAt ?? 0) <= 0) return ''
  if (remainingLabel.value === '') return `${elapsedLabel.value} elapsed`
  if (remainingLabel.value === 'taking longer than expected') {
    return `${elapsedLabel.value} elapsed · ${remainingLabel.value}`
  }
  return `${elapsedLabel.value} elapsed · ${remainingLabel.value} left`
})
</script>

<template>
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
      <Shimmer v-if="showShimmer" :duration="2.4" class="min-w-0">{{ label }}</Shimmer>
      <span v-else>{{ label }}</span>
      <span
        v-if="estimateText !== ''"
        class="text-muted-foreground ml-auto shrink-0 text-xs tabular-nums"
        data-testid="research-status-estimate"
      >
        {{ estimateText }}
      </span>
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
        <span
          v-if="indeterminate"
          class="progress-pulse bg-foreground/70 relative h-2 w-full rounded-full"
          data-testid="research-progress-indeterminate"
        />
        <template v-else>
          <template v-for="(node, index) in flowNodes" :key="node.key">
            <span
              class="bg-muted-foreground/25 relative h-2 min-w-2 flex-1 -mr-2"
              :class="index > 0 ? '-ml-2' : ''"
            >
              <span
                class="bg-foreground absolute inset-y-0 left-0 transition-[width] duration-500 ease-out"
                :style="{ width: isDone(index) ? '100%' : '0%' }"
              />
            </span>
            <Tooltip>
              <TooltipTrigger as-child>
                <span
                  class="size-4 shrink-0 rounded-full border-2 transition-colors relative z-10"
                  :class="[
                    isDone(index)
                      ? 'border-foreground bg-foreground'
                      : isActive(node.key)
                        ? 'border-foreground bg-background ring-2 ring-foreground/30'
                        : 'border-muted-foreground/50 bg-background',
                  ]"
                  :data-testid="`research-progress-node-${node.key}`"
                  tabindex="0"
                  :aria-label="node.title"
                  :aria-description="node.detail"
                />
              </TooltipTrigger>
              <TooltipContent class="max-w-72" :data-testid="`research-progress-node-tip-${node.key}`">
                <span class="font-medium">{{ index + 1 }}. {{ node.title }}</span>
                <span class="mt-0.5 block">{{ node.detail }}</span>
              </TooltipContent>
            </Tooltip>
          </template>
        </template>
      </div>
    </TooltipProvider>
  </div>
</template>
