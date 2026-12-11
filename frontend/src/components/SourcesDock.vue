<script setup lang="ts">
/**
 * The conversation's sources, as a header row above the prompt.
 *
 * A source list that lives at the foot of one answer scrolls away the moment the reader
 * keeps going: by the time they want to check a claim they have to scroll back to the
 * answer that made it. Docking the control beside the prompt keeps it reachable at any
 * scroll position.
 *
 * The row is only the trigger. The list itself is `SourcesModal`, so this and the count
 * under the pinned question open the same dialog rather than two different panels.
 */
import { computed } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'

const props = defineProps<{
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  /** The reader asked for the source list. */
  (e: 'show'): void
}>()

/**
 * One entry per work, with every passage number that cites it.
 *
 * The count here is works, not citations: a book quoted from nine passages is one work,
 * and a growing number of passages is not what the reader is being told.
 */
const works = computed(() => citedWorks(props.citations))

const worksLabel = computed(() => {
  const n = works.value.length
  return n === 1 ? 'View all Sources (1)' : `View all Sources (${n})`
})
</script>

<template>
  <div v-if="works.length > 0">
    <button
      type="button"
      class="hover:bg-muted/60 flex w-full items-center gap-2 px-3 py-2 text-left"
      aria-haspopup="dialog"
      data-testid="sources-dock-trigger"
      @click="emit('show')"
    >
      <ChevronDownIcon aria-hidden="true" class="size-4 shrink-0 -rotate-90" />
      <span class="font-display text-xs tracking-[0.14em] uppercase">{{ worksLabel }}</span>
    </button>
  </div>
</template>
