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
    <p v-if="works.length > 0" data-testid="works-read" class="text-muted-foreground mb-3 text-sm">
      Read {{ works.join(' · ') }}
    </p>
    <MessageResponse :content="linked" />
    <div v-if="split.notes.length > 0" data-testid="research-notes" class="mt-4 space-y-2">
      <MessageResponse
        v-for="(note, index) in split.notes"
        :key="index"
        :content="linkCitationMarkers(`${note.kind === 'limit' ? 'Limit' : 'Disagreement'}. ${note.text}`)"
        class="border-border border-l-2 pl-3 text-sm"
      />
    </div>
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
