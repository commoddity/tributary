<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { CheckIcon, ChevronDownIcon } from '@lucide/vue'

import ResearchPlanCard from '@/components/ResearchPlanCard.vue'
import ResearchTerminalPanel from '@/components/ResearchTerminalPanel.vue'
import ResearchPanelStatus from '@/components/ResearchPanelStatus.vue'
import { methodShowsPlan } from '@/lib/method-label'
import {
  planRowTitle,
  researchLabel,
  reviewRowTitle,
  writingRowTitle,
  type ResearchPlanShape,
  type ResearchProgressFacts,
} from '@/lib/research-narration'

type Passage = { title: string; text: string; authors?: string[]; chunk_id?: number }
type FlowNode = { key: string; title: string; detail: string }

const props = withDefaults(
  defineProps<{
    state: string
    finished?: number
    total?: number
    questions?: string[]
    plan?: ResearchPlanShape | null
    facts?: ResearchProgressFacts | null
    revision?: number
    statusDetail?: string
    statusFlavour?: string
    passages?: Passage[]
    question?: string
    method?: string
    reportFinishing?: boolean
  }>(),
  {
    finished: 0,
    total: 0,
    questions: () => [],
    plan: null,
    facts: null,
    revision: 1,
    statusDetail: '',
    statusFlavour: '',
    passages: () => [],
    question: '',
    method: '',
    reportFinishing: false,
  },
)

const emit = defineEmits<{
  (e: 'collapse-start'): void
  (e: 'phase-settled'): void
  (e: 'plan-toggle', expanded: boolean): void
}>()

const PASSAGE_FLOOR_MS = 6000
const PASSAGE_CEILING_MS = 24000
const PASSAGE_FLIP_MS_PER_CHAR = 95
const PASSAGE_INITIAL_HOLD_MS = 900
const PASSAGE_SCROLL_SMOOTHING = 0.045
const PASSAGE_SPEEDUP = 1.25
const PASSAGE_WAIT_STRETCH = 4
const PASSAGE_WAIT_CEILING_MS = 45000

