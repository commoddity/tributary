<script setup lang="ts">
/**
 * The placeholder shown while an answer is still being produced.
 *
 * "Waiting" for thirty seconds tells a reader nothing and looks like a hang.
 * The phase the engine reports — searching, reading, writing — is a real
 * signal, so it is shown as a verb in a shimmer that keeps moving, and the
 * descriptions rotate so the wait visibly progresses even when the phase is
 * unchanged for a while.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { Shimmer } from '@/components/ai-elements/shimmer'

const props = defineProps<{ phase: string }>()

type Line = { verb: string; detail: string }

const LINES: Record<string, Line[]> = {
  searching: [
    { verb: 'Searching', detail: 'matching the question against the corpus' },
    { verb: 'Searching', detail: 'running keyword and semantic search side by side' },
    { verb: 'Searching', detail: 'weighing the candidate passages' },
  ],
  reading: [
    { verb: 'Reading', detail: 'opening the passages that look most relevant' },
    { verb: 'Reading', detail: 'checking the argument each passage belongs to' },
  ],
  writing: [
    { verb: 'Writing', detail: 'building the answer from what the sources say' },
    { verb: 'Writing', detail: 'checking every quotation against its passage' },
  ],
}

const FALLBACK: Line[] = [
  { verb: 'Thinking', detail: 'working out what the question needs' },
  { verb: 'Thinking', detail: 'getting ready to search the corpus' },
]

const index = ref(0)
let timer: ReturnType<typeof setInterval> | undefined

const lines = computed(() => LINES[props.phase] ?? FALLBACK)
const current = computed(() => lines.value[index.value % lines.value.length]!)

/** A phase change restarts the rotation so the first line always matches. */
function restart() {
  index.value = 0
  clearInterval(timer)
  timer = setInterval(() => {
    index.value = (index.value + 1) % lines.value.length
  }, 2600)
}

onMounted(restart)
onBeforeUnmount(() => clearInterval(timer))
</script>

<template>
  <div role="status" aria-live="polite" class="text-muted-foreground flex items-baseline gap-2 text-sm">
    <Shimmer as="span" class="font-medium">{{ current.verb }}</Shimmer>
    <Transition name="line" mode="out-in">
      <span :key="current.detail" class="text-xs">{{ current.detail }}…</span>
    </Transition>
  </div>
</template>

<style scoped>
.line-enter-active,
.line-leave-active {
  transition: opacity 220ms ease, transform 220ms ease;
}
.line-enter-from {
  opacity: 0;
  transform: translateY(2px);
}
.line-leave-to {
  opacity: 0;
  transform: translateY(-2px);
}
</style>
