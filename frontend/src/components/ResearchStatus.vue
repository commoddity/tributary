<script setup lang="ts">
import { computed } from 'vue'

import { Shimmer } from '@/components/ai-elements/shimmer'

/**
 * What a running research job is doing, in one line that updates in place.
 *
 * The old screen showed a state word ("harvesting") and nothing else, so a job
 * that was working and a job that had silently died looked identical. The line
 * takes the same shimmer treatment the chat answer uses while it is progressing,
 * and turns into the real error when the job stops.
 *
 * The wording names the work rather than the state machine. A reader does not
 * know what "harvesting" is, and a percentage of an unknown job says nothing;
 * "Reading the corpus — 2 of 6 questions" does.
 */
const props = defineProps<{
  state: string
  /** Sub-questions finished so far, and how many there are in total. */
  finished?: number
  total?: number
  /** The sub-question being worked on now, when the stream named one. */
  current?: string
  /** The reason a job stopped, when it did. */
  error?: string
}>()

const label = computed(() => {
  switch (props.state) {
    case 'planning':
      return 'Working out how to answer this…'
    case 'awaiting_review':
      return 'The plan is ready to read.'
    case 'harvesting': {
      const total = props.total ?? 0
      const finished = Math.min(props.finished ?? 0, total)
      if (total > 0) {
        return `Reading the corpus — ${finished} of ${total} questions done…`
      }
      return 'Reading the corpus…'
    }
    case 'writing':
      return 'Writing the report from what it read…'
    case 'reviewing':
      return 'Checking its own report for gaps…'
    // An edit is its own wait: the model is called, and the page has no job state
    // to show while it runs. Without these the buttons simply greyed out.
    case 'switching':
      return 'Reworking the plan for the new method…'
    case 'editing':
      // A modified plan is still an execution of a plan, so the label says so while
      // the step bar below keeps showing where the run has reached.
      return 'Applying your change to the plan, then reading the corpus…'
    case 'done':
      return 'Done.'
    case 'failed':
      // The server sends a whole sentence now, so prefixing it would read
      // "Stopped: The model stopped responding…". The sentence already says the
      // job stopped, which is why it is shown on its own.
      return props.error !== '' && props.error !== undefined
        ? props.error
        : 'The research stopped before it finished. Trying again is the first thing to do.'
    case 'cancelled':
      return 'Cancelled.'
    default:
      return props.state
  }
})

/**
 * failed and running decide which affordances the line shows.
 *
 * `running` is deliberately wider than harvesting: every state between a job being
 * planned and its report being checked is work happening, so the spinner and the bar
 * belong in all of them.
 */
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

/**
 * steps is the plan's sub-question count whenever a run is active.
 *
 * It used to be counted only in `harvesting`, so modifying a plan and starting the run
 * replaced the whole bar with the "applying your change" line: the reader lost sight of
 * how far the job had got at exactly the moment it started. The bar is the run's
 * progress whatever state precedes it.
 */
const steps = computed(() => {
  if (failed.value) {
    return 0
  }
  return Math.max(0, props.total ?? 0)
})
const done = computed(() => Math.min(props.finished ?? 0, steps.value))

/**
 * indeterminate is a run whose plan size the page does not know yet.
 *
 * Planning, and an edit in flight, have no sub-question count. Drawing nothing then
 * made those phases look stalled; one moving segment says "working, size unknown".
 */
const indeterminate = computed(() => steps.value === 0)

/** showBar is true whenever work is happening or has been counted, and never failed. */
const showBar = computed(() => running.value || steps.value > 0)
</script>

<template>
  <div
    class="flex flex-col gap-0.5 text-sm"
    :class="failed ? 'text-destructive' : 'text-muted-foreground'"
    :role="failed ? 'alert' : 'status'"
    data-testid="research-status"
  >
    <p class="flex items-center gap-2">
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
      <Shimmer v-if="running" :duration="2.4" class="min-w-0">{{ label }}</Shimmer>
      <span v-else>{{ label }}</span>
    </p>
    <div
      v-if="showBar"
      class="mt-2 flex w-full max-w-full items-center"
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
          <span
            class="size-2.5 shrink-0 rounded-full border-2"
            :class="done >= step ? 'border-foreground bg-foreground' : 'border-muted-foreground/40 bg-background'"
          />
        </template>
      </template>
    </div>
    <!-- What the researcher is doing right now, one line, replaced as it moves.
           The transition is keyed on the text: without it each step snapped into
           place, which read as a glitch rather than as progress. -->
    <Transition
      mode="out-in"
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      leave-active-class="transition-opacity duration-150"
      leave-to-class="opacity-0"
    >
      <p
        v-if="running && current"
        :key="current"
        class="pl-5 text-xs leading-snug break-words opacity-80"
        data-testid="research-status-current"
      >
        {{ current }}
      </p>
    </Transition>
  </div>
</template>
