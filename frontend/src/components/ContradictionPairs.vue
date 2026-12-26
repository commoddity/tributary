<script setup lang="ts">
import type { CitationPayload } from '@/lib/api'
import type { ReportContradiction } from '@/lib/report-view'
import { citationContextKey, citeHref, type CitationContext } from '@/lib/citation-context'
import { provide } from 'vue'
import CitationMark from '@/components/CitationMark.vue'

const props = defineProps<{
  contradictions: ReportContradiction[]
  citations: CitationPayload[]
  /** heading, when given, names each pair; the report leaves it to the work names. */
  heading?: (index: number) => string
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

function sideMarkers(primary: number, extra?: number[]): number[] {
  const out: number[] = []
  for (const n of [primary, ...(extra ?? [])]) {
    if (typeof n === 'number' && n > 0 && !out.includes(n)) out.push(n)
  }
  return out
}

function titleOf(n: number): string {
  return (props.citations.find((item) => item.n === n)?.title ?? '').trim()
}

function pairHeading(item: ReportContradiction): string {
  if (props.heading) return props.heading(props.contradictions.indexOf(item))
  const a = titleOf(item.evidence_a)
  const b = titleOf(item.evidence_b)
  if (a !== '' && b !== '' && a !== b) return `${a} and ${b} disagree`
  if (a !== '') return `A disagreement in ${a}`
  return 'The works disagree'
}
</script>

<template>
  <ul class="flex flex-col gap-2" data-testid="contradiction-list">
    <li
      v-for="(item, index) in contradictions"
      :key="index"
      class="border-border bg-muted/30 rounded-md border px-3 py-2"
      data-testid="contradiction-pair"
    >
      <p class="font-medium text-foreground/90">{{ pairHeading(item) }}</p>
      <div class="mt-2 grid gap-2 sm:grid-cols-2">
        <div class="rounded border border-emerald-300/70 bg-emerald-50/50 px-2.5 py-1.5 dark:border-emerald-700/60 dark:bg-emerald-950/30">
          <p class="text-[10px] font-semibold tracking-[0.12em] text-emerald-800/80 uppercase dark:text-emerald-300/80">The claim</p>
          <p class="mt-0.5">
            <span>{{ item.claim_a }}</span>
            <CitationMark v-for="n in sideMarkers(item.evidence_a, item.extra_a)" :key="`a-${n}`" :href="citeHref(n)" />
          </p>
        </div>
        <div class="rounded border border-red-300/60 bg-red-50/40 px-2.5 py-1.5 dark:border-red-800/50 dark:bg-red-950/20">
          <p class="text-[10px] font-semibold tracking-[0.12em] text-red-800/80 uppercase dark:text-red-300/80">Against</p>
          <p class="mt-0.5">
            <span>{{ item.claim_b }}</span>
            <CitationMark v-for="n in sideMarkers(item.evidence_b, item.extra_b)" :key="`b-${n}`" :href="citeHref(n)" />
          </p>
        </div>
      </div>
      <p v-if="item.note" class="text-muted-foreground mt-2 text-xs italic">{{ item.note }}</p>
    </li>
  </ul>
</template>
