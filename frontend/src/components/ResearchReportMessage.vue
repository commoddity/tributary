<script setup lang="ts">
import { computed, ref, toRef } from 'vue'

import CitedAnswer from '@/components/CitedAnswer.vue'
import ComparisonView from '@/components/ComparisonView.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import ContradictionPairs from '@/components/ContradictionPairs.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { ChevronDownIcon } from '@lucide/vue'
import SimpleRetrievalView from '@/components/SimpleRetrievalView.vue'
import TimelineView from '@/components/TimelineView.vue'
import { useTopDownReveal } from '@/composables/useTopDownReveal'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { proseWithoutSections, reportView } from '@/lib/report-view'

const props = defineProps<{
  payload: ResearchTurnPayload
  citations: CitationPayload[]
  /** Markdown prose with [n] markers, already rendered as the turn content. */
  content: string
  /** reveal steps through the report the first time it lands in the transcript. */
  reveal?: boolean
  /** Continue report is in Clarify mode, so the open-threads callout is inert. */
  continueDisabled?: boolean
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
  'show-sources': []
  fullscreen: [citation: CitationPayload]
  'open-continue': []
  'reveal-tick': []
  'reveal-done': []
  'reveal-progress': [value: number]
}>()

const sections = computed(() => props.payload.sections ?? [])
const contradictions = computed(() => props.payload.contradictions ?? [])
const glossary = computed(() => props.payload.glossary ?? [])

const questions = computed(() => props.payload.open_questions ?? [])

const isContinuation = computed(() => Boolean(props.payload.continuation || props.payload.continues))

const reportHeading = computed(() => {
  if (props.payload.compiled) return 'Compiled report'
  if (isContinuation.value) return 'Continued question'
  return 'Research report'
})

const reportNote = computed(() => {
  if (props.payload.compiled) {
    return 'Every report in this thread, in the order it was written, with one shared source list. Nothing here is new.'
  }
  if (isContinuation.value) {
    return 'This answer continues the question above rather than starting a new one. Every claim carries the number of the passage it rests on.'
  }
  return 'Written from the evidence below. Every claim carries the number of the passage it rests on.'
})

const gapCount = computed(() => contradictions.value.length + questions.value.length)
const gapSummary = computed(() => {
  const parts: string[] = []
  if (contradictions.value.length > 0) {
    parts.push(`${contradictions.value.length} disagreement${contradictions.value.length === 1 ? '' : 's'}`)
  }
  if (questions.value.length > 0) {
    parts.push(`${questions.value.length} still open`)
  }
  return parts.join(' · ')
})

const LENS_SUGGESTIONS: Record<string, string> = {
  principal_tension: 'A suggested lens for this follow-up: name the principal tension, without deciding it.',
  both_sides: 'A suggested lens for this follow-up: give each side its own evidence and conditions.',
  what_would_shift: 'A suggested lens for this follow-up: say what evidence would shift the balance.',
  evidence_supports: 'A suggested lens for this follow-up: say what the evidence now supports.',
  remains_to_test: 'A suggested lens for this follow-up: say what still remains to be tested.',
}