function reducedMotion(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

const subQuestions = computed(() => {
  const lines = props.questions ?? []
  if (lines.length > 0) return lines
  return props.plan?.sub_questions?.map((sub) => sub.text ?? '') ?? []
})
const subCount = computed(() => Math.max(0, props.total ?? subQuestions.value.length))
const rev = computed(() => Math.max(props.revision ?? 1, 1))

const planTitle = computed(() => planRowTitle(props.plan, subCount.value, props.question))
const writingTitle = (round: number) => writingRowTitle(round, props.plan, subCount.value)
const reviewTitle = (round: number) => reviewRowTitle(round, props.plan)

const subNodes = computed<FlowNode[]>(() => {
  const nodes: FlowNode[] = []
  for (let step = 1; step <= subCount.value; step++) {
    const text = (subQuestions.value[step - 1] ?? '').trim()
    nodes.push({
      key: `sub-${step}`,
      title: `Sub-question ${step}`,
      detail: text !== '' ? text : `Sub-question ${step}`,
    })
  }
  return nodes
})

const COLLAPSE_MS = 960
const SETTLE_MS = 300
const EXPAND_MS = 500
const DWELL_MS = 2500
const CATCHUP_DWELL_FLOOR_MS = 10000
const CATCHUP_DWELL_CEILING_MS = 20000
const CATCHUP_DWELL_PER_CHAR_MS = 1.5
const CATCHUP_DWELL_MAX_LENGTH_MS = 6000
const CATCHUP_DWELL_PER_PASSAGE_MS = 1000
const CATCHUP_DWELL_MAX_PASSAGE_MS = 4000
const CATCHUP_RECENT_PASSAGES = 3

type PhaseMode = 'settled' | 'collapsing' | 'settling' | 'expanding'
type PhaseMorph = 'none' | 'active' | 'settled'
type PhaseMorphKind = 'none' | 'sub' | 'write' | 'review'

const phase = ref({
  activeIndex: 0,
  completedCount: 0,
  mode: 'settled' as PhaseMode,
  /** Which element currently owns the just-finished row: none, the collapsing active
   * panel (active), or the settled green row (settled). */
  morph: 'none' as PhaseMorph,
  morphKind: 'none' as PhaseMorphKind,
  morphIndex: -1,
})

const morphTimers = new Set<ReturnType<typeof setTimeout>>()

const morphHeight = ref('')
const morphOverlayVisible = ref(false)
const morphKeepOverlay = ref(false)
const morphPanelEl = ref<HTMLElement | null>(null)
const morphRowEl = ref<HTMLElement | null>(null)

function clearMorphTimers(): void {
  for (const timer of morphTimers) clearTimeout(timer)
  morphTimers.clear()
  morphOverlayVisible.value = false
  morphKeepOverlay.value = false
}

function captureMorphHeight(): void {
  const panelHeight = morphPanelEl.value?.offsetHeight ?? 0
  morphHeight.value = panelHeight > 0 ? `${panelHeight}px` : ''
}

function animateMorphToRow(): void {
  morphOverlayVisible.value = false
  morphKeepOverlay.value = false
  void nextTick().then(() => {
    void morphRowEl.value?.offsetHeight
    if (phase.value.morph === 'none') return
    morphOverlayVisible.value = true
    const rowHeight = morphRowEl.value?.scrollHeight ?? 0
    if (rowHeight > 0) morphHeight.value = `${rowHeight}px`
  })
}

function scheduleMorph(delay: number, fn: () => void): void {
  const timer = setTimeout(() => {
    morphTimers.delete(timer)
    fn()
  }, delay)
  morphTimers.add(timer)
}

const completedSubsHigh = ref(0)
const queuedCompletedSubs = ref(0)
const lastAdvanceAt = ref(0)
const catchUpMode = ref(false)
let primedForRun = false

function nowMs(): number {
  return typeof performance !== 'undefined' ? performance.now() : Date.now()
}

function seedHarvesting(total: number): void {
  const done = Math.min(completedSubsHigh.value, total)
  const settledRows = Math.min(done, Math.max(total - 1, 0))
  phase.value = {
    activeIndex: settledRows < total ? settledRows : Math.max(total - 1, 0),
    completedCount: settledRows,
    mode: 'settled',
    morph: 'none',
    morphKind: 'none',
    morphIndex: -1,
  }
  primedForRun = true
}

const visibleCompletedCount = computed(() => {
  if (props.state === 'planning') return 0
  if (props.state === 'writing' || props.state === 'reviewing' || props.state === 'done') {
    return subCount.value
  }
  return Math.min(phase.value.completedCount, subCount.value)
})

const hydrated = ref(false)
onMounted(() => {
  requestAnimationFrame(() => {
    hydrated.value = true
  })
})

const collapsing = computed(() => phase.value.mode === 'collapsing')
const settling = computed(() => phase.value.mode === 'settling')
const expanding = computed(() => phase.value.mode === 'expanding')
const morphActive = computed(() => phase.value.morph === 'active')

const phaseWrapState = computed(() => {
  if (props.state === 'planning' && !planningHandoff.value) return 'grid-rows-[1fr] opacity-100'
  if (collapsing.value) return 'grid-rows-[1fr] opacity-100 phase-tint phase-morphing'
  if (settling.value) return 'grid-rows-[1fr] opacity-100 phase-tint phase-settle'
  if (expanding.value) return 'grid-rows-[1fr] opacity-100 phase-expand'
  return 'grid-rows-[1fr] opacity-100'
})

const activeIndex = computed(() => {
  if (props.state === 'planning') return 0
  if (props.state === 'writing' || props.state === 'reviewing') {
    const facts = props.facts
    if (typeof facts?.sub_question_index === 'number' && facts.sub_question_index > 0) {
      return facts.sub_question_index - 1
    }
    if (subCount.value > 0) return 0
  }
  return phase.value.activeIndex
})

function collapseActive(): void {
  const target = phase.value.activeIndex
  if (props.state === 'planning') return
  if (target >= subCount.value) return
  emit('collapse-start')
  if (reducedMotion()) {
    phase.value.completedCount = Math.max(phase.value.completedCount, target + 1)
    phase.value.morphIndex = -1
    phase.value.morph = 'none'
    phase.value.morphKind = 'none'
    morphHeight.value = ''
    finishCollapse()
    return
  }
  captureMorphHeight()
  phase.value.morphIndex = target
  phase.value.morphKind = 'sub'
  phase.value.morph = 'active'
  phase.value.mode = 'collapsing'
  animateMorphToRow()
  scheduleMorph(COLLAPSE_MS, () => {
    phase.value.completedCount = Math.max(phase.value.completedCount, target + 1)
    phase.value.morph = 'settled'
    phase.value.mode = 'settling'
    scheduleMorph(SETTLE_MS, () => {
      finishCollapse()
    })
  })
}

function finishCollapse(): void {
  const next = phase.value.completedCount
  morphHeight.value = ''
  if (next >= subCount.value) {
    phase.value.mode = 'settled'
    phase.value.morph = 'none'
    phase.value.morphKind = 'none'
    phase.value.morphIndex = -1
    morphKeepOverlay.value = false
    lastAdvanceAt.value = nowMs()
    if (props.state !== 'harvesting' && props.state !== 'planning') {
      enterNextPanel()
      return
    }
    emit('phase-settled')
    queueMicrotask(advanceQueue)
    return
  }
  phase.value.activeIndex = next
  phase.value.morph = 'none'
  phase.value.morphKind = 'none'
  phase.value.morphIndex = -1
  morphKeepOverlay.value = true
  phase.value.mode = 'expanding'
  scheduleMorph(EXPAND_MS, () => {
    phase.value.mode = 'settled'
    morphKeepOverlay.value = false
    lastAdvanceAt.value = nowMs()
    emit('phase-settled')
    queueMicrotask(advanceQueue)
  })
}

function enterNextPanel(): void {
  if (reducedMotion()) {
    phase.value.mode = 'settled'
    phase.value.morph = 'none'
    phase.value.morphKind = 'none'
    emit('phase-settled')
    return
  }
  phase.value.mode = 'expanding'
  scheduleMorph(EXPAND_MS, () => {
    phase.value.mode = 'settled'
    phase.value.morph = 'none'
    phase.value.morphKind = 'none'
    phase.value.morphIndex = -1
    lastAdvanceAt.value = nowMs()
    emit('phase-settled')
  })
}

function advanceQueue(): void {
  if (props.state === 'planning') return
  if (phase.value.mode !== 'settled') return
  const activeQueue =
    props.state === 'harvesting'
      ? Math.min(queuedCompletedSubs.value, subCount.value)
      : subCount.value
  const backlog = activeQueue - phase.value.completedCount
  if (backlog > 1) catchUpMode.value = true
  else if (backlog <= 0) catchUpMode.value = false
  if (phase.value.completedCount >= subCount.value) {
    catchUpMode.value = false
    return
  }
  const dwellLeft = dwellForQueue() - (nowMs() - lastAdvanceAt.value)
  if (dwellLeft > 0) {
    scheduleMorph(dwellLeft, advanceQueue)
    return
  }
  if (activeQueue > phase.value.completedCount) {
    collapseActive()
  }
}

watch(
  [() => props.state, () => props.finished, subCount] as const,
  ([state, finished, total], [prevState, , prevTotal]) => {
    if (state === 'planning') {
      clearMorphTimers()
      phase.value = { activeIndex: 0, completedCount: 0, mode: 'settled', morph: 'none', morphKind: 'none', morphIndex: -1 }
      completedSubsHigh.value = 0
      queuedCompletedSubs.value = 0
      lastAdvanceAt.value = 0
      catchUpMode.value = false
      primedForRun = false
      return
    }
    const candidate = Math.min(Math.max(finished ?? 0, 0), total)
    completedSubsHigh.value = Math.min(Math.max(completedSubsHigh.value, candidate), total)
    if (state === 'harvesting') {
      const totalChanged = prevTotal !== total
      if (!primedForRun || (totalChanged && phase.value.completedCount >= total)) {
        const enteringHarvesting = prevState === 'planning' || prevState === 'awaiting_review'
        seedHarvesting(total)
        lastAdvanceAt.value = nowMs()
        if (enteringHarvesting) emit('phase-settled')
      }
      queuedCompletedSubs.value = Math.max(queuedCompletedSubs.value, completedSubsHigh.value)
      advanceQueue()
      return
    }
    if (state === 'writing' || state === 'reviewing' || state === 'done') {
      const wasHarvesting = prevState === 'harvesting'
      if (wasHarvesting && primedForRun) {
        completedSubsHigh.value = total
        queuedCompletedSubs.value = total
        advanceQueue()
        return
      }
      if (prevState === 'planning' || prevState === undefined || prevState === 'awaiting_review') {
        catchUpMode.value = false
        completedSubsHigh.value = total
        queuedCompletedSubs.value = total
        phase.value.completedCount = total
        phase.value.activeIndex = Math.max(0, total - 1)
        phase.value.mode = 'settled'
        lastAdvanceAt.value = nowMs()
        primedForRun = true
      }
      return
    }
    if (state === 'failed' || state === 'cancelled') {
      clearMorphTimers()
      catchUpMode.value = false
      phase.value = {
        activeIndex: Math.max(0, total - 1),
        completedCount: Math.min(completedSubsHigh.value, total),
        mode: 'settled',
        morph: 'none',
        morphKind: 'none',
        morphIndex: -1,
      }
      primedForRun = true
    }
  },
  { immediate: true },
)

const writeRevealed = ref(false)
const reviewRevealed = ref(false)
const planningHandoff = ref(false)

function collapseWritePanel(afterExpand: () => void): void {
  clearMorphTimers()
  emit('collapse-start')
  if (reducedMotion()) {
    planningHandoff.value = false
    writeRevealed.value = true
    phase.value.mode = 'settled'
    afterExpand()
    return
  }
  captureMorphHeight()
  phase.value.morphKind = 'write'
  phase.value.morph = 'active'
  phase.value.mode = 'collapsing'
  animateMorphToRow()
  scheduleMorph(COLLAPSE_MS, () => {
    phase.value.morph = 'settled'
    phase.value.mode = 'settling'
    scheduleMorph(SETTLE_MS, () => {
      morphHeight.value = ''
      planningHandoff.value = false
      writeRevealed.value = true
      phase.value.morph = 'none'
      phase.value.morphKind = 'none'
      phase.value.mode = 'expanding'
      scheduleMorph(EXPAND_MS, () => {
        phase.value.mode = 'settled'
        afterExpand()
      })
    })
  })
}

function collapseReviewPanel(): void {
  clearMorphTimers()
  emit('collapse-start')
  if (reducedMotion()) {
    writeRevealed.value = true
    reviewRevealed.value = true
    phase.value.mode = 'settled'
    emit('phase-settled')
    return
  }
  captureMorphHeight()
  phase.value.morphKind = 'review'
  phase.value.morph = 'active'
  phase.value.mode = 'collapsing'
  animateMorphToRow()
  scheduleMorph(COLLAPSE_MS, () => {
    phase.value.morph = 'settled'
    phase.value.mode = 'settling'
    scheduleMorph(SETTLE_MS, () => {
      morphHeight.value = ''
      writeRevealed.value = true
      reviewRevealed.value = true
      phase.value.morph = 'none'
      phase.value.morphKind = 'none'
      phase.value.mode = 'settled'
      emit('phase-settled')
    })
  })
}

watch(
  () => props.state,
  (state, previous) => {
    if (previous === undefined) {
      if (state === 'reviewing') {
        writeRevealed.value = true
      }
      if (state === 'done') {
        writeRevealed.value = true
        if (rev.value === 1) reviewRevealed.value = true
      }
      return
    }
    if (state === 'planning') {
      clearMorphTimers()
      planningHandoff.value = false
      writeRevealed.value = false
      reviewRevealed.value = false
      phase.value.mode = 'settled'
      return
    }
    if (previous === 'writing' && state === 'reviewing') {
      collapseWritePanel(() => emit('phase-settled'))
      return
    }
    if (previous === 'reviewing' && state === 'done') {
      collapseReviewPanel()
      return
    }
    if (previous === 'planning' && state === 'done') {
      writeRevealed.value = false
      reviewRevealed.value = false
      planningHandoff.value = true
      collapseWritePanel(() => {
        void nextTick().then(() => collapseReviewPanel())
      })
      return
    }
    if (state === 'done') {
      writeRevealed.value = true
      if (rev.value === 1) reviewRevealed.value = true
    }
  },
  { immediate: true },
)

watch(
  () => props.finished,
  (finished) => {
    if (props.state !== 'harvesting' && props.state !== 'failed' && props.state !== 'cancelled') return
    const candidate = Math.min(Math.max(finished ?? 0, 0), subCount.value)
    completedSubsHigh.value = Math.min(Math.max(completedSubsHigh.value, candidate), subCount.value)
    if (props.state !== 'harvesting') {
      phase.value.completedCount = Math.min(completedSubsHigh.value, subCount.value)
      return
    }
    queuedCompletedSubs.value = Math.max(queuedCompletedSubs.value, completedSubsHigh.value)
    advanceQueue()
  },
)

const planning = computed(() => props.state === 'planning' || planningHandoff.value)

const displayState = computed(() => {
  if (planningHandoff.value) return 'planning'
  if (props.state === 'harvesting' || props.state === 'planning') return props.state
  if (props.state === 'failed' || props.state === 'cancelled') return props.state
  if (props.state === 'writing' || props.state === 'reviewing' || props.state === 'done') {
    if (phase.value.completedCount < subCount.value) return 'harvesting'
    if (props.state === 'reviewing' && !writeRevealed.value && !reviewRevealed.value) return 'writing'
    if (props.state === 'done' && !writeRevealed.value) return 'writing'
    if (props.state === 'done' && !reviewRevealed.value) return 'reviewing'
  }
  return props.state
})

const doneHandoff = computed(() => props.state === 'done' && displayState.value !== 'done')

const planCompleted = computed(
  () =>
    props.state === 'harvesting' ||
    props.state === 'writing' ||
    props.state === 'reviewing' ||
    props.state === 'done' ||
    props.state === 'failed' ||
    props.state === 'cancelled',
)
const showsPlanRow = computed(() => methodShowsPlan(props.method || props.plan?.method))
const planSlots = computed(() => (showsPlanRow.value ? 1 : 0))

const PLAN_ROW_OPEN_KEY = 'tributary.plan.row_open'

function readPlanRowOpen(): boolean {
  try {
    return localStorage.getItem(PLAN_ROW_OPEN_KEY) === 'true'
  } catch {
    return false
  }
}

const planExpanded = ref(readPlanRowOpen())

watch(planExpanded, (value) => {
  try {
    localStorage.setItem(PLAN_ROW_OPEN_KEY, String(value))
  } catch {
    return
  }
})

function togglePlan(): void {
  const next = !planExpanded.value
  emit('plan-toggle', next)
  planExpanded.value = next
}

// Completed sub-questions render above the active panel. While the active panel is
// collapsing into its completed green row, the active panel itself owns that row
// (rendered as an in-place overlay) so there is no pop-in.
const settledSubCount = computed(() => {
  if (props.state === 'planning') return 0
  if (props.state === 'writing' || props.state === 'reviewing' || props.state === 'done') {
    return subCount.value
  }
  const count = Math.min(phase.value.completedCount, subCount.value)
  if (phase.value.morph !== 'none' && phase.value.morphIndex >= 0 && count === phase.value.morphIndex + 1) {
    return Math.max(0, count - 1)
  }
  return count
})

const settledOpenRows = new Set<string>()
const openingRowKeys = new Set<string>()
const openingRowTick = ref(0)
let settledRowTimer: ReturnType<typeof setTimeout> | undefined

function settleOpeningRows(): void {
  openingRowKeys.clear()
  openingRowTick.value += 1
}

function rowArrivedByMorph(index: number): boolean {
  if (props.state === 'writing' || props.state === 'reviewing' || props.state === 'done') return false
  return (
    phase.value.morph === 'none' &&
    phase.value.morphKind === 'none' &&
    phase.value.morphIndex < 0 &&
    phase.value.completedCount === index + 1 &&
    phase.value.activeIndex >= index + 1
  )
}

watch(
  settledSubCount,
  (count, previous) => {
    if (count <= (previous ?? 0)) return
    let mounted = false
    for (let index = Math.max(0, previous ?? 0); index < count; index++) {
      const node = subNodes.value[index]
      if (!node) continue
      settledOpenRows.add(node.key)
      if (rowArrivedByMorph(index)) continue
      openingRowKeys.add(node.key)
      mounted = true
    }
    openingRowTick.value += 1
    if (!mounted) return
    if (settledRowTimer !== undefined) clearTimeout(settledRowTimer)
    settledRowTimer = setTimeout(settleOpeningRows, 320)
  },
  { immediate: true },
)

watch(
  () => props.state,
  (state) => {
    if (state !== 'planning') return
    if (settledRowTimer !== undefined) clearTimeout(settledRowTimer)
    settledOpenRows.clear()
    openingRowKeys.clear()
    openingRowTick.value += 1
  },
)

function rowClass(key: string): string {
  if (!hydrated.value || !settledOpenRows.has(key)) return 'grid row-collapse'
  void openingRowTick.value
  return openingRowKeys.has(key) ? 'grid row-collapse row-open' : 'grid row-collapse row-open flow-row-settled'
}

const subRowNumber = (index: number): number => planSlots.value + 1 + index

const morphRowNumber = computed(() => subRowNumber(Math.max(0, phase.value.morphIndex)))

const morphingRow = computed<FlowNode | null>(() => {
  if (phase.value.morph === 'none' && phase.value.mode === 'settled' && !morphKeepOverlay.value) return null
  if (phase.value.morphKind === 'sub') {
    if (phase.value.morphIndex < 0) return null
    return subNodes.value[phase.value.morphIndex] ?? null
  }
  if (phase.value.morphKind === 'write') {
    return {
      key: 'write',
      title: 'Write report',
      detail: writingTitle(rev.value),
    }
  }
  if (phase.value.morphKind === 'review') {
    return {
      key: 'review',
      title: 'Review draft',
      detail: reviewTitle(rev.value),
    }
  }
  return null
})

const morphRowLabel = computed(() => {
  switch (phase.value.morphKind) {
    case 'write':
      return `${currentWriteNumber.value}.`
    case 'review':
      return `${currentReviewNumber.value}.`
    default:
      return `${morphRowNumber.value}.`
  }
})

const morphRowTestId = computed(() => {
  if (phase.value.morphKind === 'write') return 'research-flow-morph-write'
  if (phase.value.morphKind === 'review') return 'research-flow-morph-review'
  if (phase.value.morphIndex >= 0) return `research-flow-morph-sub-${phase.value.morphIndex + 1}`
  return 'research-flow-morph'
})
const pairWriteNumber = (round: number): number =>
  planSlots.value + 1 + visibleCompletedCount.value + Math.max(0, round - 1) * 2
const pairReviewNumber = (round: number): number =>
  planSlots.value + 2 + visibleCompletedCount.value + Math.max(0, round - 1) * 2
const currentWriteNumber = computed(
  () => planSlots.value + 1 + visibleCompletedCount.value + Math.max(0, rev.value - 1) * 2,
)
const currentReviewNumber = computed(
  () => planSlots.value + 2 + visibleCompletedCount.value + Math.max(0, rev.value - 1) * 2,
)

type FlowPlan = {
  question?: string
  method?: string
  sub_questions?: { id?: string; text?: string; rationale?: string }[]
  concepts?: { id?: string; term?: string; kind?: string; period?: string; sense?: string; gloss?: string }[]
  relations?: { from?: string; to?: string; relation?: string; sentence?: string; why?: string }[]
  glossary?: { term: string; definition: string }[]
  works?: { title: string; author?: string; year?: number; in_corpus: boolean; kind?: string; url?: string }[]
  scoped?: boolean
  focus_only?: boolean
  expect?: { title: string; author?: string; year?: number; in_corpus: boolean }[]
  excluded_works?: string[]
  focus_suggestions?: {
    books?: { title?: string; author?: string; year?: number; kind?: string; url?: string; in_corpus?: boolean; why?: string; score?: number }[]
    articles?: { title?: string; author?: string; year?: number; kind?: string; url?: string; in_corpus?: boolean; why?: string; score?: number }[]
    loading?: boolean
    none_reason?: string
  }
}
type FlowConcept = { id?: string; term: string; kind?: string; period?: string; sense?: string; gloss?: string }
type FlowRelation = { from: string; to: string; relation: string; sentence: string; why?: string }
type FlowSuggestion = {
  title?: string
  author?: string
  year?: number
  kind?: string
  url?: string
  in_corpus?: boolean
  why?: string
  score?: number
}

function suggestionList(list: FlowSuggestion[] | undefined): (FlowSuggestion & { title: string })[] {
  return (list ?? [])
    .filter((item): item is FlowSuggestion & { title: string } => typeof item.title === 'string' && item.title.trim() !== '')
    .map((item) => ({ ...item, title: item.title.trim() }))
}

const planCardProps = computed(() => {
  const plan = props.plan as FlowPlan | null
  const concepts: FlowConcept[] = (plan?.concepts ?? []).map((concept) => ({
    id: concept.id,
    term: concept.term ?? '',
    kind: concept.kind,
    period: concept.period,
    sense: concept.sense,
    gloss: concept.gloss,
  }))
  const relations: FlowRelation[] = (plan?.relations ?? []).map((relation) => ({
    from: relation.from ?? '',
    to: relation.to ?? '',
    relation: relation.relation ?? '',
    sentence: relation.sentence ?? '',
    why: relation.why,
  }))
  return {
    subQuestions: (plan?.sub_questions ?? []).map((sub, index) => ({
      id: sub.id ?? `sq-${index + 1}`,
      text: sub.text ?? '',
      rationale: sub.rationale,
    })),
    concepts,
    relations,
    glossary: plan?.glossary ?? [],
    works: plan?.works ?? [],
    scoped: plan?.scoped ?? false,
    focusOnly: plan?.focus_only ?? false,
    expected: plan?.expect ?? [],
    focusSuggestions: plan?.focus_suggestions
      ? {
          books: suggestionList(plan.focus_suggestions.books),
          articles: suggestionList(plan.focus_suggestions.articles),
          loading: plan.focus_suggestions.loading,
          none_reason: plan.focus_suggestions.none_reason,
        }
      : null,
    excludedWorks: plan?.excluded_works ?? [],
  }
})

const writeCompleted = computed(
  () =>
    writeRevealed.value ||
    displayState.value === 'reviewing' ||
    displayState.value === 'done',
)
const reviewCompleted = computed(
  () =>
    reviewRevealed.value ||
    (displayState.value === 'done' && rev.value === 1),
)

const activeSubText = computed(() => {
  const active = activeIndex.value
  if (active >= 0) {
    const planned = (subQuestions.value[active] ?? '').trim()
    if (planned !== '') return planned
  }
  const facts = props.facts
  if (facts?.sub_question) {
    const sub = props.plan?.sub_questions?.find((item) => item.id === facts.sub_question)
    if (sub?.text) return sub.text
  }
  if (facts?.sub_question_text && facts.sub_question_text.trim() !== '') {
    return facts.sub_question_text.trim()
  }
  return ''
})

const writingVerb = computed(() => (rev.value > 1 ? 'Rewriting' : 'Drafting'))

const writingHeading = computed(() => {
  const current = activeSubText.value
  const index = activeIndex.value
  const prefix =
    index >= 0 && subCount.value > 0
      ? `${writingVerb.value} section ${index + 1} of ${subCount.value}`
      : writingVerb.value
  if (current !== '') return `${prefix} — ${current}`
  if (subCount.value > 0) {
    return `${writingVerb.value} the report from ${subCount.value} sub-question${subCount.value === 1 ? '' : 's'} of evidence`
  }
  return `${writingVerb.value} the report from the collected evidence`
})

function normalizeQuestion(text: string): string {
  return text
    .replace(/\s+/g, ' ')
    .replace(/[?.:!…]+$/u, '')
    .trim()
    .toLowerCase()
}

const factsQuestionText = computed(() => {
  const facts = props.facts
  if (!facts) return ''
  const byId = facts.sub_question
    ? (props.plan?.sub_questions?.find((item) => item.id === facts.sub_question)?.text ?? '')
    : ''
  return byId || (facts.sub_question_text ?? '')
})

const factsNote = computed(() => {
  const note = (props.facts?.text ?? '').trim()
  if (note === '') return ''
  const normalized = normalizeQuestion(note)
  if (normalized === '') return ''
  const known = [
    factsQuestionText.value,
    ...(props.questions ?? []),
    ...(props.plan?.sub_questions?.map((sub) => sub.text ?? '') ?? []),
  ]
  if (known.some((question) => normalizeQuestion(question) === normalized)) return ''
  return note
})

const reviewHeading = computed(() => {
  const note = factsNote.value
  const base = reviewRowTitle(rev.value, props.plan).replace(/^Reviewed draft /, 'Reviewing ')
  return note !== '' ? `${base} — ${note}` : base
})

const statusLine = computed(() => {
  if (!doneHandoff.value) {
    const supplied = props.statusDetail.trim()
    if (supplied !== '') return supplied
  }
  const facts = props.facts
  if (facts && factsNote.value !== '') return factsNote.value
  if (!doneHandoff.value) {
    const terminal = terminalStatus.value
    if (terminal !== '') return terminal
  }
  return (
    researchLabel({
      state: doneHandoff.value ? displayState.value : props.state,
      finished: props.finished ?? 0,
      total: props.total ?? 0,
      current: '',
      questions: props.questions ?? [],
      plan: props.plan,
      facts: facts ?? null,
      revision: rev.value,
      method: props.method || props.plan?.method,
    }) || ''
  )
})

const flavourLine = computed(() => (doneHandoff.value ? '' : props.statusFlavour.trim()))

const terminalStatus = computed(() => {
  if (props.reportFinishing) return ''
  if (props.state === 'done') return 'Research complete.'
  if (props.state === 'cancelled') return 'Research stopped.'
  if (props.state === 'failed') {
    const factsText = typeof props.facts?.text === 'string' ? props.facts.text.trim() : ''
    return factsText !== '' ? factsText : 'Research could not be completed.'
  }
  return ''
})

// ---- Teleprompter reading: slow smooth passage scroll ----
const queue = ref<Passage[]>([])
const readingIndex = ref(0)
const passageEl = ref<HTMLElement | null>(null)
const passageOpen = ref(true)
let advanceTimer: ReturnType<typeof setTimeout> | undefined
let scrollFrame: number | undefined
const emittedKeys = new Set<string>()

const currentPassage = computed<Passage | null>(() => queue.value[readingIndex.value] ?? null)

function passageKey(passage: Passage): string {
  if (typeof passage.chunk_id === 'number' && passage.chunk_id > 0) return `chunk:${passage.chunk_id}`
  return `${passage.title.trim().toLowerCase()}\u0000${passage.text}`
}

function trimPassage(passage: Passage): Passage {
  const text = passage.text.trim()
  if (text === '') return passage
  const lastStop = Math.max(text.lastIndexOf('.'), text.lastIndexOf('!'), text.lastIndexOf('?'))
  if (lastStop >= 0 && lastStop < text.length - 1) {
    return { ...passage, text: text.slice(0, lastStop + 1) }
  }
  return { ...passage, text }}

function waitingForPassage(): boolean {
  return (
    props.state !== 'planning' &&
    queue.value.length > 0 &&
    readingIndex.value >= queue.value.length - 1
  )
}

function dwellForPassage(text: string): number {
  const wanted = text.length * PASSAGE_FLIP_MS_PER_CHAR
  const base = Math.min(PASSAGE_CEILING_MS, Math.max(PASSAGE_FLOOR_MS, wanted))
  const dwell = base / PASSAGE_SPEEDUP
  if (!waitingForPassage()) return dwell
  return Math.min(PASSAGE_WAIT_CEILING_MS, dwell * PASSAGE_WAIT_STRETCH)
}

function dwellForQueue(): number {
  if (!catchUpMode.value) return DWELL_MS
  const completed = phase.value.completedCount
  const question = (subQuestions.value[completed] ?? '').trim()
  const recent = (props.passages ?? []).slice(-CATCHUP_RECENT_PASSAGES)
  const passageChars = recent.reduce((total, item) => total + item.text.length, 0)
  const resultChars = typeof props.facts?.text === 'string' ? props.facts.text.trim().length : 0
  const lengthShare = Math.min(
    CATCHUP_DWELL_MAX_LENGTH_MS,
    Math.floor((passageChars + resultChars + question.length) * CATCHUP_DWELL_PER_CHAR_MS),
  )
  const passageShare = Math.min(
    CATCHUP_DWELL_MAX_PASSAGE_MS,
    recent.length * CATCHUP_DWELL_PER_PASSAGE_MS,
  )
  return Math.min(
    CATCHUP_DWELL_CEILING_MS,
    Math.max(CATCHUP_DWELL_FLOOR_MS, CATCHUP_DWELL_FLOOR_MS + lengthShare + passageShare),
  )
}

function stopScroll(): void {
  if (scrollFrame !== undefined) cancelAnimationFrame(scrollFrame)
  scrollFrame = undefined
}

function startScroll(): void {
  stopScroll()
  const el = passageEl.value
  const passage = currentPassage.value
  if (el === null || passage === null) return
  el.scrollTop = 0
  if (reducedMotion()) return
  const dwell = dwellForPassage(passage.text)
  const hold = Math.min(PASSAGE_INITIAL_HOLD_MS, Math.floor(dwell * 0.15))
  const base = Math.min(PASSAGE_CEILING_MS, Math.max(PASSAGE_FLOOR_MS, passage.text.length * PASSAGE_FLIP_MS_PER_CHAR)) / PASSAGE_SPEEDUP
  const scrollBase = waitingForPassage() ? Math.min(PASSAGE_WAIT_CEILING_MS, base * PASSAGE_WAIT_STRETCH) : base
  const duration = Math.max(400, Math.max(dwell - hold, scrollBase - hold))
  const start = performance.now()
  let position = 0
  const step = (now: number) => {
    const current = passageEl.value
    if (current !== el) return
    const limit = Math.max(0, current.scrollHeight - current.clientHeight)
    const moved = Math.max(0, now - start - hold)
    const progress = Math.min(1, moved / duration)
    const wanted = limit * progress
    position += (wanted - position) * PASSAGE_SCROLL_SMOOTHING
    if (position > 0.2) current.scrollTop = position
    const settled = progress >= 1 && limit - position <= 0.5
    if (settled) {
      position = limit
      current.scrollTop = limit
      scrollFrame = undefined
      return
    }
    scrollFrame = requestAnimationFrame(step)
  }
  scrollFrame = requestAnimationFrame(step)
}

function interleaveByWork(items: Passage[]): Passage[] {
  const perWork = new Map<string, Passage[]>()
  const order: string[] = []
  for (const item of items) {
    const work = item.title.trim().toLowerCase()
    let list = perWork.get(work)
    if (list === undefined) {
      list = []
      perWork.set(work, list)
      order.push(work)
    }
    list.push(item)
  }
  const out: Passage[] = []
  for (let depth = 0; out.length < items.length; depth++) {
    let added = false
    for (const work of order) {
      const list = perWork.get(work) ?? []
      if (depth < list.length) {
        out.push(list[depth])
        added = true
      }
    }
    if (!added) break
  }
  return out
}

function enqueuePassages(items: Passage[]): void {
  if (queue.value.length === 0) emittedKeys.clear()
  let changed = false
  for (const raw of items) {
    const clean = trimPassage(raw)
    if (clean.text.trim() === '') continue
    const key = passageKey(clean)
    const rawKey = passageKey(raw)
    if (queue.value.some((item) => passageKey(item) === key)) continue
    if (emittedKeys.has(key) || emittedKeys.has(rawKey)) continue
    queue.value = [...queue.value, clean]
    changed = true
  }
  if (!changed) return
  const current = currentPassage.value
  const ordered = interleaveByWork(queue.value)
  const currentKey = current !== null ? passageKey(current) : ''
  queue.value = ordered
  const keptIndex = ordered.findIndex((item) => passageKey(item) === currentKey)
  if (keptIndex >= 0) {
    readingIndex.value = keptIndex
  } else if (readingIndex.value >= ordered.length) {
    readingIndex.value = ordered.length - 1
  }
  scheduleNext()
}

function clearTimers(): void {
  if (advanceTimer !== undefined) clearTimeout(advanceTimer)
  advanceTimer = undefined
  stopScroll()
}

function advancePassage(): void {
  advanceTimer = undefined
  if (queue.value.length === 0) return
  if (readingIndex.value >= queue.value.length - 1) {
    emittedKeys.add(passageKey(queue.value[readingIndex.value]))
    scheduleNext()
    return
  }
  const leaving = currentPassage.value
  if (leaving !== null) {
    emittedKeys.add(passageKey(leaving))
  }
  readingIndex.value += 1
  void nextTick(() => {
    startScroll()
    scheduleNext()
  })
}

function scheduleNext(): void {
  if (advanceTimer !== undefined) clearTimeout(advanceTimer)
  const passage = currentPassage.value
  if (passage === null) return
  advanceTimer = setTimeout(advancePassage, dwellForPassage(passage.text))
}

watch(
  () => props.state,
  (state) => {
    if (state === 'planning') {
      clearMorphTimers()
      clearTimers()
      queue.value = []
      readingIndex.value = 0
      emittedKeys.clear()
    }
  },
)

watch(
  () => props.passages,
  (passages) => {
    if (!Array.isArray(passages) || passages.length === 0) {
      if (queue.value.length > 0) {
        clearTimers()
        queue.value = []
        readingIndex.value = 0
        emittedKeys.clear()
      }
      return
    }
    enqueuePassages(passages)
  },
  { immediate: true },
)

watch(
  () => props.state,
  (state) => {
    if (state === 'harvesting' || state === 'writing' || state === 'reviewing') {
      if (queue.value.length > 0 && advanceTimer === undefined) {
        scheduleNext()
      }
      if (currentPassage.value !== null && state === 'harvesting') startScroll()
      return
    }
    clearTimers()
  },
)

watch(passageEl, (el) => {
  if (el !== null) startScroll()
})

watch(
  () => currentPassage.value,
  (passage) => {
    if (passage === null) {
      stopScroll()
      if (passageEl.value !== null) passageEl.value.scrollTop = 0
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimers()
  clearMorphTimers()
})
</script>


<template>
  <div class="flex flex-col gap-2" data-testid="research-flow-stack">
    <div v-if="planCompleted && showsPlanRow" class="flex flex-col gap-2">
      <button
        type="button"
        class="research-flow-row research-flow-row-plan border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-left text-xs"
        :aria-expanded="planExpanded"
        aria-controls="research-flow-plan-detail"
        data-testid="research-flow-collapsed-plan"
        @click="togglePlan"
      >
        <span
          class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50"
          aria-hidden="true"
          data-testid="research-flow-plan-icon"
        >
          <CheckIcon class="size-3" aria-hidden="true" />
        </span>
        <span class="min-w-0 flex-1 leading-snug break-words" data-testid="research-flow-plan-title">
          <span class="text-muted-foreground mr-1.5 tabular-nums" data-testid="research-flow-plan-number">1.</span>{{ planTitle }}
        </span>
        <ChevronDownIcon
          aria-hidden="true"
          class="size-4 shrink-0 text-emerald-800 transition-transform duration-200 dark:text-emerald-200"
          :class="planExpanded ? 'rotate-180' : ''"
          data-testid="research-flow-plan-chevron"
        />
      </button>
      <div
        id="research-flow-plan-detail"
        class="plan-accordion"
        :class="planExpanded ? 'is-open' : ''"
        :inert="planExpanded ? undefined : true"
      >
        <div ref="planBody" class="plan-accordion-inner">
          <div
            class="border-border bg-card/40 mt-2 rounded-md border p-3"
            :data-testid="planExpanded ? 'research-flow-plan-detail' : undefined"
          >
            <ResearchPlanCard
              v-bind="planCardProps"
              spent
              locked
              :editable="false"
              :reveal="false"
              @add-work="() => {}"
              @update:focus-only="() => {}"
              @remove-work="() => {}"
              @exclude-work="() => {}"
              @browse-works="() => {}"
              @reveal-tick="() => {}"
              @reveal-done="() => {}"
            />
          </div>
        </div>
      </div>
    </div>

    <div
      v-for="(node, index) in subNodes.slice(0, settledSubCount)"
      :key="node.key"
      :class="rowClass(node.key)"
    >
      <div class="min-h-0 overflow-hidden">
        <div
          class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
          :data-testid="`research-flow-collapsed-${node.key}`"
        >
          <span
            class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50"
            aria-hidden="true"
          >
            <CheckIcon class="size-3" aria-hidden="true" />
          </span>
          <span class="min-w-0 flex-1 leading-snug break-words" :data-testid="`research-flow-collapsed-text-${node.key}`">
            <span class="text-muted-foreground mr-1.5 tabular-nums" :data-testid="`research-flow-collapsed-number-${node.key}`">{{ subRowNumber(index) }}.</span>{{ node.detail }}
          </span>
        </div>
      </div>
    </div>

    <template v-for="round in rev - 1" :key="`pair-${round}`">
      <div
        class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
        :data-testid="`research-flow-collapsed-write-${round}`"
      >
        <span class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50" aria-hidden="true">
          <CheckIcon class="size-3" aria-hidden="true" />
        </span>
        <span class="min-w-0 flex-1 leading-snug break-words">
          <span class="text-muted-foreground mr-1.5 tabular-nums">{{ pairWriteNumber(round) }}.</span>{{ writingTitle(round) }}
        </span>
      </div>
      <div
        class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
        :data-testid="`research-flow-collapsed-review-${round}`"
      >
        <span class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50" aria-hidden="true">
          <CheckIcon class="size-3" aria-hidden="true" />
        </span>
        <span class="min-w-0 flex-1 leading-snug break-words">
          <span class="text-muted-foreground mr-1.5 tabular-nums">{{ pairReviewNumber(round) }}.</span>{{ reviewTitle(round) }}
        </span>
      </div>
    </template>

    <div
      v-if="writeCompleted"
      class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
      data-testid="research-flow-collapsed-write"
    >
      <span class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50" aria-hidden="true">
        <CheckIcon class="size-3" aria-hidden="true" />
      </span>
      <span class="min-w-0 flex-1 leading-snug break-words">
        <span class="text-muted-foreground mr-1.5 tabular-nums">{{ currentWriteNumber }}.</span>{{ writingTitle(rev) }}
      </span>
    </div>

    <div
      v-if="reviewCompleted"
      class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
      data-testid="research-flow-collapsed-review"
    >
      <span class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50" aria-hidden="true">
        <CheckIcon class="size-3" aria-hidden="true" />
      </span>
      <span class="min-w-0 flex-1 leading-snug break-words">
        <span class="text-muted-foreground mr-1.5 tabular-nums">{{ currentReviewNumber }}.</span>{{ reviewTitle(rev) }}
      </span>
    </div>

    <div
      class="phase-wrap grid"
      :class="phaseWrapState"
    >
      <div class="min-h-0 overflow-hidden">
      <div class="phase-fade">
        <div class="phase-fold">
          <div
            class="phase-morph"
            :class="[
              morphActive ? 'morph-active' : '',
              phase.morph === 'settled' ? 'morph-settled' : '',
              morphingRow !== null ? 'has-morph' : '',
            ]"
            :style="morphHeight !== '' ? { height: morphHeight } : undefined"
          >
          <div ref="morphPanelEl" class="phase-panel">
          <ResearchTerminalPanel
            v-if="planning"
          class="h-56"
          data-testid="research-flow-planning"
          data-reveal-head="true"
        >
          <ResearchPanelStatus
            :question="question"
            :status="statusLine"
            :flavour="flavourLine"
            :state="displayState"
            :method="props.method"
          />
          <div class="min-h-0 flex-1" />
        </ResearchTerminalPanel>

        <ResearchTerminalPanel
          v-else-if="displayState === 'harvesting'"
          class="h-[21.5rem]"
          data-testid="research-flow-reading"
        >
          <ResearchPanelStatus
            :question="activeSubText"
            :status="statusLine"
            :flavour="flavourLine"
            :state="displayState"
          />
          <div class="border-border flex min-h-0 flex-1 flex-col gap-1.5 border-t px-3 py-2">
            <button
              type="button"
              class="flex w-full items-start justify-between gap-2 text-left"
              :aria-expanded="passageOpen"
              aria-controls="research-flow-passage-body"
              data-testid="research-flow-passage-toggle"
              @click="passageOpen = !passageOpen"
            >
              <span class="flex min-w-0 flex-1 items-center gap-2">
                <span
                  v-if="currentPassage === null"
                  aria-hidden="true"
                  class="reading-dot inline-block size-1.5 shrink-0 rounded-full bg-primary"
                  data-testid="research-flow-locating-dot"
                />
                <span
                  class="min-w-0 flex-1 text-[0.8rem] leading-snug font-medium break-words"
                  :class="currentPassage === null ? 'status-shimmer' : ''"
                  data-testid="research-flow-passage-title"
                >
                  {{ currentPassage?.title ?? 'Locating passages…' }}
                </span>
              </span>
              <span class="flex shrink-0 items-center gap-1.5">
                <span
                  v-if="(currentPassage?.authors ?? []).length > 0"
                  class="text-muted-foreground max-w-[12rem] truncate text-[0.65rem]"
                >
                  {{ (currentPassage?.authors ?? []).join(', ') }}
                </span>
                <ChevronDownIcon
                  aria-hidden="true"
                  class="text-muted-foreground size-3.5 shrink-0 transition-transform duration-200"
                  :class="passageOpen ? 'rotate-180' : ''"
                />
              </span>
            </button>
            <div
              class="passage-collapse min-h-0 flex-1"
              :class="passageOpen ? 'is-open' : ''"
            >
              <div class="passage-collapse-inner relative flex h-full min-h-0 flex-col overflow-hidden">
                <span
                  v-if="currentPassage !== null"
                  aria-hidden="true"
                  class="passage-scan-rail"
                >
                  <span
                    :key="passageKey(currentPassage)"
                    class="passage-scan-bar"
                    :style="{ animationDuration: `${dwellForPassage(currentPassage.text)}ms` }"
                    data-testid="research-flow-passage-progress"
                  />
                </span>
                <Transition name="passage-swap" mode="out-in">
                  <p
                    v-if="currentPassage !== null"
                    :key="passageKey(currentPassage)"
                    ref="passageEl"
                    class="passage-fade passage-scroll absolute inset-0 overflow-hidden pr-1 leading-relaxed whitespace-pre-wrap break-words text-foreground/85"
                    data-testid="research-flow-passage"
                  >
                    {{ currentPassage.text }}
                  </p>
                  <div
                    v-else
                    key="placeholder"
                    class="absolute inset-0"
                    data-testid="research-flow-reading-placeholder"
                  />
                </Transition>
                <span aria-hidden="true" class="passage-scanlines" />
                <span aria-hidden="true" class="passage-reticle passage-reticle-tl" />
                <span aria-hidden="true" class="passage-reticle passage-reticle-tr" />
                <span aria-hidden="true" class="passage-reticle passage-reticle-bl" />
                <span aria-hidden="true" class="passage-reticle passage-reticle-br" />
              </div>
            </div>
            <div v-if="currentPassage !== null" class="passage-hud" data-testid="research-flow-passage-hud">
              <span class="passage-hud-tag">EXTRACT</span>
              <span class="passage-hud-sep" aria-hidden="true">·</span>
              <span class="tabular-nums">{{ currentPassage.text.length }} CH</span>
              <span class="passage-hud-sep" aria-hidden="true">·</span>
              <span class="passage-hud-live">
                <span aria-hidden="true" class="passage-hud-caret" />SCANNING
              </span>
            </div>
            <div class="flex items-center justify-between gap-2 text-[0.65rem] text-muted-foreground">
              <span class="inline-flex min-w-0 items-center gap-1.5">
                <span aria-hidden="true" class="reading-dot inline-block size-1.5 rounded-full bg-primary" />
                <span class="truncate">Reading sources…</span>
                <span v-if="queue.length > 1" class="tabular-nums">· {{ readingIndex + 1 }} / {{ queue.length }}</span>
              </span>
              <span v-if="queue.length > 0" class="flex shrink-0 items-center gap-1" aria-hidden="true">
                <span
                  v-for="at in Math.min(queue.length, 8)"
                  :key="at"
                  class="h-1 w-1 rounded-full transition-colors"
                  :class="at - 1 === readingIndex % Math.min(queue.length, 8) ? 'bg-primary' : 'bg-border'"
                />
              </span>
            </div>
          </div>
        </ResearchTerminalPanel>
        <ResearchTerminalPanel
          v-else-if="displayState === 'writing'"
          class="min-h-56"
          data-testid="research-flow-writing"
        >
          <ResearchPanelStatus
            :question="writingHeading"
            :status="statusLine"
            :flavour="flavourLine"
            :state="displayState"
          />
          <div class="border-border flex min-h-0 flex-1 flex-col gap-2 border-t px-3 py-2">
            <p
              v-if="activeIndex >= 0 && subCount > 0"
              class="text-muted-foreground shrink-0 text-[0.65rem] tabular-nums"
              data-testid="research-flow-section"
            >
              Section {{ activeIndex + 1 }} of {{ subCount }}
            </p>
            <div class="flex flex-col gap-2" data-testid="research-flow-skeleton">
              <span class="writing-skeleton-line bg-muted h-2 w-[92%] rounded-full" />
              <span class="writing-skeleton-line bg-muted h-2 w-[76%] rounded-full" />
              <span class="writing-skeleton-line bg-muted h-2 w-[60%] rounded-full" />
            </div>
          </div>
        </ResearchTerminalPanel>

        <ResearchTerminalPanel
          v-else-if="displayState === 'reviewing'"
          class="min-h-56"
          data-testid="research-flow-review"
        >
          <ResearchPanelStatus
            :question="reviewHeading"
            :status="statusLine"
            :flavour="flavourLine"
            :state="displayState"
          />
          <div class="border-border flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto border-t px-3 py-2">
            <p class="text-muted-foreground shrink-0" data-testid="research-flow-review-version">
              Reviewing draft version {{ rev }}
            </p>
            <p
              v-if="(facts?.text ?? '').trim() !== ''"
              class="border-amber-600/40 bg-amber-500/10 shrink-0 rounded-md border px-2 py-1.5 text-xs break-words text-amber-800 dark:text-amber-200"
              data-testid="research-flow-review-findings"
            >
              {{ facts?.text }}
            </p>
          </div>
        </ResearchTerminalPanel>

        <ResearchTerminalPanel
          v-else-if="reportFinishing"
          class="h-56"
          data-testid="research-flow-report-finishing"
          data-reveal-head="true"
        >
          <ResearchPanelStatus
            :question="question"
            :status="statusLine"
            :flavour="flavourLine"
            :state="'reviewing'"
          />
          <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 px-3 py-2">
            <span aria-hidden="true" class="reading-dot inline-block size-1.5 rounded-full bg-primary" />
            <p class="text-muted-foreground text-xs">Preparing the finished report</p>
          </div>
        </ResearchTerminalPanel>

        <div
          v-else-if="terminalStatus !== ''"
          class="border-border text-muted-foreground border-l-2 pl-3 text-xs"
          :class="state === 'failed' ? 'border-destructive/50 text-destructive' : ''"
          :data-testid="`research-flow-terminal-${state}`"
          role="status"
        >
          {{ terminalStatus }}
        </div>
          </div>
          <div
            v-if="morphingRow !== null"
            ref="morphRowEl"
            class="phase-row-overlay"
            :class="morphOverlayVisible ? 'is-visible' : ''"
            :data-testid="morphRowTestId"
          >
            <div
              class="research-flow-row research-flow-row-complete border-emerald-300/70 bg-emerald-50/50 dark:border-emerald-700/60 dark:bg-emerald-950/30 flex items-start gap-2 rounded-md border px-2.5 py-1.5 text-xs"
            >
              <span
                class="flex size-4 shrink-0 items-center justify-center rounded-full bg-emerald-600 text-emerald-50"
                aria-hidden="true"
              >
                <CheckIcon class="size-3" aria-hidden="true" />
              </span>
              <span class="min-w-0 flex-1 leading-snug break-words">
                <span class="text-muted-foreground mr-1.5 tabular-nums">{{ morphRowLabel }}</span>{{ morphingRow.detail }}
              </span>
            </div>
          </div>
        </div>
        </div>
      </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.reading-dot {
  animation: reading-pulse 1.6s ease-in-out infinite;
}

.status-shimmer {
  background: linear-gradient(
    90deg,
    var(--foreground) 0%,
    var(--foreground) 35%,
    var(--muted-foreground) 50%,
    var(--foreground) 65%,
    var(--foreground) 100%
  );
  background-size: 220% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: status-shimmer 3s linear infinite;
}

@keyframes status-shimmer {
  0% {
    background-position: 100% 0;
  }
  100% {
    background-position: 0% 0;
  }
}

.writing-skeleton-line {
  animation: writing-skeleton 1.8s ease-in-out infinite;
}

.writing-skeleton-line:nth-child(2) {
  animation-delay: 180ms;
}

.writing-skeleton-line:nth-child(3) {
  animation-delay: 360ms;
}

.passage-fade {
  mask-image: linear-gradient(to bottom, transparent 0, black 8%, black 84%, transparent 100%);
}

.passage-scan-rail {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  height: 1px;
  background: color-mix(in srgb, var(--border) 60%, transparent);
  overflow: hidden;
  z-index: 2;
}

.passage-scan-bar {
  display: block;
  height: 100%;
  width: 100%;
  transform-origin: left center;
  background: linear-gradient(90deg, transparent, var(--primary), var(--primary));
  animation: passage-scan linear forwards;
}

@keyframes passage-scan {
  from {
    transform: scaleX(0);
    opacity: 0.9;
  }
  to {
    transform: scaleX(1);
    opacity: 0.55;
  }
}

.passage-scanlines {
  position: absolute;
  inset: 0;
  z-index: 3;
  pointer-events: none;
  background-image: repeating-linear-gradient(
    to bottom,
    color-mix(in srgb, var(--foreground) 4%, transparent) 0 1px,
    transparent 1px 4px
  );
  mix-blend-mode: multiply;
  opacity: 0.45;
}

.passage-reticle {
  position: absolute;
  z-index: 4;
  width: 6px;
  height: 6px;
  pointer-events: none;
  border-color: color-mix(in srgb, var(--primary) 55%, transparent);
  opacity: 0.7;
}

.passage-reticle-tl {
  top: 2px;
  left: 0;
  border-top: 1px solid;
  border-left: 1px solid;
}

.passage-reticle-tr {
  top: 2px;
  right: 0;
  border-top: 1px solid;
  border-right: 1px solid;
}

.passage-reticle-bl {
  bottom: 2px;
  left: 0;
  border-bottom: 1px solid;
  border-left: 1px solid;
}

.passage-reticle-br {
  right: 0;
  bottom: 2px;
  border-right: 1px solid;
  border-bottom: 1px solid;
}

.passage-hud {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  font-size: 0.6rem;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted-foreground);
  flex-shrink: 0;
}

