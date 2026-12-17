<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { sourceHref } from '@/lib/reader-url'
import {
  simpleRetrievalGroups,
  type ReportSection,
  type SimpleRetrievalItem,
} from '@/lib/report-view'

const props = defineProps<{
  payload: ResearchTurnPayload
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
}>()

const context: CitationContext = {
  citations: props.citations,
  open: (citation) => emit('open', citation),
}
provide(citationContextKey, context)

const grouped = computed(() => simpleRetrievalGroups(props.payload.sections ?? [], props.citations))

const groups = computed(() => [
  { key: 'books', label: 'Books', items: grouped.value.books },
  { key: 'articles', label: 'Articles', items: grouped.value.articles },
].filter((group) => group.items.length > 0))

function readerHref(item: SimpleRetrievalItem): string | null {
  return item.citation ? sourceHref(item.citation) : null
}

function canonicalHref(item: SimpleRetrievalItem): string {
  const link = (item.citation?.source_link ?? '').trim()
  if (link.startsWith('http://') || link.startsWith('https://')) return link
  const deep = (item.citation?.deep_link ?? '').trim()
  if (deep.startsWith('http://') || deep.startsWith('https://')) return deep
  return ''
}

function openItem(item: SimpleRetrievalItem) {
  if (item.citation) emit('open', item.citation)
}

function proseOf(section: ReportSection): string {
  return section.blocks.map((block) => block.text).join('\n\n')
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4" data-testid="simple-retrieval-view">
    <section v-for="group in groups" :key="group.key" :data-testid="`simple-group-${group.key}`">
      <h3 class="font-display text-xs tracking-[0.14em] uppercase" data-testid="simple-group-heading">
        {{ group.label }}
      </h3>
      <ul class="mt-2 flex list-disc flex-col gap-3 pl-5 text-sm" data-testid="simple-list">
        <li v-for="item in group.items" :key="item.title" data-testid="simple-item">
          <p class="flex flex-wrap items-baseline gap-2">
            <a
              v-if="readerHref(item)"
              :href="readerHref(item)!"
              class="font-medium underline"
              data-testid="simple-item-title"
              @click.prevent="openItem(item)"
            >
              {{ item.title }}
            </a>
            <span v-else data-testid="simple-item-title">{{ item.title }}</span>
            <a
              v-if="canonicalHref(item)"
              :href="canonicalHref(item)"
              target="_blank"
              rel="noopener noreferrer"
              class="text-muted-foreground text-xs underline"
              data-testid="simple-item-canonical"
            >
              Open original
            </a>
          </p>
          <MessageResponse
            v-for="(section, index) in item.sections"
            :key="index"
            :content="linkCitationMarkers(proseOf(section))"
            class="mt-1 text-sm"
            data-testid="simple-item-explanation"
          />
        </li>
      </ul>
    </section>
  </div>
</template>
