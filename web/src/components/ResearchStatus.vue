<script setup lang="ts">
import { computed } from 'vue'

/**
 * What a running research job is doing, in one line that updates in place.
 *
 * The old screen showed a state word ("harvesting") and nothing else, so a job
 * that was working and a job that had silently died looked identical. The line
 * takes the same shimmer treatment the chat answer uses while it is progressing,
 * and turns into the real error when the job stops.
 */
const props = defineProps<{
  state: string
  /** Sub-questions finished so far, and how many there are in total. */
  finished?: number
  total?: number
  /** The reason a job stopped, when it did. */
  error?: string
}>()

const label = computed(() => {
  switch (props.state) {
    case 'planning':
      return 'Writing a plan…'
    case 'awaiting_review':
      return 'The plan is ready to read.'
    case 'harvesting':
      if (props.total && props.total > 0) {
        const finished = Math.min(props.finished ?? 0, props.total)
        return `Reading the corpus — ${finished} of ${props.total} sub-questions…`
      }
      return 'Reading the corpus…'
    case 'writing':
      return 'Writing the report…'
    case 'reviewing':
      return 'Checking its own work…'
    case 'done':
      return 'Done.'
    case 'failed':
      return props.error ? `Stopped: ${props.error}` : 'Stopped with an error.'
    case 'cancelled':
      return 'Cancelled.'
    default:
      return props.state
  }
})

const failed = computed(() => props.state === 'failed' || props.state === 'cancelled')
const running = computed(
  () => props.state === 'planning' || props.state === 'harvesting' || props.state === 'writing' || props.state === 'reviewing',
)
</script>

<template>
  <p
    class="text-sm"
    :class="failed ? 'text-destructive' : 'text-muted-foreground'"
    :role="failed ? 'alert' : 'status'"
    data-testid="research-status"
  >
    <span :class="running ? 'animate-pulse' : ''">{{ label }}</span>
  </p>
</template>