.passage-hud-sep {
  opacity: 0.5;
}

.passage-hud-tag {
  color: color-mix(in srgb, var(--primary) 80%, var(--foreground));
  font-weight: 600;
}

.passage-hud-live {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}

.passage-hud-caret {
  display: inline-block;
  width: 5px;
  height: 5px;
  border-radius: 999px;
  background: var(--primary);
  box-shadow: 0 0 6px color-mix(in srgb, var(--primary) 65%, transparent);
  animation: passage-hud-blink 1.4s ease-in-out infinite;
}

@keyframes passage-hud-blink {
  0%,
  100% {
    opacity: 0.35;
  }
  50% {
    opacity: 1;
  }
}

.passage-scroll {
  overflow-y: hidden;
  scrollbar-width: none;
  -ms-overflow-style: none;
  pointer-events: none;
  user-select: none;
  overscroll-behavior: contain;
}

.passage-scroll::-webkit-scrollbar {
  display: none;
}

.passage-collapse {
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows 260ms ease-out,
    opacity 200ms ease-out;
}

.passage-collapse.is-open {
  grid-template-rows: 1fr;
  opacity: 1;
}

.passage-collapse-inner {
  overflow: hidden;
}

.passage-swap-enter-active,
.passage-swap-leave-active {
  transition:
    opacity 672ms cubic-bezier(0.4, 0, 0.2, 1),
    transform 672ms cubic-bezier(0.4, 0, 0.2, 1);
}

