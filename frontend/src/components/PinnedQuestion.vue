<script setup lang="ts">
/**
 * The research question the thread is answering, as a bar above the transcript.
 *
 * It used to be a `sticky` turn inside the transcript, which meant it only appeared once
 * the reader had scrolled down to that message: partway through a report there was no
 * reminder of what the report was answering. A header outside the scroll box is always
 * there, so the transcript itself is free to be only the conversation.
 *
 * Collapsible and open by default: pinned is exactly where four lines of the reader's own
 * question used to sit permanently in front of the report.
 */
import { computed } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import SourcesButton from '@/components/SourcesButton.vue'

const props = defineProps<{
  question: string
  /** Every citation in the thread; the source button counts the works they name. */
  citations: CitationPayload[]
  collapsed: boolean
}>()

const emit = defineEmits<{
  (e: 'update:collapsed', value: boolean): void
  (e: 'show-sources'): void
}>()

const expanded = computed(() => !props.collapsed)
</script>

<template>
  <div class="mx-auto w-full max-w-3xl px-4 pt-2" data-testid="research-question">
    <div class="border-border bg-muted/40 rounded-lg border px-4 pt-3 pb-2 text-center">
      <!-- The header is the collapse control. Collapsing keeps the question one click
           away while giving the report the vertical space the card takes. -->
      <button
        type="button"
        class="flex w-full items-center justify-center gap-1.5"
        :aria-expanded="expanded"
        aria-controls="pinned-question-body"
        data-testid="research-question-toggle"
        @click="emit('update:collapsed', expanded)"
      >
        <span class="font-display text-xs tracking-[0.14em] uppercase">Research question</span>
        <ChevronDownIcon
          aria-hidden="true"
          class="size-3.5 shrink-0 transition-transform duration-200"
          :class="collapsed ? '-rotate-90' : ''"
        />
      </button>
      <div
        class="grid transition-[grid-template-rows,opacity] duration-200 ease-out"
        :class="collapsed ? 'grid-rows-[0fr] opacity-0' : 'grid-rows-[1fr] opacity-100'"
      >
        <div class="overflow-hidden">
          <div id="pinned-question-body">
            <div class="border-border my-2 border-t" />
            <p class="pb-1 text-sm text-balance">{{ question }}</p>
            <!-- pb-2 on the card is the gap below this row, and the paragraph's pb-1 is
                 the gap above it. The button is a pill with a border, so an equal padding
                 value read as tight underneath: a few px more below is what makes the two
                 gaps look the same. -->
            <div class="flex justify-center">
              <SourcesButton :citations="citations" @show="emit('show-sources')" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
