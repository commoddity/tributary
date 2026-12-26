<script setup lang="ts">
import { computed } from 'vue'
import { Maximize2Icon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'

const props = withDefaults(
  defineProps<{
    citations: CitationPayload[]
    /** variant picks the wording each entry point uses for the same modal. */
    variant?: 'sources' | 'cited'
  }>(),
  { variant: 'sources' },
)

const emit = defineEmits<{
  (e: 'show'): void
}>()

/** The count is works, not passages: a book cited nine times is one work. */
const count = computed(() => citedWorks(props.citations).length)

const label = computed(() => {
  if (props.variant === 'cited') {
    return `Cited ${count.value} ${count.value === 1 ? 'work' : 'works'}`
  }
  return `View all Sources (${count.value})`
})
</script>

<template>
  <button
    v-if="count > 0"
    type="button"
    class="border-border bg-background hover:bg-muted text-muted-foreground hover:text-foreground inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs"
    aria-haspopup="dialog"
    :data-testid="variant === 'cited' ? 'cited-works-button' : 'view-sources-button'"
    @click="emit('show')"
  >
    <Maximize2Icon aria-hidden="true" class="size-3 shrink-0" />
    <span class="tracking-[0.14em] uppercase">{{ label }}</span>
  </button>
</template>
