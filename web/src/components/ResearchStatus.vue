<script setup lang="ts">
import { computed } from 'vue'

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
      return 'Applying your change to the plan…'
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
      <span>{{ label }}</span>
    </p>
    <p v-if="running && current" class="truncate pl-5 text-xs opacity-80" data-testid="research-status-current">
      {{ current }}
    </p>
  </div>
</template>
