<script setup lang="ts">
import { computed } from 'vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Shimmer } from '@/components/ai-elements/shimmer'
import {
  researchLabel,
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

const showBar = computed(() => running.value || steps.value > 0)

function questionFor(step: number): string {
  const line = props.questions?.[step - 1]
  if (line !== undefined && line.trim() !== '') {
    return line.trim()
  }
  return `Question ${step} of ${steps.value}`
}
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
      <span
        v-if="running"
        aria-hidden="true"
        class="border-muted-foreground/40 border-t-foreground inline-block size-3 shrink-0 animate-spin rounded-full border-2"
      />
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
  </div>
</template>
