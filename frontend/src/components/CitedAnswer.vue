<script setup lang="ts">
import { computed, onBeforeUnmount, provide, ref, toRef } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { useTopDownReveal } from '@/composables/useTopDownReveal'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { worksRead } from '@/lib/citation-display'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { splitResearchNotes } from '@/lib/research-notes'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
  reveal?: boolean
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  'reveal-tick': []
  'reveal-done': []
}>()

const split = computed(() => splitResearchNotes(props.content))
const linked = computed(() => linkCitationMarkers(split.value.body))
const works = computed(() => worksRead(props.citations))

const context: CitationContext = {
  get citations() {
    return props.citations
  },
  open: (citation) => emit('open', citation),
}

provide(citationContextKey, context)

const root = ref<HTMLElement | null>(null)
const revealEnabled = toRef(() => props.reveal === true)

const { revealing } = useTopDownReveal(
  revealEnabled,
  root,
  () => emit('reveal-tick'),
  () => emit('reveal-done'),
)

onBeforeUnmount(() => {
  for (const block of root.value?.querySelectorAll<HTMLElement>('[data-reveal-item]') ?? []) {
    block.dataset.revealItem = 'true'
  }
})
</script>

<template>
  <div ref="root" class="min-w-0" :class="revealing ? 'answer-reveal' : ''">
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
  </div>
</template>
