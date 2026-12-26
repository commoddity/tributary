<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { BookOpenIcon, DownloadIcon } from '@lucide/vue'

import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { formatAuthors, formatDate, isFileLink } from '@/lib/citation-display'
import { kindBadgeClass, kindName } from '@/lib/kind-label'
import { citationContextKey, citeHref, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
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
  fullscreen: [citation: CitationPayload]
}>()

const context: CitationContext = {
  get citations() {
    return props.citations
  },
  open: (citation) => emit('open', citation),
  fullscreen: (citation) => emit('fullscreen', citation),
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

function downloadItem(item: SimpleRetrievalItem) {
  const href = (item.citation?.source_link ?? '').trim()
  if (!href) return
  const a = document.createElement('a')
  a.href = href
  a.rel = 'noopener noreferrer'
  a.download = ''
  a.click()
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
      <ol class="mt-2 flex list-none flex-col gap-2 text-sm" data-testid="simple-list">
        <li v-for="item in group.items" :key="item.title" data-testid="simple-item">
          <div
            role="button"
            tabindex="0"
            class="border-border bg-background hover:border-foreground/40 hover:bg-muted/40 focus-visible:ring-ring/50 flex cursor-pointer flex-col gap-1 rounded-lg border p-3 transition-colors focus-visible:ring-2 focus-visible:outline-none"
            data-testid="simple-item-card"
            @click="openItem(item)"
            @keydown.enter.prevent="openItem(item)"
            @keydown.space.prevent="openItem(item)"
          >
            <div class="flex items-start justify-between gap-2">
              <span class="min-w-0 flex-1">
                <span class="font-medium" data-testid="simple-item-title">{{ item.title }}</span>
              </span>
              <span class="flex shrink-0 items-center gap-2">
                <span
                  v-if="item.citation?.kind"
                  class="inline-flex items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium"
                  :class="kindBadgeClass(item.citation.kind)"
                  data-testid="simple-item-kind"
                >
                  {{ kindName(item.citation.kind) }}
                </span>
                <span
                  v-if="itemDate(item)"
                  class="border-border bg-muted text-muted-foreground inline-flex items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium tabular-nums"
                  data-testid="simple-item-date"
                >
                  {{ itemDate(item) }}
                </span>
              </span>
            </div>
            <p v-if="itemSubheader(item)" class="text-muted-foreground text-xs" data-testid="simple-item-subheader">
              {{ itemSubheader(item) }}
            </p>
            <MessageResponse
              v-for="(section, index) in item.sections"
              :key="index"
              :content="linkCitationMarkers(proseOf(section))"
              class="mt-1 text-sm"
              data-testid="simple-item-explanation"
            />
            <div class="mt-1 flex flex-wrap items-center gap-1" data-simple-actions @click.stop @keydown.stop>
              <button
                type="button"
                class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                aria-label="Show in context"
                data-testid="simple-item-context"
                @click="openItem(item)"
              >
                <BookOpenIcon aria-hidden="true" class="size-3.5" />
                <span>Show in Context</span>
              </button>
              <ExternalLinkButton
                v-if="canonicalHref(item)"
                :href="canonicalHref(item)"
                class="shrink-0"
                testid="simple-item-canonical"
              />
              <button
                v-if="item.citation?.source_link && isFileLink(item.citation.source_link)"
                type="button"
                class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                aria-label="Download the file"
                data-testid="simple-item-download"
                @click="downloadItem(item)"
              >
                <DownloadIcon aria-hidden="true" class="size-3.5" />
                <span>Download</span>
              </button>
            </div>
          </div>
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
