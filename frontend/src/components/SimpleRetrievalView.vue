<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { formatAuthors, formatDate } from '@/lib/citation-display'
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

function itemSubheader(item: SimpleRetrievalItem): string {
  const citation = item.citation
  if (!citation) return ''
  const authors = formatAuthors(citation.authors)
  const source = (citation.source_name ?? citation.source_url ?? '').trim()
  return [authors, source].filter((part) => part !== '').join(' · ')
}

function itemDate(item: SimpleRetrievalItem): string {
  return formatDate(item.citation?.published_at)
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
      <ol class="mt-2 flex list-decimal flex-col gap-3 pl-5 text-sm" data-testid="simple-list">
        <li v-for="item in group.items" :key="item.title" data-testid="simple-item">
          <p class="flex items-baseline justify-between gap-2">
            <span class="min-w-0 flex-1">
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
            </span>
            <span class="flex shrink-0 items-center gap-2">
              <span
                v-if="itemDate(item)"
                class="inline-flex items-center rounded-full border border-emerald-300/70 bg-emerald-50 px-2 py-0.5 text-[0.7rem] leading-none font-medium text-emerald-700 tabular-nums dark:border-emerald-400/40 dark:bg-emerald-500/15 dark:text-emerald-300"
                data-testid="simple-item-date"
              >
                {{ itemDate(item) }}
              </span>
              <ExternalLinkButton
                v-if="canonicalHref(item)"
                :href="canonicalHref(item)"
                class="shrink-0"
                testid="simple-item-canonical"
              />
            </span>
          </p>
          <p v-if="itemSubheader(item)" class="text-muted-foreground mt-0.5 text-xs" data-testid="simple-item-subheader">
            {{ itemSubheader(item) }}
          </p>
          <MessageResponse
            v-for="(section, index) in item.sections"
            :key="index"
            :content="linkCitationMarkers(proseOf(section))"
            class="mt-1 text-sm"
            data-testid="simple-item-explanation"
          />
        </li>
      </ol>
    </section>
  </div>
</template>
