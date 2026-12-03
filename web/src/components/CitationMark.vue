<script setup lang="ts">
import { computed, inject } from 'vue'

import type { CitationPayload } from '@/lib/api'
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

const label = computed(() => (n.value === null ? '' : `[${n.value}]`))

const description = computed(() => {
  const c = citation.value
  if (!c) {
    return ''
  }
  return [c.title, c.source, c.quote].filter((part) => Boolean(part && part.trim() !== '')).join(' — ')
})

function open() {
  if (citation.value && context) {
    context.open(citation.value)
  }
}
</script>

<template>
  <button
    v-if="citation"
    type="button"
    class="mx-0.5 inline cursor-pointer bg-transparent p-0 text-blue-600 underline-offset-2 [font:inherit] hover:underline dark:text-blue-400"
    :title="description"
    :aria-label="`Open source ${description}`"
    @click.stop.prevent="open"
  >
    {{ label }}
  </button>
  <span v-else-if="n !== null" class="text-muted-foreground">[{{ n }}]</span>
  <a v-else :href="href" rel="noreferrer noopener" target="_blank" class="underline"><slot /></a>
</template>
