<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  /** phase names the research stage this section anchors. */
  phase: 'plan' | 'reading' | 'report'
  /** jobId keeps anchor ids unique when a thread holds several research jobs. */
  jobId: string
  title?: string
  note?: string
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <section
    :id="`phase-${props.jobId}-${props.phase}`"
    :data-phase="props.phase"
    :data-job-id="props.jobId"
    class="scroll-mt-10"
    :class="cn(props.class)"
  >
    <div v-if="title || note" class="border-b pb-2">
      <h2 v-if="title" class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</h2>
      <p v-if="note" class="text-muted-foreground mt-1 text-xs italic">{{ note }}</p>
    </div>
    <slot />
  </section>
</template>
