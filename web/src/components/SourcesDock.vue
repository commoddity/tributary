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
import { citedWorks } from '@/lib/citation-display'

const props = defineProps<{
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
}>()

/**
 * One entry per work, with every passage number that cites it.
 *
 * The panel used to list one line per citation, so a book quoted from nine
 * passages appeared nine times and the list grew without telling the reader
 * anything new. Grouping by work is what "the sources" means: the works, and the
 * places in them. Each number stays clickable because the passage, not the book,
 * is what opens.
 */
const works = computed(() => citedWorks(props.citations))

/** worksLabel is the count of distinct works, which is what the reader asked. */
const worksLabel = computed(() => {
  const n = works.value.length
  return n === 1 ? 'View all Sources (1)' : `View all Sources (${n})`
})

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
  <div v-if="works.length > 0" class="relative">
    <div class="flex items-center gap-2 pb-2">
      <button
        type="button"
        class="hover:bg-muted flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium"
        :aria-expanded="open"
        aria-controls="sources-panel"
        @click="open = !open"
      >
        {{ worksLabel }}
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
      <ol class="flex flex-col gap-2">
        <li v-for="work in works" :key="work.title + work.byline" class="text-sm" data-testid="source-work">
          <p class="leading-snug">
            <span v-if="work.byline" class="text-muted-foreground">{{ work.byline }}. </span>
            <span class="italic">{{ work.title }}</span>
          </p>
          <div class="mt-0.5 flex flex-wrap gap-x-2 gap-y-1" data-testid="source-work-numbers">
            <button
              v-for="citation in work.citations"
              :key="citation.n"
              type="button"
              class="hover:bg-muted rounded px-1 text-xs text-blue-600 hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
              :aria-label="`Open passage ${citation.n}`"
              :title="citation.quote"
              @click="emit('open', citation)"
            >
              [{{ citation.n }}]
            </button>
          </div>
        </li>
      </ol>
    </div>
  </div>
</template>
