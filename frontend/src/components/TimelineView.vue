<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import SectionHeading from '@/components/SectionHeading.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { formatDate } from '@/lib/citation-display'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import {
  axisOutOfOrder,
  groupByWork,
  rangeOver,
  type ReportSection,
  type WorkColumn,
} from '@/lib/report-view'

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

const columns = computed<WorkColumn[]>(() => groupByWork(props.payload.sections ?? []))

/** Ranges are read from each column's own sections, so a period split across two
 * sections gets one range over both and never a neighbour's date. */
const periods = computed(() =>
  columns.value.map((column) => ({
    column,
    range: rangeOver(column.sections, props.citations),
  })),
)

const outOfOrder = computed(() => axisOutOfOrder(periods.value.map((p) => p.range)))

const openQuestions = computed(() => props.payload.open_questions ?? [])

function proseOf(section: ReportSection): string {
  return section.blocks.map((block) => block.text).join('\n\n')
}

function isOutOfOrder(column: WorkColumn): boolean {
  return outOfOrder.value.includes(column.work)
}

/** rangeText states what this period's own evidence says, never an inferred date. */
function rangeText(range: { earliest: string; latest: string; dated: boolean } | undefined): string {
  if (!range || !range.dated) return 'No date stated in its evidence'
  const from = formatDate(range.earliest)
  const to = formatDate(range.latest)
  if (from === to) return from
  return `${from} — ${to}`
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4" data-testid="timeline-view">
    <div class="border-t pt-4">
      <h3 class="font-display text-xs tracking-[0.14em] uppercase">In the order you set</h3>
      <p class="text-muted-foreground mt-1 text-xs italic">
        Each period keeps the position the plan gave it. The dates are the ones its own evidence
        states; a period whose evidence carries none says so rather than being dated by guesswork.
      </p>
    </div>

    <!-- A vertical spine rather than period columns side by side: the order is the
         thing being shown, and a horizontal axis needs a scroll on a phone that
         hides exactly that. -->
    <ol class="relative flex flex-col gap-5 pl-6" data-testid="timeline-periods">
      <div class="bg-border absolute top-2 bottom-2 left-1.5 w-px" aria-hidden="true" />
      <li
        v-for="item in periods"
        :key="item.column.work"
        data-testid="timeline-period"
        class="relative min-w-0"
      >
        <span
          class="bg-foreground absolute top-2 -left-[1.15rem] size-2 rounded-full"
          aria-hidden="true"
        />
        <h4
          class="font-display text-sm tracking-[0.08em] uppercase"
          data-testid="timeline-period-name"
        >
          {{ item.column.work }}
        </h4>
        <p class="text-muted-foreground mt-0.5 text-xs" data-testid="timeline-period-range">
          {{ rangeText(item.range) }}
        </p>
        <p
          v-if="isOutOfOrder(item.column)"
          class="border-border bg-muted/40 mt-2 rounded-md border-l-2 px-2 py-1 text-xs"
          data-testid="timeline-period-out-of-order"
          role="note"
        >
          Its evidence is dated before the period above it. The order is the plan's, so it stays
          here and the disagreement is shown.
        </p>

        <div class="mt-2 flex min-w-0 flex-col gap-3" data-testid="timeline-period-prose">
          <MessageResponse
            v-for="(section, at) in item.column.sections"
            :key="at"
            :content="linkCitationMarkers(proseOf(section))"
            class="text-sm"
          />
        </div>
      </li>
    </ol>

    <SectionHeading
      v-if="openQuestions.length > 0"
      title="Periods the evidence leaves open"
      note="Questions and gaps these periods could not answer from the evidence."
      data-testid="timeline-open-questions-heading"
    >
      <ul class="mt-2 flex flex-col gap-1.5 text-sm" data-testid="timeline-open-questions">
        <li v-for="(question, index) in openQuestions" :key="index">
          {{ question }}
        </li>
      </ul>
    </SectionHeading>
  </div>
</template>
