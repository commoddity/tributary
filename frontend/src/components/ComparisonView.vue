<script setup lang="ts">
import { computed, provide } from 'vue'

import { MessageResponse } from '@/components/ai-elements/message'
import ContradictionPairs from '@/components/ContradictionPairs.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import {
  groupByWork,
  placeDisagreements,
  readDisagreements,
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

const placement = computed(() =>
  placeDisagreements(
    readDisagreements(props.payload.contradictions ?? [], props.citations),
    columns.value,
  ),
)

function disagreementsOf(column: WorkColumn) {
  return placement.value.byWork.get(column.work) ?? []
}

function contradictionsOf(column: WorkColumn) {
  return disagreementsOf(column).flatMap((item) => {
    const match = (props.payload.contradictions ?? []).find(
      (pair) => pair.evidence_a === item.evidence && pair.evidence_b === item.otherEvidence,
    )
    return match ? [match] : []
  })
}

/** Renders one section's paragraphs as markdown with its citation markers live. */
function proseOf(section: ReportSection): string {
  return section.blocks.map((block) => block.text).join('\n\n')
}

/** A section title repeats the column heading when the work is the section, so it
 * is shown only where it says something the heading does not. */
function titleOf(column: WorkColumn, section: ReportSection): string {
  return section.title.trim() === column.work.trim() ? '' : section.title
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4" data-testid="comparison-view">
    <SectionHeading
      title="Compared side by side"
      note="One column per work, each stating its own position on the shared claim. The passages are the ones the report cited."
    />

    <!-- A scroll snap rather than a plain grid: on a narrow screen the reader moves
         work to work by swiping, and a work is never half-visible between two. -->
    <div
      class="flex snap-x snap-mandatory flex-col gap-4 md:snap-none md:flex-row md:items-start"
      data-testid="comparison-columns"
    >
      <section
        v-for="column in columns"
        :key="column.work"
        data-testid="comparison-column"
        class="border-border bg-muted/30 min-w-0 flex-1 snap-start rounded-lg border p-4"
      >
        <h4
          class="font-display text-sm tracking-[0.08em] uppercase"
          data-testid="comparison-column-work"
        >
          {{ column.work }}
        </h4>

        <div class="mt-3 flex min-w-0 flex-col gap-3" data-testid="comparison-column-prose">
          <div v-for="(section, index) in column.sections" :key="index" class="min-w-0">
            <p
              v-if="titleOf(column, section)"
              class="text-muted-foreground text-xs italic"
              data-testid="comparison-column-title"
            >
              {{ titleOf(column, section) }}
            </p>
            <MessageResponse
              :content="linkCitationMarkers(proseOf(section))"
              class="text-sm"
            />
          </div>
        </div>

        <div
          v-if="contradictionsOf(column).length > 0"
          class="border-border mt-4 border-t pt-3 text-sm"
          data-testid="comparison-disagreement"
        >
          <ContradictionPairs
            :contradictions="contradictionsOf(column)"
            :citations="citations"
            @open="(citation: CitationPayload) => emit('open', citation)"
            @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
          />
        </div>
      </section>
    </div>
  </div>
</template>
