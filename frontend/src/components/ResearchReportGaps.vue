<script setup lang="ts">
import { computed, provide, ref } from 'vue'
import { PencilIcon, Trash2Icon } from '@lucide/vue'

import CitationMark from '@/components/CitationMark.vue'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, citeHref, type CitationContext } from '@/lib/citation-context'
import { continueReportConfig } from '@/lib/continue-modal-config'
import { agreementSubject, disagreementAim, FOLLOW_UP_AIMS_MAX } from '@/lib/follow-up-aims'
import { readDisagreements, type ReportContradiction, type ReportSection } from '@/lib/report-view'

const props = withDefaults(
  defineProps<{
    contradictions: ReportContradiction[]
    questions: string[]
    citations: CitationPayload[]
    /** method keys the Continue report's copy and disagreement headings. */
    method?: string
    /** sections let a timeline name each side by the period its citation sits in. */
    sections?: ReportSection[]
    stagedAims?: string[]
    aimLimit?: number
    /** edited maps an original question to the reader's rewrite. */
    editedQuestions?: Record<string, string>
    /** dismissed lists questions the reader removed from future work. */
    dismissedQuestions?: string[]
  }>(),
  {
    method: undefined,
    sections: () => [],
    stagedAims: () => [],
    aimLimit: FOLLOW_UP_AIMS_MAX,
    editedQuestions: () => ({}),
    dismissedQuestions: () => [],
  },
)

const visibleQuestions = computed(() =>
  props.questions.filter((question) => !props.dismissedQuestions.includes(question)),
)

function shownQuestion(question: string): string {
  return props.editedQuestions[question] ?? question
}

const editing = ref<string | null>(null)
const draft = ref('')

function startEdit(question: string) {
  editing.value = question
  draft.value = shownQuestion(question)
}

function cancelEdit() {
  editing.value = null
  draft.value = ''
}

function commitEdit(question: string) {
  const next = draft.value.trim()
  editing.value = null
  draft.value = ''
  if (next === '' || next === shownQuestion(question)) return
  emit('edit-question', question, next)
}

const config = computed(() => continueReportConfig(props.method))

/** periodForNumber finds the period a citation explains in a timeline report. */
function periodForNumber(n: number): string {
  for (const section of props.sections) {
    if (section.identity_kind !== 'period') continue
    if (section.blocks.some((block) => block.footnotes.includes(n))) {
      return (section.identity ?? section.title ?? '').trim()
    }
  }
  return ''
}

/** sideNames names each side of a disagreement for the current method. */
function sideNames(item: ReportContradiction): { workA: string; workB: string } {
  if (props.method === 'build-a-timeline') {
    return { workA: periodForNumber(item.evidence_a), workB: periodForNumber(item.evidence_b) }
  }
  const [read] = readDisagreements([item], props.citations)
  return { workA: read?.work ?? '', workB: read?.otherWork ?? '' }
}

/** disagreementHeading is the pair heading a shaped method shows above a contradiction. */
function disagreementHeading(item: ReportContradiction): string {
  if (props.method === 'literature-review' || props.method === undefined) {
    return agreementSubject(item)
  }
  const { workA, workB } = sideNames(item)
  return config.value.pairLabel ? config.value.pairLabel(item, workA, workB) : agreementSubject(item)
}

