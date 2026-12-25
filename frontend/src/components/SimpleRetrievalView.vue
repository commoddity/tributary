<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { formatAuthors, formatDate } from '@/lib/citation-display'
import { citationContextKey, citeHref, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { sourceHref } from '@/lib/reader-url'
import {
  readDisagreements,
  simpleRetrievalGroups,
  type ReportSection,
  type SimpleRetrievalItem,
} from '@/lib/report-view'
import CitationMark from '@/components/CitationMark.vue'

const props = defineProps<{
  payload: ResearchTurnPayload
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
}>()

const context: CitationContext = {
  get citations() {
    return props.citations
  },
  open: (citation) => emit('open', citation),
}
provide(citationContextKey, context)

const grouped = computed(() => simpleRetrievalGroups(props.payload.sections ?? [], props.citations))

const groups = computed(() => [
  { key: 'books', label: 'Books', items: grouped.value.books },
  { key: 'articles', label: 'Articles', items: grouped.value.articles },
].filter((group) => group.items.length > 0))

const contradictions = computed(() => props.payload.contradictions ?? [])
const openQuestions = computed(() => props.payload.open_questions ?? [])
const disagreements = computed(() => readDisagreements(contradictions.value, props.citations))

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

function sideMarkers(primary: number, extra?: number[]): number[] {
  const out: number[] = []
  for (const n of [primary, ...(extra ?? [])]) {
    if (typeof n === 'number' && n > 0 && !out.includes(n)) out.push(n)
  }
  return out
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
                class="border-border bg-muted text-muted-foreground inline-flex items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium tabular-nums"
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

    <SectionHeading
      v-if="contradictions.length > 0"
      title="Where the works disagree"
      note="Left open on purpose: the passages conflict and neither settles the other."
      data-testid="simple-disagreements-heading"
    >
      <ul class="mt-2 flex flex-col gap-2 text-sm" data-testid="simple-disagreements">
        <li
          v-for="(item, index) in contradictions"
          :key="index"
          class="rounded-md border border-border bg-muted/30 px-3 py-2"
          data-testid="simple-disagreement"
        >
          <p class="font-medium">
            {{ disagreements[index]?.work || 'A work' }} and
            {{ disagreements[index]?.otherWork || 'another work' }} disagree
          </p>
          <p class="mt-1">
            {{ item.claim_a }}
            <CitationMark v-for="n in sideMarkers(item.evidence_a, item.extra_a)" :key="`a-${n}`" :href="citeHref(n)" />
          </p>
          <p class="mt-1">
            {{ item.claim_b }}
            <CitationMark v-for="n in sideMarkers(item.evidence_b, item.extra_b)" :key="`b-${n}`" :href="citeHref(n)" />
          </p>
          <p v-if="item.note" class="text-muted-foreground mt-1 text-xs italic">{{ item.note }}</p>
        </li>
      </ul>
    </SectionHeading>

    <SectionHeading
      v-if="openQuestions.length > 0"
      title="Still open"
      note="Questions this answer could not settle with the works it read."
      data-testid="simple-open-questions-heading"
    >
      <ul class="mt-2 flex flex-col gap-1.5 text-sm" data-testid="simple-open-questions">
        <li v-for="(question, index) in openQuestions" :key="index">
          {{ question }}
        </li>
      </ul>
    </SectionHeading>
  </div>
</template>