.passage-swap-enter-from {
  opacity: 0;
  transform: translateY(2rem);
}

.passage-swap-leave-to {
  opacity: 0;
  transform: translateY(-2rem);
}

.plan-accordion {
  display: grid;
  grid-template-rows: 0fr;
  overflow: hidden;
  opacity: 0;
  overflow-anchor: none;
  transition:
    grid-template-rows 300ms cubic-bezier(0.22, 1, 0.36, 1),
    opacity 260ms ease-out;
}

.plan-accordion.is-open {
  grid-template-rows: 1fr;
  opacity: 1;
}

.plan-accordion-inner {
  min-height: 0;
  overflow: hidden;
  overflow-anchor: none;
}

.phase-morph {
  position: relative;
  overflow: hidden;
  transition: height 960ms cubic-bezier(0.22, 1, 0.36, 1);
}

.phase-morph.has-morph {
  overflow: hidden;
}

.phase-panel {
  transition: opacity 300ms ease-out;
}

.phase-morph.morph-active .phase-panel,
.phase-morph.morph-settled .phase-panel {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  opacity: 0;
  pointer-events: none;
}

.phase-morph.morph-active .phase-panel {
  opacity: 1;
  animation: phase-panel-fade 960ms ease-out both;
}

@keyframes phase-panel-fade {
  0% {
    opacity: 1;
  }
  55% {
    opacity: 0.35;
  }
  100% {
    opacity: 0;
  }
}

