<script setup lang="ts">
import { computed, ref, toRef } from 'vue'

import CitedAnswer from '@/components/CitedAnswer.vue'
import ComparisonView from '@/components/ComparisonView.vue'
import ResearchReportGaps from '@/components/ResearchReportGaps.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import SimpleRetrievalView from '@/components/SimpleRetrievalView.vue'
import TimelineView from '@/components/TimelineView.vue'
import { useTopDownReveal } from '@/composables/useTopDownReveal'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import type { ContinueTarget } from '@/lib/follow-up-aims'
import {
  groupByWork,
  placeDisagreements,
  proseWithoutSections,
  readDisagreements,
  reportView,
} from '@/lib/report-view'
import { parseContinuePrompt, parseContinuesSentence, researchReportHeading } from '@/lib/continue-prompt'

const props = defineProps<{
  payload: ResearchTurnPayload
  citations: CitationPayload[]
  /** Markdown prose with [n] markers, already rendered as the turn content. */
  content: string
  /** reveal steps through the report the first time it lands in the transcript. */
  reveal?: boolean
  /** Continue report is in Clarify mode, so the gap cards are inert. */
  continueDisabled?: boolean
  /** round is this report's place in the thread, starting at 1. */
  round?: number
  /** asked is the follow-up question when the stored payload has no asked field. */
  asked?: string
  stagedAims?: string[]
  editedQuestions?: Record<string, string>
  dismissedQuestions?: string[]
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  'show-sources': []
  fullscreen: [citation: CitationPayload]
  'open-continue': [target?: ContinueTarget]
  'reveal-tick': []
  'reveal-done': []
  'reveal-progress': [value: number]
}>()

const sections = computed(() => props.payload.sections ?? [])
const contradictions = computed(() => props.payload.contradictions ?? [])
const questions = computed(() => props.payload.open_questions ?? [])
const reportContradictions = computed(() => {
  if (reportView(props.payload) !== 'comparison') return contradictions.value
  const placement = placeDisagreements(
    readDisagreements(contradictions.value, props.citations),
    groupByWork(props.payload.sections ?? []),
  )
  return contradictions.value.filter((item) =>
    placement.unplaced.some(
      (pair) => pair.evidence === item.evidence_a && pair.otherEvidence === item.evidence_b,
    ),
  )
})
const visibleQuestions = computed(() => {
  const dismissed = props.dismissedQuestions ?? props.payload.open_questions_dismissed ?? []
  return questions.value.filter((question) => !dismissed.includes(question))
})

const isContinuation = computed(() => Boolean(props.payload.continuation || props.payload.continues))

const reportHeading = computed(() =>
  researchReportHeading(props.round ?? (isContinuation.value ? 2 : 1), props.payload.compiled === true),
)

const reportNote = computed(() => {
  if (props.payload.compiled) {
    return 'Every report in this thread, in the order it was written, with one shared source list. Nothing here is new.'
  }
  if (isContinuation.value) return ''
  return 'Written from the evidence below. Every claim carries the number of the passage it rests on.'
})

const continuationParts = computed(() => {
  if (props.payload.continuation) {
    return {
      question: props.payload.continuation.question,
      summary: props.payload.continuation.summary ?? '',
      asked: props.payload.continuation.asked || props.asked || '',
    }
  }
  const parsed = parseContinuesSentence(props.payload.continues ?? '')
  if (parsed === null) return null
  return { question: parsed.question, summary: parsed.summary, asked: props.asked ?? '' }
})

const askedBlocks = computed(() => parseContinuePrompt(continuationParts.value?.asked ?? ''))

const askedItems = computed(() => {
  const blocks = askedBlocks.value
  if (blocks === null) {
    const asked = (continuationParts.value?.asked ?? '').trim()
    return asked === '' ? [] : [asked]
  }
  return blocks.flatMap((block) => (block.kind === 'list' ? block.items : [block.text]))
})

/** view is the shape the method asked for. A survey keeps the prose it has always had. */
const view = computed(() => reportView(props.payload))

