<script setup lang="ts">
import { computed } from 'vue'

import { footnoteOf, sourceLine, exportURL, type ResearchReport } from '@/lib/research'

const props = defineProps<{ report: ResearchReport; jobId?: string }>()

const sections = computed(() => props.report.sections ?? [])
const synthesis = computed(() => props.report.synthesis ?? [])
const contradictions = computed(() => props.report.contradictions ?? [])
const questions = computed(() => props.report.open_questions ?? [])
const sources = computed(() => props.report.sources ?? [])
</script>

<template>
  <article class="flex flex-col gap-6">
    <p v-if="report.partial" class="border-destructive/40 text-destructive rounded-md border px-3 py-2 text-sm" role="status" data-testid="report-partial">
      Partial report: the job reached its budget before every section was finished.
    </p>
    <p v-if="report.summary" class="text-sm leading-relaxed">{{ report.summary }}</p>

    <div v-if="props.jobId" class="flex flex-wrap gap-2" data-testid="report-exports">
      <a :href="exportURL(props.jobId, 'md')" class="border-input rounded-md border px-2 py-1 text-xs" download>Markdown</a>
      <a :href="exportURL(props.jobId, 'html')" target="_blank" rel="noopener" class="border-input rounded-md border px-2 py-1 text-xs">
        Print page
      </a>
      <a :href="exportURL(props.jobId, 'epub')" class="border-input rounded-md border px-2 py-1 text-xs" download>EPUB</a>
    </div>

    <section v-for="section in sections" :key="section.id">
      <h3 class="font-display text-base">{{ section.title }}</h3>
      <p v-for="(block, i) in section.blocks" :key="i" class="mt-2 text-sm leading-relaxed">
        {{ block.text }}
        <a
          v-for="n in block.footnotes"
          :key="n"
          :href="`#footnote-${n}`"
          class="text-muted-foreground ml-1 align-super text-xs no-underline hover:underline"
          :aria-label="`Footnote ${n}`"
          >[{{ n }}]</a
        >
      </p>
    </section>

    <section v-if="synthesis.length > 0">
      <h3 class="font-display text-base">Synthesis</h3>
      <p v-for="(block, i) in synthesis" :key="i" class="mt-2 text-sm leading-relaxed">
        {{ block.text }}
        <a
          v-for="n in block.footnotes"
          :key="n"
          :href="`#footnote-${n}`"
          class="text-muted-foreground ml-1 align-super text-xs no-underline hover:underline"
          :aria-label="`Footnote ${n}`"
          >[{{ n }}]</a
        >
      </p>
    </section>

    <section v-if="contradictions.length > 0" data-testid="report-contradictions">
      <h3 class="font-display text-base">Contradictions</h3>
      <ul class="mt-2 flex flex-col gap-2 text-sm">
        <li v-for="(item, i) in contradictions" :key="i">
          {{ item.claim_a }} <a :href="`#footnote-${item.evidence_a}`" :aria-label="`Footnote ${item.evidence_a}`">[{{ item.evidence_a }}]</a>
          — against: {{ item.claim_b }}
          <a :href="`#footnote-${item.evidence_b}`" :aria-label="`Footnote ${item.evidence_b}`">[{{ item.evidence_b }}]</a>
          <span v-if="item.note" class="text-muted-foreground"> — {{ item.note }}</span>
        </li>
      </ul>
    </section>

    <section v-if="questions.length > 0">
      <h3 class="font-display text-base">Open questions</h3>
      <ul class="mt-2 list-disc pl-5 text-sm">
        <li v-for="question in questions" :key="question">{{ question }}</li>
      </ul>
    </section>

    <section v-if="sources.length > 0" data-testid="report-sources">
      <h3 class="font-display text-base">Sources</h3>
      <ol class="mt-2 flex flex-col gap-2 text-sm">
        <li v-for="source in sources" :id="`footnote-${source.n}`" :key="source.n">
          <span class="text-muted-foreground">[{{ source.n }}]</span>
          {{ sourceLine(source) }}
          <span v-if="source.truncated" class="text-muted-foreground"> (section supplied in part)</span>
          <a v-if="source.deep_link" :href="source.deep_link" class="ml-1 underline">Read</a>
          <template v-else-if="footnoteOf(report, source.n)?.source_link">
            <a :href="source.source_link" class="ml-1 underline">Open original</a>
          </template>
          <blockquote v-if="source.quote" class="text-muted-foreground mt-1 border-l pl-2 text-xs">
            {{ source.quote }}
          </blockquote>
        </li>
      </ol>
    </section>
  </article>
</template>
