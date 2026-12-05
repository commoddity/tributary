<script setup lang="ts">
import { computed } from 'vue'

import CitedAnswer from '@/components/CitedAnswer.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'

/**
 * A finished research report, read as a chat answer.
 *
 * The page is the argument; the citations are the audit layer. Reusing
 * CitedAnswer means the same chips, the same popover and the same "Read …"
 * line a chat answer gets, so a report does not invent a second reading
 * experience. A report that could not fill a sub-question says so first,
 * because a thin report that looks complete is worse than one that admits it.
 */
const props = defineProps<{
  payload: ResearchTurnPayload
  citations: CitationPayload[]
  /** Markdown prose with [n] markers, already rendered as the turn content. */
  content: string
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  copy: []
}>()

const sections = computed(() => props.payload.sections ?? [])
const contradictions = computed(() => props.payload.contradictions ?? [])
const questions = computed(() => props.payload.open_questions ?? [])

const exportLinks = computed(() => {
  const links = props.payload.exports ?? {}
  return [
    { label: 'Markdown', href: links.markdown, download: true },
    { label: 'Print / PDF', href: links.html, download: false },
    { label: 'EPUB', href: links.epub, download: true },
  ].filter((link) => Boolean(link.href))
})

function marker(n: number): string {
  return `[${n}]`
}
</script>

<template>
  <article class="flex min-w-0 flex-col gap-4" data-testid="research-report">
    <p
      v-if="payload.partial"
      class="border-destructive/40 text-destructive rounded-md border px-3 py-2 text-sm"
      role="status"
    >
      This report was cut short: the job reached its budget before every section was finished.
    </p>
    <p
      v-if="payload.unanswered && payload.unanswered.length > 0"
      class="border-border text-muted-foreground rounded-md border px-3 py-2 text-sm"
      data-testid="research-report-unanswered"
    >
      The corpus did not yield a usable passage for:
      <span v-for="(item, index) in payload.unanswered" :key="item">
        {{ item }}<span v-if="index < payload.unanswered.length - 1">; </span>
      </span>
    </p>

    <CitedAnswer
      v-if="content"
      :content="content"
      :citations="citations"
      @open="(citation: CitationPayload) => emit('open', citation)"
      @copy="emit('copy')"
    />

    <section v-if="contradictions.length > 0" data-testid="research-report-contradictions">
      <h3 class="text-sm font-semibold">Where the sources disagree</h3>
      <ul class="mt-2 flex flex-col gap-2 text-sm">
        <li v-for="(item, index) in contradictions" :key="index">
          {{ item.claim_a }} {{ marker(item.evidence_a) }} — against: {{ item.claim_b }}
          {{ marker(item.evidence_b) }}<span v-if="item.note"> ({{ item.note }})</span>
        </li>
      </ul>
    </section>

    <section v-if="questions.length > 0">
      <h3 class="text-sm font-semibold">Still open</h3>
      <ul class="mt-2 list-disc pl-5 text-sm">
        <li v-for="question in questions" :key="question">{{ question }}</li>
      </ul>
    </section>

    <div v-if="exportLinks.length > 0" class="flex flex-wrap gap-2" data-testid="research-report-exports">
      <a
        v-for="link in exportLinks"
        :key="link.label"
        :href="link.href"
        :download="link.download ? '' : undefined"
        :target="link.download ? undefined : '_blank'"
        :rel="link.download ? undefined : 'noopener'"
        class="border-input hover:bg-muted rounded-md border px-3 py-1 text-xs"
      >
        {{ link.label }}
      </a>
    </div>
    <p v-if="sections.length === 0" class="text-muted-foreground text-sm">
      The report has no sections yet.
    </p>
  </article>
</template>
