<script setup lang="ts">
import { computed } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { Source, Sources, SourcesContent, SourcesTrigger } from '@/components/ai-elements/sources'
import type { CitationPayload } from '@/lib/api'
import { citationLabel, splitCitationMarkers } from '@/lib/citation-markers'
import CitationChip from './CitationChip.vue'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
}>()

const emit = defineEmits<{ open: [citation: CitationPayload] }>()

const parts = computed(() => {
  return splitCitationMarkers(props.content).map((segment) => {
    if (segment.kind === 'markdown') {
      return {
        kind: 'markdown' as const,
        text: segment.text,
        block: segment.text.includes('\n'),
      }
    }
    const citation = props.citations.find((item) => item.n === segment.n)
    if (citation) {
      return { kind: 'chip' as const, citation }
    }
    return { kind: 'muted' as const, n: segment.n }
  })
})
</script>

<template>
  <template v-for="(part, index) in parts" :key="index">
    <MessageResponse v-if="part.kind === 'markdown' && part.block" :content="part.text" />
    <span v-else-if="part.kind === 'markdown'" class="whitespace-pre-wrap">{{ part.text }}</span>
    <CitationChip v-else-if="part.kind === 'chip'" :citation="part.citation" @open="emit('open', part.citation)" />
    <span v-else class="text-muted-foreground">[{{ part.n }}]</span>
  </template>
  <Sources v-if="citations.length > 0">
    <SourcesTrigger :count="citations.length">
      Sources ({{ citations.length }})
    </SourcesTrigger>
    <SourcesContent>
      <Source
        v-for="(citation, index) in citations"
        :key="`${citation.n}-${index}`"
        :title="citationLabel(citation.n, citation.title)"
        :detail="citation.source"
      />
    </SourcesContent>
  </Sources>
</template>
