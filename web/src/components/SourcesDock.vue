<script setup lang="ts">
/**
 * The conversation's sources, docked above the prompt.
 *
 * A source list that lives at the foot of one answer scrolls away the moment
 * the reader keeps going: by the time they want to check a claim they have to
 * scroll back to the answer that made it. Docking the control beside the prompt
 * keeps it reachable at any scroll position, and the panel opens upwards over
 * the conversation rather than pushing the composer down.
 *
 * Sources are collected across the whole conversation and deduplicated by
 * document, so the list grows as the reader asks more questions without
 * repeating the same book for every answer that cited it.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import { citationReference } from '@/lib/citation-display'

const props = defineProps<{
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
}>()

/**
 * One line per cited work, Wikipedia-style: who wrote it, what it is called,
 * where it was published, when, and at what address. The provider slug is never
 * part of it.
 */
const references = computed(() =>
  props.citations.map((citation) => ({
    citation,
    ...citationReference(citation),
  })),
)

const open = ref(false)

/** Escape closes the panel, which is the expected way out of an overlay. */
function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    open.value = false
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div v-if="citations.length > 0" class="relative">
    <div class="flex items-center gap-2 pb-2">
      <button
        type="button"
        class="hover:bg-muted flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium"
        :aria-expanded="open"
        aria-controls="sources-panel"
        @click="open = !open"
      >
        View all Sources ({{ citations.length }})
        <ChevronDownIcon
          aria-hidden="true"
          class="size-3.5 transition-transform"
          :class="open ? 'rotate-180' : ''"
        />
      </button>
    </div>

    <!-- Anchored to the bottom of the dock, so it opens upwards over the
         transcript instead of displacing the composer. -->
    <div
      v-if="open"
      id="sources-panel"
      class="bg-popover absolute bottom-full left-0 z-30 mb-1 max-h-[60vh] w-full overflow-y-auto rounded-md border p-2 shadow-lg"
    >
      <ol class="flex flex-col gap-1.5">
        <li v-for="(ref, index) in references" :key="`${ref.citation.n}-${index}`" class="flex gap-2 text-sm">
          <span class="text-muted-foreground shrink-0 tabular-nums">{{ index + 1 }}.</span>
          <button
            type="button"
            class="hover:bg-muted min-w-0 flex-1 rounded-md px-1 py-0.5 text-left"
            :title="ref.citation.quote"
            @click="emit('open', ref.citation)"
          >
            <span v-if="ref.byline" class="text-muted-foreground">{{ ref.byline }}.</span>
            <span v-if="ref.title" class="italic"> “{{ ref.title }}”</span>
            <span v-if="ref.publication" class="text-muted-foreground">, {{ ref.publication }}</span>
            <span v-if="ref.date" class="text-muted-foreground">, {{ ref.date }}</span>
            <span v-if="ref.url" class="text-muted-foreground break-all">. {{ ref.url }}</span>
          </button>
        </li>
      </ol>
    </div>
  </div>
</template>
