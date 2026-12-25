import { computed, ref, watch, type Ref } from 'vue'

import type { ResearchProgressFacts, ResearchPlanShape } from '@/lib/research-narration'
import { researchDetail } from '@/lib/research-narration'
import { flavourKey, flavourLines } from '@/lib/research-flavour'
import { useResearchNarration, type NarrationMessage } from '@/composables/useResearchNarration'

export type ResearchFlowDeps = {
  researchStatus: Ref<string>
  researchState: Ref<string>
  researchJobId: Ref<string>
  liveJobId: Ref<string>
  researchStatusError: Ref<string>
  researchCurrent: Ref<string>
  researchFinished: Ref<number>
  researchTotal: Ref<number>
  researchQuestion: Ref<string>
  researchFacts: Ref<ResearchProgressFacts | null>
  researchReviewRounds: Ref<number>
  runningQuestions: Ref<string[]>
  runningPlan: Ref<ResearchPlanShape | null>
  runningRevision: Ref<number>
  openJobState: Ref<string>
  planFinishing: Ref<boolean>
  pinnedQuestionMethod: Ref<string>
  planningStatusLines: Ref<string[]>
  planningStatusPending: Ref<boolean>
  runningResearchState: (state: string) => boolean
}

export function useResearchFlow(deps: ResearchFlowDeps) {
  const {
    researchStatus,
    researchState,
    researchJobId,
    liveJobId,
    researchStatusError,
    researchCurrent,
    researchFinished,
    researchTotal,
    researchQuestion,
    researchFacts,
    researchReviewRounds,
    runningQuestions,
    runningPlan,
    runningRevision,
    openJobState,
    planFinishing,
    pinnedQuestionMethod,
    planningStatusLines,
    planningStatusPending,
    runningResearchState,
  } = deps

  const showResearchStatus = computed(() => {
    if (researchStatus.value !== '') return true
    if (researchState.value === '') return false
    if (researchState.value === 'awaiting_review') return false
    return researchState.value !== 'done'
  })

  const researchNarrationLive = computed(
    () => researchStatus.value !== '' || runningResearchState(openJobState.value),
  )

  const hideScopeStrip = researchNarrationLive

  const narration = useResearchNarration(researchNarrationLive)

  let lastNarrationStage = ''
  let lastNarrationDetail = ''
  const narrationCycle = ref(0)

  const narrationJobState = computed(() => (researchStatus.value !== '' ? researchStatus.value : researchState.value))

  const flowStackVisible = computed(() => {
    if (researchStatus.value === 'switching' || researchStatus.value === 'editing') return false
    if (researchStatus.value === 'awaiting_review') return false
    if (researchState.value === '' && researchStatus.value !== 'planning') return false
    if (researchJobId.value !== '' && liveJobId.value !== researchJobId.value) return false
    const state = researchState.value !== '' ? researchState.value : researchStatus.value
    if (state === 'awaiting_review') return planFinishing.value
    return (
      state === 'planning' ||
      state === 'harvesting' ||
      state === 'writing' ||
      state === 'reviewing' ||
      state === 'done' ||
      state === 'failed' ||
      state === 'cancelled'
    )
  })

  const flowQuestions = computed(() => {
    const questions = runningQuestions.value
    if (questions.length > 0) return questions
    const plan = runningPlan.value
    return plan?.sub_questions?.map((sub) => sub.text ?? '') ?? []
  })

  const flowRevision = computed(() => Math.max(runningRevision.value, researchReviewRounds.value + 1, 1))
  const flowSubQuestionTotal = computed(() => {
    const facts = researchFacts.value
    if (typeof facts?.sub_question_total === 'number' && facts.sub_question_total > 0) {
      return facts.sub_question_total
    }
    return flowQuestions.value.length
  })
  const flowFinished = computed(() => researchFinished.value)

  const narrationStage = computed(() =>
    `${narrationJobState.value}:${(researchFacts.value?.phase ?? '').trim()}:${runningRevision.value}:${(researchFacts.value?.text ?? '').trim()}`,
  )

  const narrationInput = computed(() => ({
    state: narrationJobState.value,
    finished: researchFinished.value,
    total: researchTotal.value,
    current: '',
    questions: runningQuestions.value,
    plan: runningPlan.value,
    facts: researchFacts.value,
    revision: runningRevision.value,
    cycle: narrationCycle.value,
    question: researchQuestion.value,
    method: pinnedQuestionMethod.value,
  }))

  const narrationDetailRaw = computed(() => {
    if (researchState.value === 'failed' && researchStatusError.value !== '') {
      return researchStatusError.value
    }
    if (!researchNarrationLive.value) return ''
    const summarized = researchDetail(narrationInput.value).trim()
    if (summarized !== '') return summarized
    return researchCurrent.value.trim()
  })

  function uniqueFlavourLines(lines: string[]): string[] {
    const seen = new Set<string>()
    const out: string[] = []
    for (const raw of lines) {
      const line = raw.trim()
      if (line === '' || seen.has(line)) continue
      seen.add(line)
      out.push(line)
    }
    return out
  }

  function usableFlavourLines(lines: string[] | undefined): string[] {
    return uniqueFlavourLines(lines ?? []).filter((line) => line !== 'Initializing...')
  }

  const narrationFlavourLines = computed<string[]>(() => {
    if (!researchNarrationLive.value) return []
    const key = flavourKey(
      narrationJobState.value,
      (researchFacts.value?.phase ?? '').trim(),
      runningRevision.value,
    )
    const dynamicLines = usableFlavourLines(researchFacts.value?.flavour)
    if (dynamicLines.length > 0 && researchFacts.value?.flavour_key === key) {
      return dynamicLines
    }
    if (key === 'planning' && planningStatusLines.value.length > 0 && !planningStatusPending.value) {
      return uniqueFlavourLines(planningStatusLines.value)
    }
    if (key === 'planning' && planningStatusPending.value) {
      return ['Initializing...']
    }
    return uniqueFlavourLines(
      flavourLines(key, {
        plan: runningPlan.value,
        questions: runningQuestions.value,
        finished: researchFinished.value,
        question: researchQuestion.value,
        cycle: narrationCycle.value,
      }),
    )
  })

  const narrationFlavour = computed(() => narrationFlavourLines.value.join('\n'))

  function feedNarration(detail: string, flavour: string, stage: string, raw: string): void {
    const message: NarrationMessage = {
      detail,
      flavour,
      flavours: narrationFlavourLines.value,
      stage,
      scope: narrationJobState.value,
      raw,
    }
    narration.feed(message)
  }

  watch(
    [researchNarrationLive, narrationDetailRaw, narrationFlavour, narrationStage] as const,
    ([running, detail, flavour, stage]) => {
      if (!running) {
        lastNarrationStage = ''
        lastNarrationDetail = ''
        narration.reset()
        return
      }
      if (detail === '' && flavour === '') return
      if (stage === lastNarrationStage && detail === lastNarrationDetail) return
      lastNarrationStage = stage
      lastNarrationDetail = detail
      feedNarration(detail, flavour, stage, researchCurrent.value.trim() || detail)
    },
    { immediate: true },
  )

  watch(narrationFlavour, () => {
    if (!researchNarrationLive.value) return
    feedNarration(narrationDetailRaw.value, narrationFlavour.value, narrationStage.value, researchCurrent.value.trim() || narrationDetailRaw.value)
  })

  watch(
    () => (researchNarrationLive.value ? narrationJobState.value : ''),
    (runningKey, _old, onCleanup) => {
      if (runningKey === '') {
        narrationCycle.value = 0
        return
      }
      narrationCycle.value = 0
      const timer = setInterval(() => {
        narrationCycle.value += 1
      }, 5000)
      onCleanup(() => clearInterval(timer))
    },
    { immediate: true },
  )

  return {
    showResearchStatus,
    researchNarrationLive,
    hideScopeStrip,
    narration,
    narrationCycle,
    narrationJobState,
    flowStackVisible,
    flowQuestions,
    flowRevision,
    flowSubQuestionTotal,
    flowFinished,
    narrationStage,
    narrationInput,
    narrationDetailRaw,
    narrationFlavourLines,
    narrationFlavour,
    uniqueFlavourLines,
    usableFlavourLines,
  }
}
