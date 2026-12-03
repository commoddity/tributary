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
        <InlineCitationQuote>{{ citation.quote }}</InlineCitationQuote>
      </InlineCitationCardBody>
    </InlineCitationCard>
  </InlineCitation>
</template>
