<script setup lang="ts">
import { computed, provide } from 'vue'
import { CopyIcon } from '@lucide/vue'

import { MessageResponse } from '@/components/ai-elements/message'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { worksRead } from '@/lib/citation-display'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { splitResearchNotes } from '@/lib/research-notes'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  copy: []
}>()

const split = computed(() => splitResearchNotes(props.content))
const linked = computed(() => linkCitationMarkers(split.value.body))
const works = computed(() => worksRead(props.citations))

const context: CitationContext = {
  citations: props.citations,
  open: (citation) => emit('open', citation),
}

provide(citationContextKey, context)
</script>

<template>
  <div class="min-w-0">
    <!-- The works the answer drew on, shown before the answer itself.
         It was one run-on line of names joined by dots, which read as the start of
         the response and was unreadable at seventeen works. It is context, not the
         answer, so it gets its own quiet panel: a distinct background and border
         set it apart from the prose that follows. A disclosure keeps it out of the
         way once the reader has seen it. -->
    <details
      v-if="works.length > 0"
      data-testid="works-read"
      class="border-border bg-muted/40 mb-4 rounded-lg border px-3 py-2"
    >
      <summary class="text-muted-foreground cursor-pointer text-xs font-medium select-none">
        Cited {{ works.length }} {{ works.length === 1 ? 'work' : 'works' }}
      </summary>
      <ul class="text-muted-foreground mt-2 flex flex-col gap-1 text-xs">
        <li v-for="work in works" :key="work" class="flex gap-1.5">
          <span aria-hidden="true">·</span>
          <span class="min-w-0">{{ work }}</span>
        </li>
      </ul>
    </details>
    <MessageResponse :content="linked" />
  </div>

  <!-- The caveat closes the answer and so must sit above the copy row: an action
       under a paragraph that is still arguing reads as the end of the answer. Same
       quiet panel as the cited-works block, because it is context about the prose
       rather than a second answer. -->
  <div
    v-if="split.notes.length > 0"
    data-testid="research-notes"
    class="border-border bg-muted/40 mt-4 space-y-2 rounded-md border px-3 py-2"
  >
    <MessageResponse
      v-for="(note, index) in split.notes"
      :key="index"
      :content="linkCitationMarkers(`${note.kind === 'limit' ? 'Limit' : 'Disagreement'}. ${note.text}`)"
      class="text-sm"
    />
  </div>

  <!-- Copy belongs to this answer, not to the conversation: it copies the text
       above it. The source list lives in the dock above the prompt, because a
       reader checking a claim needs it at any scroll position. -->
  <div class="mt-3 flex items-center gap-2">
    <button
      type="button"
      class="hover:bg-muted text-muted-foreground hover:text-foreground rounded-md border p-1.5"
      aria-label="Copy answer"
      title="Copy"
      @click="emit('copy')"
    >
      <CopyIcon aria-hidden="true" class="size-3.5" />
    </button>
  </div>
</template>
