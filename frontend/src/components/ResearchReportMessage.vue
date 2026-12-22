<script setup lang="ts">
import { computed, provide, ref, toRef, watch } from 'vue'
import { useSequentialReveal } from '@/composables/useSequentialReveal'
import { ChevronDownIcon } from '@lucide/vue'

import CitedAnswer from '@/components/CitedAnswer.vue'
import CitationMark from '@/components/CitationMark.vue'
import ComparisonView from '@/components/ComparisonView.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import SimpleRetrievalView from '@/components/SimpleRetrievalView.vue'
import TimelineView from '@/components/TimelineView.vue'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { citationContextKey, citeHref, type CitationContext } from '@/lib/citation-context'
import { proseWithoutSections, reportView, type Revisions } from '@/lib/report-view'

const props = withDefaults(
  defineProps<{
    payload: ResearchTurnPayload
    citations: CitationPayload[]
    /** Markdown prose with [n] markers, already rendered as the turn content. */
    content: string
    /** revisions groups the job's own progress turns. Absent for a job that wrote none. */
    revisions?: Revisions | null
    /** revisionOpen keeps the history unfolded, which a running job wants. */
    revisionOpen?: boolean
    /** reveal steps through the report the first time it lands in the transcript. */
    reveal?: boolean
  }>(),
  { revisions: null, revisionOpen: false },
)

const emit = defineEmits<{
  open: [citation: CitationPayload]
  copy: []
  export: [format: 'markdown' | 'html' | 'epub']
  'reveal-tick': []
  'reveal-done': []
}>()

// The contradiction lines cite too, and a citation is a chip everywhere else in
// the answer. Providing the same context here is what lets CitationMark resolve
// those numbers instead of printing dead brackets.
const context: CitationContext = {
  citations: props.citations,
  open: (citation) => emit('open', citation),
}
provide(citationContextKey, context)

const sections = computed(() => props.payload.sections ?? [])
const contradictions = computed(() => props.payload.contradictions ?? [])

/** sideMarkers lists a contradiction side's citation numbers: its primary one
 * followed by any extra passages the report cited for the same side. */
function sideMarkers(primary: number, extra?: number[]): number[] {
  const out: number[] = []
  for (const n of [primary, ...(extra ?? [])]) {
    if (typeof n === 'number' && n > 0 && !out.includes(n)) out.push(n)
  }
  return out
}
const questions = computed(() => props.payload.open_questions ?? [])

const exportFormats = computed(() => {
  const links = props.payload.exports ?? {}
  return [
    { format: 'markdown' as const, label: 'Markdown', href: links.markdown },
    { format: 'html' as const, label: 'Print / PDF', href: links.html },
    { format: 'epub' as const, label: 'EPUB', href: links.epub },
  ].filter((item) => Boolean(item.href))
})

/** revisedNote explains a report the review loop rewrote. The turn keeps one report per
 * job, so without it a reader who saw the earlier text cannot tell it was replaced. */
const revisedNote = computed(() => {
  const revision = props.payload.revision ?? 1
  if (revision <= 1) return ''
  return `Version ${revision} of this report. Its own review found more to read after each pass, so the report was rewritten; this is the final version.`
})

/** view is the shape the method asked for. A survey keeps the prose it has always had. */
const view = computed(() => reportView(props.payload))

const prose = computed(() => proseWithoutSections(props.payload))

/** revisionHead is the block's one-line summary: how many rounds, how many still open. */
const revisionHead = computed(() => {
  const revisions = props.revisions
  if (!revisions || revisions.rounds <= 0) return ''
  const rounds = revisions.rounds === 1 ? '1 round' : `${revisions.rounds} rounds`
  if (revisions.unresolved.length === 0) return `${rounds} · nothing left open`
  return `${rounds} · ${revisions.unresolved.length} open`
})

const unresolvedItems = computed(() => props.revisions?.unresolved ?? [])

/** revisionShown owns the disclosure's state: a one-way :open prop made the
 * trigger inert, emitting update:open without changing it. Starts from the
 * prop, following it when a running job starts or stops. */
