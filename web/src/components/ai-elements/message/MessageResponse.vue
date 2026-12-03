<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { computed, useSlots } from 'vue'
import { Markdown } from 'vue-stream-markdown'
import CitationMark from '@/components/CitationMark.vue'
import { escapeModelHtml, modelHardenOptions } from './model-markdown'
import { useMarkdownExtensions } from './useMarkdownExtensions'
import 'vue-stream-markdown/index.css'

interface Props {
  content?: string
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()

const slots = useSlots()
const slotContent = computed<string | undefined>(() => {
  const nodes = slots.default?.()
  if (!Array.isArray(nodes)) {
    return undefined
  }
  let text = ''
  for (const node of nodes) {
    if (typeof node.children === 'string')
      text += node.children
  }
  return text || undefined
})

const md = computed(() => (slotContent.value ?? props.content ?? '') as string)

const { extensions } = useMarkdownExtensions()

const components = { a: CitationMark }
</script>

<template>
  <Markdown
    :content="escapeModelHtml(md)"
    :harden-options="modelHardenOptions"
    :extensions="extensions"
    :components="components"
    :class="
      cn(
        'size-full [&>*:first-child]:mt-0! [&>*:last-child]:mb-0!',
        props.class,
      )
    "
    v-bind="$attrs"
  />
</template>
