<script setup lang="ts">
import { computed, onBeforeUnmount, provide, ref, toRef } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { useTopDownReveal } from '@/composables/useTopDownReveal'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import SourcesButton from '@/components/SourcesButton.vue'
import { worksRead } from '@/lib/citation-display'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { readDisagreementPairs, splitResearchNotes } from '@/lib/research-notes'
import ContradictionPairs from '@/components/ContradictionPairs.vue'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
  reveal?: boolean
  hideNotes?: boolean
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  fullscreen: [citation: CitationPayload]
  'show-sources': []
  'reveal-tick': []
  'reveal-done': []
}>()

const split = computed(() => splitResearchNotes(props.content))
const disagreement = computed(() =>
  props.hideNotes ? { pairs: [], rest: [] } : readDisagreementPairs(split.value.notes),
)
const linked = computed(() => linkCitationMarkers(split.value.body))
const works = computed(() => worksRead(props.citations))

const context: CitationContext = {
  get citations() {
    return props.citations
  },
  open: (citation) => emit('open', citation),
  fullscreen: (citation) => emit('fullscreen', citation),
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
    <div v-if="works.length > 0" class="mb-4" data-testid="works-read">
      <SourcesButton :citations="citations" @show="emit('show-sources')" />
    </div>
    <MessageResponse :content="linked" />

    <ContradictionPairs
      v-if="disagreement.pairs.length > 0"
      class="mt-3"
      :contradictions="disagreement.pairs"
      :citations="citations"
      @open="(citation: CitationPayload) => emit('open', citation)"
      @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
    />

    <div
      v-if="disagreement.rest.length > 0"
      data-testid="research-notes"
      class="mt-3 space-y-2"
    >
      <MessageResponse
        v-for="(note, index) in disagreement.rest"
        :key="index"
        :content="linkCitationMarkers(`${note.kind === 'limit' ? 'Limit' : 'Disagreement'}. ${note.text}`)"
        class="text-muted-foreground text-sm italic"
      />
    </div>
  </div>
</template>
