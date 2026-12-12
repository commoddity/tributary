<script setup lang="ts">
/**
 * The one control that opens the thread's source list.
 *
 * One component for both places it appears — the composer card and the pinned research
 * question — because they do the same thing and were drifting apart: the dock said "View
 * all Sources (25)" and the question said "25 works cited", with different shapes.
 *
 * The expand icon is the affordance: a chevron said "this opens a list below it", which
 * was true of the old anchored panel and is wrong now that the list is a modal. A
 * maximise mark says "this opens something over what you are reading".
 */
import { computed } from 'vue'
import { Maximize2Icon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'

const props = defineProps<{
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  (e: 'show'): void
}>()

/** The count is works, not passages: a book cited nine times is one work. */
const count = computed(() => citedWorks(props.citations).length)

const label = computed(() => `View all Sources (${count.value})`)
</script>

<template>
  <button
    v-if="count > 0"
    type="button"
    class="border-border bg-background hover:bg-muted text-muted-foreground hover:text-foreground inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs"
    aria-haspopup="dialog"
    data-testid="view-sources-button"
    @click="emit('show')"
  >
    <Maximize2Icon aria-hidden="true" class="size-3 shrink-0" />
    <span class="font-display tracking-[0.14em] uppercase">{{ label }}</span>
  </button>
</template>
