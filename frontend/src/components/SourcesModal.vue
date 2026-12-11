<script setup lang="ts">
/**
 * The conversation's sources, as a centred modal.
 *
 * One dialog reached from two places — the dock above the composer and the count under
 * the pinned question — because a source list is one thing. It used to be a panel
 * anchored to the dock, which meant the same list appeared in a different place
 * depending on how the reader asked for it.
 *
 * The list is works, not passages: a book cited from nine passages is one entry with
 * nine numbers, since a reader asking "where does this book say that" wants the book
 * once and the places in it. Each number stays its own control because the passage, not
 * the book, is what opens.
 */
import { computed } from 'vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'

const props = defineProps<{
  citations: CitationPayload[]
  /** open is the dialog's state, owned by the view so both triggers share it. */
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'open-source', citation: CitationPayload): void
}>()

const works = computed(() => citedWorks(props.citations))

const worksLabel = computed(() => {
  const n = works.value.length
  return n === 1 ? '1 work' : `${n} works`
})

/**
 * openSource opens the passage and closes the dialog.
 *
 * The reading panel opens beside the transcript, so a dialog left on top of it would
 * cover the very thing the click asked to see.
 */
function openSource(citation: CitationPayload) {
  emit('update:open', false)
  emit('open-source', citation)
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="max-h-[80vh] gap-3 sm:max-w-2xl" data-testid="sources-modal">
      <DialogHeader>
        <DialogTitle>Sources</DialogTitle>
        <DialogDescription>
          {{ worksLabel }}, one entry each, with every passage that cites them.
        </DialogDescription>
      </DialogHeader>

      <ol class="flex min-h-0 flex-col gap-3 overflow-y-auto pr-1" data-testid="sources-modal-list">
        <li v-for="work in works" :key="work.title + work.byline" class="text-sm" data-testid="source-work">
          <p class="leading-snug">
            <span v-if="work.byline" class="text-muted-foreground">{{ work.byline }}. </span>
            <span class="italic">{{ work.title }}</span>
          </p>
          <div class="mt-1 flex flex-wrap gap-x-2 gap-y-1" data-testid="source-work-numbers">
            <button
              v-for="citation in work.citations"
              :key="citation.n"
              type="button"
              class="hover:bg-muted rounded px-1 text-xs text-blue-600 hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
              :aria-label="`Open passage ${citation.n}`"
              :title="citation.quote"
              @click="openSource(citation)"
            >
              [{{ citation.n }}]
            </button>
          </div>
        </li>
      </ol>
    </DialogContent>
  </Dialog>
</template>