const revisionShown = ref(props.revisionOpen)
watch(
  () => props.revisionOpen,
  (open) => {
    revisionShown.value = open
  },
)

const hasPreamble = computed(
  () =>
    Boolean(props.payload.continues) ||
    revisedNote.value !== '' ||
    Boolean(props.payload.partial) ||
    (props.payload.unanswered?.length ?? 0) > 0,
)

const revealBlocks = computed(() => {
  const keys: ('preamble' | 'result' | 'tail')[] = []
  if (hasPreamble.value || revisionHead.value !== '') keys.push('preamble')
  keys.push('result')
  if (
    (contradictions.value.length > 0 && view.value !== 'comparison') ||
    questions.value.length > 0 ||
    exportFormats.value.length > 0
  ) {
    keys.push('tail')
  }
  return keys
})

const revealEnabled = toRef(() => props.reveal === true)
const sectionCount = computed(() => revealBlocks.value.length)
const sequential = useSequentialReveal(revealEnabled, sectionCount)

function blockIndex(key: (typeof revealBlocks.value)[number]): number {
  return revealBlocks.value.indexOf(key)
}

function blockVisible(key: (typeof revealBlocks.value)[number]): boolean {
  const index = blockIndex(key)
  return index === -1 || sequential.visible(index)
}

function finishBlock(key: (typeof revealBlocks.value)[number]) {
  const index = blockIndex(key)
  if (index === -1) return
  sequential.completeSection(index)
  emit('reveal-tick')
}

watch(
  () => sequential.step.value,
  (step) => {
    if (!props.reveal) return
    const key = revealBlocks.value[step]
    if (key === 'preamble') {
      window.setTimeout(() => finishBlock('preamble'), 500)
      return
    }
    if (key === 'result') {
      window.setTimeout(() => finishBlock('result'), 900)
      return
    }
    if (key === 'tail') {
      window.setTimeout(() => finishBlock('tail'), 500)
    }
  },
  { immediate: true },
)

watch(
  () => sequential.done.value,
  (complete) => {
    if (complete && props.reveal) emit('reveal-done')
  },
)
</script>