.phase-row-overlay {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  opacity: 0;
  transition: opacity 400ms ease-out;
}

.phase-row-overlay.is-visible {
  opacity: 1;
}

.phase-wrap {
  display: grid;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows 500ms cubic-bezier(0.22, 1, 0.36, 1),
    opacity 500ms ease-out;
}

.phase-wrap > .min-h-0 {
  overflow: hidden;
}

.phase-wrap.grid-rows-\[0fr\] {
  grid-template-rows: 0fr;
  opacity: 0;
}

.phase-fold {
  display: grid;
  grid-template-rows: 1fr;
  min-height: 0;
  overflow: hidden;
}

.phase-fold > * {
  min-height: 0;
  overflow: hidden;
}

.phase-expand .phase-fold {
  animation: phase-fold-expand 500ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

@keyframes phase-fold-expand {
  from {
    grid-template-rows: 0fr;
    opacity: 0;
  }
  to {
    grid-template-rows: 1fr;
    opacity: 1;
  }
}

.row-collapse {
  grid-template-rows: 0fr;
}

.row-collapse.row-open {
  grid-template-rows: 1fr;
  animation: sub-row-open 300ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

.row-collapse.row-open.flow-row-settled {
  animation: none;
}

@keyframes sub-row-open {
  from {
    grid-template-rows: 0fr;
    opacity: 0;
  }
  to {
    grid-template-rows: 1fr;
    opacity: 1;
  }
}

.phase-tint :deep(.research-terminal-panel) {
  border-color: rgb(16 185 129 / 0.5);
  background-color: rgb(16 185 129 / 0.12);
  transition:
    background-color 960ms ease-out,
    border-color 960ms ease-out;
}

.flow-enter {
  animation: flow-enter 320ms ease-out both;
}

.research-flow-row {
  /* Rows grow to fit their full text so long questions never overflow the card. */
  height: auto;
  min-height: 2.5rem;
  align-items: flex-start;
}

.research-flow-row > span:first-child {
  margin-top: 0.125rem;
}

@keyframes flow-enter {
  from {
    opacity: 0;
    transform: translateY(-6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes reading-pulse {
  0%,
  100% {
    opacity: 0.35;
    transform: scale(0.85);
  }
  50% {
    opacity: 1;
    transform: scale(1.1);
  }
}

@keyframes writing-skeleton {
  0%,
  100% {
    opacity: 0.45;
  }
  50% {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .reading-dot,
  .writing-skeleton-line,
  .status-shimmer {
    animation: none;
  }

  .status-shimmer {
    background: none;
    color: inherit;
  }

  .passage-fade {
    mask-image: none;
  }

  .passage-scan-bar,
  .passage-hud-caret {
    animation: none;
  }

  .passage-scanlines {
    display: none;
  }

  .passage-collapse,
  .passage-swap-enter-active,
  .passage-swap-leave-active,
  .plan-accordion,
  .phase-wrap,
  .phase-morph,
  .phase-panel,
  .phase-row-overlay {
    transition: none;
  }

  .phase-tint :deep(.research-terminal-panel) {
    transition: none;
  }

  .flow-enter,
  .row-open,
  .phase-expand .phase-fold,
  .phase-morph .phase-panel,
  .sub-row-open {
    animation: none;
  }
}
</style>