const emit = defineEmits<{
  'toggle-aim': [aim: string]
  open: [citation: CitationPayload]
  fullscreen: [citation: CitationPayload]
  'edit-question': [from: string, to: string]
  'dismiss-question': [question: string]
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

function disagreementKey(index: number): string {
  return `disagreement-${index}-${agreementSubject(props.contradictions[index]!)}`
}

function disagreementAimAt(index: number): string {
  return disagreementAim(props.contradictions[index]!)
}

function isStaged(aim: string): boolean {
  return props.stagedAims.includes(aim)
}

function aimCapReached(aim: string): boolean {
  return !isStaged(aim) && props.stagedAims.length >= props.aimLimit
}

function toggleDisagreement(index: number) {
  const aim = disagreementAimAt(index)
  if (aimCapReached(aim)) return
  emit('toggle-aim', aim)
}

function toggleQuestion(question: string) {
  if (aimCapReached(question)) return
  emit('toggle-aim', question)
}

const stagedOpenCount = computed(() => props.questions.filter((question) => isStaged(question)).length)
const stagedDisagreementCount = computed(
  () => props.contradictions.filter((_, index) => isStaged(disagreementAimAt(index))).length,
)
</script>

<template>
  <div class="flex flex-col gap-3">
    <section
      v-if="contradictions.length > 0"
      class="rounded-lg border border-border bg-muted/30 px-3 py-2.5"
      data-testid="research-report-disagreements"
    >
      <div class="flex items-baseline justify-between gap-2">
        <h3 class="font-display text-xs tracking-[0.14em] uppercase">
          {{ config.disagreementsHeading }}
        </h3>
        <span
          class="rounded-full border border-border bg-background px-2 py-0.5 text-[11px] font-medium"
        >{{ contradictions.length }}</span>
      </div>
      <p class="text-muted-foreground mt-1 text-xs italic">
        {{ config.disagreementsNote }}
      </p>
      <ul class="mt-3 flex flex-col gap-2 text-sm" data-testid="research-report-contradictions">
        <li
          v-for="(item, index) in contradictions"
          :key="disagreementKey(index)"
          class="cursor-pointer rounded-md border px-3 py-2 transition-colors"
          :class="
            isStaged(disagreementAimAt(index))
              ? 'border-emerald-400 bg-emerald-50/70 dark:border-emerald-700 dark:bg-emerald-950/30'
              : 'border-border bg-background/70 hover:border-foreground/30'
          "
          role="button"
          tabindex="0"
          :aria-pressed="isStaged(disagreementAimAt(index))"
          data-testid="research-report-disagreement"
          @click="toggleDisagreement(index)"
          @keydown.enter.prevent="toggleDisagreement(index)"
          @keydown.space.prevent="toggleDisagreement(index)"
        >
          <div class="flex items-start justify-between gap-2">
            <p class="font-medium text-foreground/90">{{ disagreementHeading(item) }}</p>
            <button
              type="button"
              class="shrink-0 rounded-full border px-2 py-0.5 text-[11px] whitespace-nowrap transition-colors"
              :class="
                isStaged(disagreementAimAt(index))
                  ? 'border-emerald-400 bg-emerald-100 text-emerald-800 dark:border-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-100'
                  : 'border-border text-muted-foreground hover:bg-muted hover:text-foreground'
              "
              :aria-pressed="isStaged(disagreementAimAt(index))"
              :disabled="aimCapReached(disagreementAimAt(index))"
              data-testid="research-report-disagreement-toggle"
              @click.stop="toggleDisagreement(index)"
            >
              {{ isStaged(disagreementAimAt(index)) ? '✓ Added to research' : '+ Add to next research turn' }}
            </button>
          </div>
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
                <CitationMark
                  v-for="n in sideMarkers(item.evidence_b, item.extra_b)"
                  :key="`b-${n}`"
                  :href="citeHref(n)"
                />
              </p>
            </div>
          </div>
          <p v-if="item.note && item.note !== agreementSubject(item)" class="text-muted-foreground mt-2 text-xs italic">
            {{ item.note }}
          </p>
        </li>
      </ul>
    </section>

    <section
      v-if="visibleQuestions.length > 0"
      class="rounded-lg border border-border bg-muted/30 px-3 py-2.5"
      data-testid="research-report-still-open"
    >
      <div class="flex items-baseline justify-between gap-2">
        <h3 class="font-display text-xs tracking-[0.14em] uppercase">{{ config.openQuestionsHeading }}</h3>
        <span
          class="rounded-full border border-border bg-background px-2 py-0.5 text-[11px] font-medium"
        >{{ visibleQuestions.length }}</span>
      </div>
      <p class="text-muted-foreground mt-1 text-xs italic">
        {{ config.openQuestionsNote }}
      </p>
      <ul class="mt-3 flex flex-col gap-2 text-sm" data-testid="research-report-open-questions">
        <li
          v-for="question in visibleQuestions"
          :key="question"
          class="flex cursor-pointer items-start justify-between gap-2 rounded-md border px-3 py-2 transition-colors"
          :class="
            isStaged(question)
              ? 'border-emerald-400 bg-emerald-50/70 dark:border-emerald-700 dark:bg-emerald-950/30'
              : 'border-sky-200 bg-background/70 dark:border-sky-800/60 hover:border-sky-300 dark:hover:border-sky-700'
          "
          role="button"
          tabindex="0"
          :aria-pressed="isStaged(question)"
          data-testid="research-report-open-question"
          @click="toggleQuestion(question)"
          @keydown.enter.prevent="toggleQuestion(question)"
          @keydown.space.prevent="toggleQuestion(question)"
        >
          <div v-if="editing === question" class="flex min-w-0 flex-1 flex-col gap-1.5" @click.stop @keydown.stop>
            <textarea
              v-model="draft"
              rows="2"
              class="bg-background w-full resize-y rounded-md border px-2 py-1 text-sm"
              aria-label="Rewrite this open question"
              data-testid="research-report-open-question-draft"
              @keydown.esc.prevent="cancelEdit"
              @keydown.enter.exact.prevent="commitEdit(question)"
            />
            <div class="flex items-center gap-1">
              <button
                type="button"
                class="rounded-full border border-emerald-400 bg-emerald-100 px-2 py-0.5 text-[11px] whitespace-nowrap text-emerald-800 dark:border-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-100"
                data-testid="research-report-open-question-save"
                @click.stop="commitEdit(question)"
              >
                Save
              </button>
              <button
                type="button"
                class="border-border text-muted-foreground hover:bg-muted hover:text-foreground rounded-full border px-2 py-0.5 text-[11px] whitespace-nowrap"
                data-testid="research-report-open-question-cancel"
                @click.stop="cancelEdit"
              >
                Cancel
              </button>
            </div>
          </div>
          <span v-else class="min-w-0">{{ shownQuestion(question) }}</span>
          <div class="flex shrink-0 items-center gap-1" @click.stop @keydown.stop>
            <button
              type="button"
              class="border-border text-muted-foreground hover:bg-muted hover:text-foreground rounded-full border p-1 transition-colors"
              :aria-label="`Rewrite this open question`"
              data-testid="research-report-open-question-edit"
              @click.stop="startEdit(question)"
            >
              <PencilIcon aria-hidden="true" class="size-3.5" />
            </button>
            <button
              type="button"
              class="rounded-full border border-red-300/70 p-1 text-red-600 transition-colors hover:bg-red-50 hover:text-red-700 dark:border-red-800/60 dark:text-red-400 dark:hover:bg-red-950/40"
              :aria-label="`Remove this open question from future work`"
              data-testid="research-report-open-question-dismiss"
              @click.stop="emit('dismiss-question', question)"
            >
              <Trash2Icon aria-hidden="true" class="size-3.5" />
            </button>
            <button
              type="button"
              class="shrink-0 rounded-full border px-2 py-0.5 text-[11px] whitespace-nowrap transition-colors"
              :class="
                isStaged(question)
                  ? 'border-emerald-400 bg-emerald-100 text-emerald-800 dark:border-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-100'
                  : 'border-border text-muted-foreground hover:bg-muted hover:text-foreground'
              "
              :aria-pressed="isStaged(question)"
              :disabled="aimCapReached(question)"
              data-testid="research-report-open-question-toggle"
              @click.stop="toggleQuestion(question)"
            >
              {{ isStaged(question) ? '✓ Added to research' : '+ Add to next research turn' }}
            </button>
          </div>
        </li>
      </ul>
      <p
        v-if="stagedOpenCount > 0"
        class="text-muted-foreground mt-2 border-t border-border pt-2 text-xs"
        data-testid="research-report-still-open-selected"
      >
        {{ stagedOpenCount }} selected for the next research turn.
      </p>
    </section>
    <p
      v-if="stagedDisagreementCount > 0 || stagedOpenCount > 0"
      class="text-muted-foreground text-xs"
      data-testid="research-report-aims-summary"
    >
      {{ stagedDisagreementCount + stagedOpenCount }} selected for the next research turn<template
        v-if="stagedDisagreementCount > 0 && stagedOpenCount > 0"
      >
        ({{ stagedDisagreementCount }} disagreement{{ stagedDisagreementCount === 1 ? '' : 's' }}, {{ stagedOpenCount }} open)</template>.
    </p>
  </div>
</template>