const prose = computed(() => proseWithoutSections(props.payload))

const hasPreamble = computed(
  () =>
    Boolean(props.payload.continues) || (props.payload.unanswered?.length ?? 0) > 0,
)

const root = ref<HTMLElement | null>(null)
const revealEnabled = toRef(() => props.reveal === true)
const { revealing } = useTopDownReveal(
  revealEnabled,
  root,
  () => emit('reveal-tick'),
  () => emit('reveal-done'),
  undefined,
  undefined,
  (value) => emit('reveal-progress', value),
)
</script>

<template>
  <article
    ref="root"
    class="flex min-w-0 flex-col gap-4"
    data-testid="research-report"
    :class="revealing ? 'answer-reveal' : ''"
  >
    <div v-if="hasPreamble" class="flex flex-col gap-4">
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

    </div>

    <div class="flex flex-col gap-4">
    <!-- The report itself needs a heading of its own: the cited-works block sits
         directly above the prose, so without one the first thing under the plan
         card looks like a source list rather than the start of an answer. -->
    <SectionHeading
      :title="reportHeading"
      :note="reportNote"
      large
      data-testid="research-report-heading"
    >
      <div
        v-if="continuationParts"
        class="border-border bg-muted/40 mt-2 rounded-md border-l-2 px-3 py-2 text-sm"
        data-testid="research-report-continues"
      >
        <ul class="flex list-disc flex-col gap-1 pl-4">
          <li data-testid="research-report-continues-question">
            <span class="text-muted-foreground">Original question:</span>
            <span class="font-medium"> {{ continuationParts.question }}</span>
          </li>
          <li
            v-for="item in askedItems"
            :key="item"
            data-testid="research-report-continues-asked"
          >
            {{ item }}
          </li>
          <li v-if="continuationParts.summary" data-testid="research-report-continues-summary">
            <span class="text-muted-foreground">That report concluded:</span>
            {{ continuationParts.summary }}
          </li>
        </ul>
      </div>
    </SectionHeading>
    <CitedAnswer
      v-if="view === 'prose' && content"
      :content="content"
      :citations="citations"
      hide-notes
      @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      @show-sources="emit('show-sources')"
    />

    <!-- A shaped view draws the sections itself, so only the words outside them
         come through here: the summary and the synthesis. CitedAnswer is kept even
         when those are empty, because the cited-works list lives in it. -->
    <template v-else-if="view !== 'prose'">
      <CitedAnswer
        :content="prose"
        :citations="citations"
        hide-notes
        @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
        @show-sources="emit('show-sources')"
      />
      <ComparisonView
        v-if="view === 'comparison'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      />
      <TimelineView
        v-else-if="view === 'timeline'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      />
      <SimpleRetrievalView
        v-else-if="view === 'simple'"
        :payload="payload"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      />
    </template>

    <p v-if="sections.length === 0" class="text-muted-foreground text-sm">
      The report has no sections yet.
    </p>
    </div>

    <ResearchReportGaps
      v-if="reportContradictions.length > 0"
      mode="notify"
      show="disagreements"
      :contradictions="reportContradictions"
      :questions="[]"
      :citations="citations"
      :method="payload.method"
      :sections="payload.sections ?? []"
      :staged-aims="stagedAims"
      :continue-disabled="continueDisabled"
      @open="(citation: CitationPayload) => emit('open', citation)"
      @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      @open-continue="(target) => emit('open-continue', target)"
    />

    <ResearchReportGaps
      v-if="visibleQuestions.length > 0"
      mode="notify"
      show="questions"
      :contradictions="[]"
      :questions="questions"
      :citations="citations"
      :method="payload.method"
      :staged-aims="stagedAims"
      :edited-questions="editedQuestions ?? payload.open_questions_edited"
      :dismissed-questions="dismissedQuestions ?? payload.open_questions_dismissed"
      :continue-disabled="continueDisabled"
      @open-continue="(target) => emit('open-continue', target)"
    />
  </article>
</template>