function lensHint(lens: string | undefined): string {
  if (!lens) return ''
  return LENS_SUGGESTIONS[lens] ?? ''
}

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
    <Collapsible
      v-if="glossary.length > 0"
      class="border-border rounded-md border text-sm"
      data-testid="research-report-glossary"
    >
      <CollapsibleTrigger
        class="group flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-xs font-medium"
        data-testid="research-report-glossary-trigger"
      >
        <span>Terms ({{ glossary.length }})</span>
        <ChevronDownIcon
          aria-hidden="true"
          class="size-3.5 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
        />
      </CollapsibleTrigger>
      <CollapsibleContent
        class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none"
      >
        <ul class="border-border flex list-disc flex-col gap-1 border-t px-3 py-2 pl-6 text-sm" data-testid="research-report-glossary-list" data-reveal-skip="true">
          <li v-for="entry in glossary" :key="entry.term">
            <span class="font-medium">{{ entry.term }}</span>
            <span class="text-muted-foreground"> — {{ entry.definition }}</span>
          </li>
        </ul>
      </CollapsibleContent>
    </Collapsible>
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
        v-if="payload.continuation || payload.continues"
        class="border-border bg-muted/40 mt-2 rounded-md border-l-2 px-3 py-2 text-sm"
        data-testid="research-report-continues"
      >
        <template v-if="payload.continuation">
          <ul class="flex list-disc flex-col gap-1 pl-4">
            <li data-testid="research-report-continues-question">
              <span class="text-muted-foreground">It continues an earlier answer on</span>
              <span class="font-medium"> {{ payload.continuation.question }}</span>
            </li>
            <li v-if="payload.continuation.summary" data-testid="research-report-continues-summary">
              <span class="text-muted-foreground">That answer concluded:</span>
              {{ payload.continuation.summary }}
            </li>
          </ul>
        </template>
        <p v-else>{{ payload.continues }}</p>
      </div>
    </SectionHeading>

    <div v-if="sections.some((section) => lensHint(section.lens))" class="flex flex-col gap-1">
      <p
        v-for="section in sections.filter((item) => lensHint(item.lens))"
        :key="section.title"
        class="text-muted-foreground text-xs italic"
        data-testid="research-report-lens"
      >
        <span class="font-medium not-italic">{{ section.title }}:</span> {{ lensHint(section.lens) }}
      </p>
    </div>
    <CitedAnswer
      v-if="view === 'prose' && content"
      :content="content"
      :citations="citations"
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

    <SectionHeading
      v-if="contradictions.length > 0"
      title="Where the sources disagree"
      note="Left open on purpose: the passages conflict and neither settles the other."
      data-testid="research-report-disagreements-heading"
    >
      <ContradictionPairs
        class="mt-2"
        :contradictions="contradictions"
        :citations="citations"
        @open="(citation: CitationPayload) => emit('open', citation)"
        @fullscreen="(citation: CitationPayload) => emit('fullscreen', citation)"
      />
    </SectionHeading>

    <div v-if="contradictions.length > 0 || questions.length > 0" class="flex flex-col gap-4">
    <TooltipProvider v-if="gapCount > 0" :ignore-non-keyboard-focus="true">
      <Tooltip>
        <TooltipTrigger as-child>
          <span
            class="inline-flex w-full"
            :tabindex="continueDisabled ? 0 : undefined"
            :aria-label="continueDisabled ? 'Unavailable while Continue report is in Clarify mode' : undefined"
          >
            <button
              type="button"
              class="w-full rounded-lg border px-4 py-3 text-left transition-colors"
              :class="
                continueDisabled
                  ? 'border-border bg-muted/20 cursor-not-allowed opacity-50'
                  : 'gaps-pulse border-sky-300/60 bg-sky-50/50 hover:border-sky-400 dark:border-sky-800/50 dark:bg-sky-950/20 dark:hover:border-sky-700'
              "
              :disabled="continueDisabled"
              data-testid="research-report-gaps-pointer"
              @click="emit('open-continue')"
            >
              <span class="flex items-center justify-between gap-2">
                <span class="font-display text-xs tracking-[0.14em] text-sky-900 uppercase dark:text-sky-200">
                  Open threads to continue
                </span>
                <span class="text-xs font-medium text-sky-900 dark:text-sky-200">Continue research →</span>
              </span>
              <span class="mt-1 block text-xs text-sky-900/80 dark:text-sky-200/80">
                {{ gapSummary }} — open Continue report above the prompt to read them and add them to the next turn.
              </span>
            </button>
          </span>
        </TooltipTrigger>
        <TooltipContent side="top">
          {{
            continueDisabled
              ? 'Unavailable while Continue report is in Clarify mode. Switch it to Research more to open these threads.'
              : 'Open Continue report to read these threads and add them to the next turn.'
          }}
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>

    </div>
  </article>
</template>
