<script setup lang="ts">
import { computed, inject } from 'vue'

import CitationPopover from '@/components/CitationPopover.vue'
import type { CitationPayload } from '@/lib/api'
import { citationChipLabel } from '@/lib/citation-display'
import { citationContextKey, citeNumber } from '@/lib/citation-context'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  href?: string
}>()

const context = inject(citationContextKey, null)

const n = computed(() => citeNumber(props.href))

const citation = computed<CitationPayload | null>(() => {
  if (n.value === null || context === null) {
    return null
  }
  return context.citations.find((item) => item.n === n.value) ?? null
})

const label = computed(() => {
  if (citation.value) return citationChipLabel(citation.value)
  return n.value === null ? '' : `[${n.value}]`
})

function open() {
  if (citation.value && context) {
    context.open(citation.value)
  }
}
</script>

<template>
  <CitationPopover v-if="citation" :citation="citation" :label="label" @open="open" />
  <!--
    A marker with no matching citation still renders, but muted. That is the
    honest state: the answer cited something the passage set does not contain,
    and a styled chip would imply a source that is not there.
  -->
  <span v-else-if="n !== null" class="text-muted-foreground">[{{ n }}]</span>
  <a v-else :href="href" rel="noreferrer noopener" target="_blank" class="underline"><slot /></a>
</template>
