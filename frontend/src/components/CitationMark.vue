<script setup lang="ts">
import { computed, inject } from 'vue'

import CitationPopover from '@/components/CitationPopover.vue'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, citeNumber } from '@/lib/citation-context'
import { requestReaderFullscreen } from '@/composables/useReaderTab'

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
  if (n.value === null) {
    return ''
  }
  return `[${n.value}]`
})

function open() {
  if (citation.value && context) {
    context.open(citation.value)
  }
}

function openFullScreen() {
  if (!citation.value || !context) return
  if (context.fullscreen) {
    context.fullscreen(citation.value)
    return
  }
  context.open(citation.value)
  requestReaderFullscreen()
}
</script>

<template>
  <CitationPopover
    v-if="citation"
    :citation="citation"
    :label="label"
    @open="open"
    @fullscreen="openFullScreen"
  />
  <!--
    A marker with no matching citation still renders, but muted. That is the
    honest state: the answer cited something the passage set does not contain,
    and a styled chip would imply a source that is not there.
  -->
  <span v-else-if="n !== null" class="reveal-atomic text-muted-foreground">[{{ n }}]</span>
  <a v-else :href="href" rel="noreferrer noopener" target="_blank" class="underline"><slot /></a>
</template>
