import { computed, ref, watch, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchProgressFacts, ResearchPlanShape } from '@/lib/research-narration'
import type { ResearchTurnPayload } from '@/lib/api'
import type { ResearchEvent, ResearchCoverage } from '@/lib/research'
import {
  eventFactsFromProgress,
  mergeFlowPassages,
  runningRevisionNumber,
  subQuestionDoneKey,
} from '@/lib/plan-diff'

export type FlowPassage = { title: string; text: string; authors?: string[]; chunk_id?: number }

export function useResearchRun(deps: {
  messages: Ref<ChatMessage[]>
  liveJobId: Ref<string>
  onReload: () => Promise<void>
  onPlanFinishingStart: () => void
  onPlanFinishingClear: () => void
  onReportFinishingStart: () => void
  onReportFinishingClear: () => void
  onEnterRunning?: (jobId: string) => void
}) {
  const {
    messages,
    liveJobId,
    onReload,
    onPlanFinishingStart,
    onPlanFinishingClear,
    onReportFinishingStart,
    onReportFinishingClear,
    onEnterRunning,
  } = deps

  const researchJobId = ref('')
  const researchStatus = ref('')
  const researchState = ref('')
  const researchReviewRounds = ref(0)
  const researchStartedAt = ref(0)
  const researchTotal = ref(0)
  const researchFinished = ref(0)
  const researchDoneSubs = ref<Set<string>>(new Set())
  const researchStatusError = ref('')
  const researchCurrent = ref('')
  const researchFacts = ref<ResearchProgressFacts | null>(null)
  const researchQuestion = ref('')
  const startedQuestions = ref<string[]>([])
  const flowPassages = ref<FlowPassage[]>([])
  const jobFacts = ref<Record<string, { state: string; error: string; reviewRounds?: number }>>({})
  const jobScopes = ref<Record<string, ResearchTurnPayload['scope']>>({})
  const researchCheckpoint = ref('')
  const researchCoverage = ref<ResearchCoverage | null>(null)

  watch(
    () => researchFacts.value?.passages,
    (passages) => {
      if (!Array.isArray(passages) || passages.length === 0) return
      if (researchState.value !== 'harvesting' && researchState.value !== 'writing') return
      flowPassages.value = mergeFlowPassages(flowPassages.value, passages)
    },
  )

  watch(
    () => researchJobId.value,
    (jobId, oldJobId) => {
      if (jobId === oldJobId) return
      flowPassages.value = []
    },
  )

  watch(
    () => researchState.value,
    (next, prev) => {
      if (
        next === 'awaiting_review' &&
        prev === 'planning' &&
        researchJobId.value !== '' &&
        liveJobId.value === researchJobId.value
      ) {
        onPlanFinishingStart()
      } else if (next !== 'awaiting_review') {
        researchCheckpoint.value = ''
        researchCoverage.value = null
        onPlanFinishingClear()
      }
      if (
        next === 'done' &&
        prev !== 'done' &&
        researchJobId.value !== '' &&
        liveJobId.value === researchJobId.value
      ) {
        onReportFinishingStart()
      } else if (next !== 'done') {
        onReportFinishingClear()
      }
    },
  )

  const openJobState = computed(() => {
    if (researchState.value !== '') return researchState.value
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind !== 'research_plan' || !message.payload) continue
      return jobFacts.value[message.payload.job_id]?.state ?? ''
    }
    return ''
  })

  function planKnown(jobId: string): string {
    return jobFacts.value[jobId]?.state ?? ''
  }

  function researchJobToCancel(): string {
    if (researchJobId.value !== '') return researchJobId.value
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_plan' && message.payload?.job_id) return message.payload.job_id
    }
    return ''
  }

  const runningQuestions = computed<string[]>(() => {
    const jobId = researchJobId.value
    if (jobId === '') return []
    for (const message of messages.value) {
      if (message.kind === 'research_plan' && message.payload?.job_id === jobId) {
        return (message.payload.sub_questions ?? []).map((line) => line.text)
      }
    }
    return startedQuestions.value
  })

  const runningPlan = computed<ResearchPlanShape | null>(() => {
    const jobId = researchJobId.value
    if (jobId === '') return null
    for (const message of messages.value) {
      if (message.kind === 'research_plan' && message.payload?.job_id === jobId) {
        return message.payload as ResearchPlanShape
      }
    }
    return null
  })

  const runningRevision = computed(() => {
    const jobId = researchJobId.value
    if (jobId === '') return 1
    let stored = 0
    for (const message of messages.value) {
      if (message.kind === 'research_report' && message.payload?.job_id === jobId) {
        stored = Math.max(stored, message.payload.revision ?? 1)
      }
    }
    return runningRevisionNumber({
      stored,
      reviewRounds: researchReviewRounds.value,
      state: researchState.value,
    })
  })

  function enterRunningResearch(jobId: string, total = 0) {
    researchStatusError.value = ''
    onEnterRunning?.(jobId)
    const known = jobFacts.value[jobId]?.state ?? ''
    const hasPlan = messages.value.some(
      (message) => message.kind === 'research_plan' && message.payload?.job_id === jobId,
    )
    researchState.value = known === 'planning' || !hasPlan ? 'planning' : 'harvesting'
    researchJobId.value = jobId
    liveJobId.value = jobId
    researchReviewRounds.value = jobFacts.value[jobId]?.reviewRounds ?? 0
    researchStartedAt.value = Date.now()
    researchFinished.value = 0
    researchDoneSubs.value = new Set()
    researchTotal.value = total
  }

  function applyStatusEvent(ev: ResearchEvent): boolean {
    if (ev.event !== 'status') return false
    if (typeof ev.data.state === 'string' && ev.data.state !== researchState.value) {
      researchState.value = ev.data.state
      void onReload()
    }
    if (typeof ev.data.checkpoint === 'string') {
      researchCheckpoint.value = ev.data.checkpoint
    }
    if (ev.data.coverage && typeof ev.data.coverage === 'object') {
      researchCoverage.value = ev.data.coverage as ResearchCoverage
    }
    if (typeof ev.data.revision === 'number' && ev.data.revision > 0) {
      researchReviewRounds.value = ev.data.revision - 1
    }
    const sentence =
      typeof ev.data.error_message === 'string' ? ev.data.error_message : ev.data.error
    if (typeof sentence === 'string' && sentence !== '') {
      researchStatusError.value = sentence
    }
    return true
  }

  function applyProgressEvent(ev: ResearchEvent): boolean {
    if (ev.event !== 'progress') return false
    researchState.value = typeof ev.data.state === 'string' ? ev.data.state : 'harvesting'
    if (typeof ev.data.revision === 'number' && ev.data.revision > 0) {
      researchReviewRounds.value = ev.data.revision - 1
    }
    researchFacts.value = eventFactsFromProgress(ev.data)
    const doneKey = subQuestionDoneKey(ev.data)
    const hasPhase = typeof ev.data.phase === 'string'
    const hasState = typeof ev.data.state === 'string'
    if (!hasPhase && !hasState && doneKey !== '' && !researchDoneSubs.value.has(doneKey)) {
      const next = new Set(researchDoneSubs.value)
      next.add(doneKey)
      researchDoneSubs.value = next
      researchFinished.value = next.size
    }
    if (typeof ev.data.text === 'string') {
      researchCurrent.value = ev.data.text
    }
    return true
  }

  function resetOnJobStart(
    jobId: string,
    state: string,
    rounds: number,
    total: number,
    questions: string[],
  ) {
    researchJobId.value = jobId
    liveJobId.value = jobId
    researchState.value = state
    researchReviewRounds.value = rounds
    researchStartedAt.value = Date.now()
    researchFinished.value = 0
    researchDoneSubs.value = new Set()
    researchTotal.value = total
    startedQuestions.value = questions
    researchStatusError.value = ''
  }

  function recordJobFact(
    jobId: string,
    state: string,
    error = '',
    reviewRounds = jobFacts.value[jobId]?.reviewRounds ?? 0,
  ): void {
    jobFacts.value = {
      ...jobFacts.value,
      [jobId]: { state, error, reviewRounds },
    }
  }

  function recordJobScope(jobId: string, scope: ResearchTurnPayload['scope']): void {
    if (!scope) return
    jobScopes.value = { ...jobScopes.value, [jobId]: scope }
  }

  function resetRunState(): void {
    researchJobId.value = ''
    liveJobId.value = ''
    researchState.value = ''
    researchStatus.value = ''
    researchStatusError.value = ''
    researchTotal.value = 0
    researchFinished.value = 0
    researchDoneSubs.value = new Set()
    researchCurrent.value = ''
    researchFacts.value = null
    researchStartedAt.value = 0
    researchReviewRounds.value = 0
    startedQuestions.value = []
    researchCheckpoint.value = ''
    researchCoverage.value = null
  }

  return {
    researchJobId,
    researchStatus,
    researchState,
    researchReviewRounds,
    researchStartedAt,
    researchTotal,
    researchFinished,
    researchDoneSubs,
    researchStatusError,
    researchCurrent,
    researchFacts,
    researchQuestion,
    startedQuestions,
    flowPassages,
    jobFacts,
    jobScopes,
    researchCheckpoint,
    researchCoverage,
    openJobState,
    planKnown,
    researchJobToCancel,
    runningQuestions,
    runningPlan,
    runningRevision,
    enterRunningResearch,
    applyStatusEvent,
    applyProgressEvent,
    resetOnJobStart,
    recordJobFact,
    recordJobScope,
    resetRunState,
  }
}
