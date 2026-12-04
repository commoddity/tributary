<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import {
  InlineCitation,
  InlineCitationCard,
  InlineCitationCardBody,
  InlineCitationCardTrigger,
  InlineCitationQuote,
  InlineCitationSource,
} from '@/components/ai-elements/inline-citation'
import type { CitationPayload } from '@/lib/api'
import { citationLabel } from '@/lib/citation-markers'

const props = defineProps<{
  citation: CitationPayload
  compact?: boolean
}>()

const emit = defineEmits<{ open: [] }>()

const open = ref(false)
const describedBy = useId()
const label = computed(() =>
  props.compact ? `[${props.citation.n}]` : citationLabel(props.citation.n, props.citation.title),
)

// The server decides every outbound link. An empty value renders nothing: the
// client never assembles one from a raw document URL.
const sourceLink = computed(() => props.citation.source_link ?? '')

// A book citation names its chapter, taken from the section path the server
// already sends. No new server field is needed for this.
const chapter = computed(() => {
  if (props.citation.kind !== 'book') return ''
  const path = props.citation.locator?.section_path ?? []
  return path.length > 0 ? path[path.length - 1] : ''
})
</script>

<template>
  <InlineCitation>
    <InlineCitationCard :open="open" @update:open="open = $event">
      <InlineCitationCardTrigger
        :label="label"
        :aria-describedby="describedBy"
        @focus="open = true"
        @click="emit('open')"
      />
      <span :id="describedBy" class="sr-only">
        <template v-if="citation.title">{{ citation.title }}</template>
        <template v-if="citation.source">{{ citation.source }}</template>
        <template v-if="citation.quote">{{ citation.quote }}</template>
        <template v-if="citation.published_at">{{ citation.published_at }}</template>
      </span>
      <InlineCitationCardBody>
        <InlineCitationSource :title="citation.title" :description="citation.source" />
        <p v-if="chapter" class="text-xs text-muted-foreground">{{ chapter }}</p>
        <InlineCitationQuote>{{ citation.quote }}</InlineCitationQuote>
        <a
          v-if="sourceLink"
          :href="sourceLink"
          target="_blank"
          rel="noopener noreferrer"
          class="mt-2 inline-block text-xs underline"
        >
          Open original
        </a>
      </InlineCitationCardBody>
    </InlineCitationCard>
  </InlineCitation>
</template>