<template>
  <article class="flex min-w-0 flex-col gap-4" data-testid="research-report">
    <div v-if="blockVisible('preamble')" class="plan-reveal-block flex flex-col gap-4">
    <!-- A continuation says so before it says anything else. Two reports in one
         thread otherwise open the same way, and a reader who scrolls back cannot
         tell that the second answers a narrower question than the first. -->
    <div
      v-if="payload.continues"
      class="border-border bg-muted/40 rounded-md border-l-2 px-3 py-2 text-sm"
      data-testid="research-report-continues"
    >
      {{ payload.continues }}
    </div>

    <p
      v-if="revisedNote !== ''"
      class="border-border bg-muted/40 rounded-md border-l-2 px-3 py-2 text-sm"
      data-testid="research-report-revision"
    >
      {{ revisedNote }}
    </p>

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

    <!-- A report's history follows the report, not the clock. The row keeps its
         earlier created_at, so revision lines written after it render below the
         prose they explain; grouping them above is what fixes an order no
         timestamp can. Open while the job is still working, because a reader
         watching it revise wants to see the rounds. -->
      <Collapsible
      v-if="revisionHead !== ''"
      v-model:open="revisionShown"
      data-testid="research-report-revisions"
      class="border-border bg-muted/40 rounded-md border px-3 py-2"
    >
      <CollapsibleTrigger
        class="group focus-visible:ring-ring/50 flex w-full items-start gap-2 text-left focus-visible:ring-2 focus-visible:outline-none"
        data-testid="research-report-revisions-trigger"
      >
        <ChevronDownIcon
          aria-hidden="true"
          class="text-muted-foreground mt-0.5 size-4 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
        />
        <span class="min-w-0 flex-1 text-sm">
          How this report was revised
          <span class="text-muted-foreground">· {{ revisionHead }}</span>
        </span>
      </CollapsibleTrigger>
      <CollapsibleContent
        class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none"
      >
        <ul class="text-muted-foreground mt-2 list-disc pl-5 text-sm">
          <li
            v-for="item in unresolvedItems"
            :key="item"
            data-testid="research-report-revision-item"
          >
            {{ item }}
          </li>
        </ul>
      </CollapsibleContent>
    </Collapsible>
    </div>

    <div v-if="blockVisible('result')" class="plan-reveal-block flex flex-col gap-4">
    <!-- The report itself needs a heading of its own: the cited-works block sits
         directly above the prose, so without one the first thing under the plan
         card looks like a source list rather than the start of an answer. -->
    <SectionHeading
      :title="payload.compiled ? 'Compiled report' : 'Research result'"
      :note="
        payload.compiled
          ? 'Every report in this thread, in the order it was written, with one shared source list. Nothing here is new.'
          : 'Written from the evidence below. Every claim carries the number of the passage it rests on.'
      "
    />

    <CitedAnswer
      v-if="view === 'prose' && content"
      :content="content"
      :citations="citations"
      @open="(citation: CitationPayload) => emit('open', citation)"
      @copy="emit('copy')"
    />

    <!-- A shaped view draws the sections itself, so only the words outside them
         come through here: the summary and the synthesis. CitedAnswer is kept even
         when those are empty, because the copy action and the cited-works list live
         in it and its copy emits the whole report, not just this prose. -->
    <template v-else-if="view !== 'prose'">
      <CitedAnswer
        :content="prose"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
        @copy="emit('copy')"
      />
      <ComparisonView
        v-if="view === 'comparison'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
      />
      <TimelineView
        v-else-if="view === 'timeline'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
      />
      <SimpleRetrievalView
        v-else-if="view === 'simple'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
      />
    </template>

    <p v-if="sections.length === 0" class="text-muted-foreground text-sm">
      The report has no sections yet.
    </p>
    </div>

    <div v-if="blockVisible('tail')" class="plan-reveal-block flex flex-col gap-4">
    <SectionHeading
      v-if="contradictions.length > 0 && view !== 'comparison'"
      title="Where the sources disagree"
      note="Left open on purpose: the passages conflict and neither settles the other."
    >
      <!-- The numbers are chips, like every other citation in the answer. Printed
           as plain text they were the only citations on the page that opened
           nothing, which made a disagreement look unciteable. -->
      <ul class="mt-2 flex flex-col gap-2 text-sm" data-testid="research-report-contradictions">
        <li v-for="(item, index) in contradictions" :key="index">
          <span>{{ item.claim_a }}</span>
          <CitationMark v-for="n in sideMarkers(item.evidence_a, item.extra_a)" :key="`a-${n}`" :href="citeHref(n)" />
          <span> — against: {{ item.claim_b }}</span>
          <CitationMark
            v-for="n in sideMarkers(item.evidence_b, item.extra_b)"
            :key="`b-${n}`"
            :href="citeHref(n)"
          />
          <span v-if="item.note" class="text-muted-foreground block text-xs italic">{{ item.note }}</span>
        </li>
      </ul>
    </SectionHeading>

    <SectionHeading
      v-if="questions.length > 0"
      title="Still open"
      note="Questions this pass could not answer with the sources it read."
    >
      <ul class="mt-2 list-disc pl-5 text-sm">
        <li v-for="question in questions" :key="question">{{ question }}</li>
      </ul>
    </SectionHeading>

    <div v-if="exportFormats.length > 0" class="border-t pt-4" data-testid="research-report-exports">
      <p class="text-muted-foreground mb-2 text-xs italic">Take the report with you.</p>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="item in exportFormats"
          :key="item.format"
          type="button"
          class="border-input hover:bg-muted rounded-md border px-3 py-1 text-xs"
          @click="emit('export', item.format)"
        >
          {{ item.label }}
        </button>
      </div>
    </div>
    </div>
  </article>
</template>
