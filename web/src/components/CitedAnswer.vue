<script setup lang="ts">
import { computed, provide } from 'vue'
import { CopyIcon } from '@lucide/vue'

import { MessageResponse } from '@/components/ai-elements/message'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  copy: []
}>()

const linked = computed(() => linkCitationMarkers(props.content))

const context: CitationContext = {
  citations: props.citations,
  open: (citation) => emit('open', citation),
}

provide(citationContextKey, context)
</script>

<template>
  <div class="min-w-0">
    <MessageResponse :content="linked" />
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
