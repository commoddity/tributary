import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'

import { useResearchFlow } from '@/composables/useResearchFlow'

function makeFlow() {
  const researchStatus = ref('')
  const researchState = ref('')
  const researchJobId = ref('')
  const liveJobId = ref('')
  const researchStatusError = ref('')
  const researchCurrent = ref('')
  const researchFinished = ref(0)
  const researchTotal = ref(0)
  const researchQuestion = ref('')
  const researchFacts = ref<Parameters<typeof useResearchFlow>[0]['researchFacts']['value']>(null)
  const researchReviewRounds = ref(0)
  const runningQuestions = ref<string[]>([])
  const runningPlan = ref<Parameters<typeof useResearchFlow>[0]['runningPlan']['value']>(null)
  const runningRevision = ref(1)
  const openJobState = ref('')
  const planFinishing = ref(false)
  const pinnedQuestionMethod = ref('')
  const planningStatusLines = ref<string[]>([])
  const planningStatusPending = ref(false)

  const flow = useResearchFlow({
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
    runningResearchState: (state) => state === 'planning' || state === 'harvesting' || state === 'writing' || state === 'reviewing',
  })

  return {
    flow,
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
  }
}

describe('useResearchFlow', () => {
  it('shows research status for active states but not awaiting review or done', () => {
    const { flow, researchState } = makeFlow()
    expect(flow.showResearchStatus.value).toBe(false)
    researchState.value = 'awaiting_review'
    expect(flow.showResearchStatus.value).toBe(false)
    researchState.value = 'harvesting'
    expect(flow.showResearchStatus.value).toBe(true)
    researchState.value = 'done'
    expect(flow.showResearchStatus.value).toBe(false)
  })

  it('shows research status when a status override is active', () => {
    const { flow, researchStatus, researchState } = makeFlow()
    researchStatus.value = 'switching'
    researchState.value = 'done'
    expect(flow.showResearchStatus.value).toBe(true)
  })

  it('marks narration live for an active status or running open job', () => {
    const { flow, researchStatus, openJobState } = makeFlow()
    expect(flow.researchNarrationLive.value).toBe(false)
    researchStatus.value = 'planning'
    expect(flow.researchNarrationLive.value).toBe(true)
    researchStatus.value = ''
    openJobState.value = 'writing'
    expect(flow.researchNarrationLive.value).toBe(true)
    openJobState.value = 'awaiting_review'
    expect(flow.researchNarrationLive.value).toBe(false)
  })

  it('hides the scope strip exactly when narration is live', () => {
    const { flow, researchStatus } = makeFlow()
    expect(flow.hideScopeStrip.value).toBe(false)
    researchStatus.value = 'planning'
    expect(flow.hideScopeStrip.value).toBe(true)
  })

  it('hides the flow stack for a historical job not currently live', () => {
    const { flow, researchState, researchStatus, researchJobId, liveJobId } = makeFlow()
    researchState.value = 'harvesting'
    researchJobId.value = 'job-1'
    liveJobId.value = 'job-2'
    expect(flow.flowStackVisible.value).toBe(false)
    liveJobId.value = 'job-1'
    expect(flow.flowStackVisible.value).toBe(true)
    researchStatus.value = 'switching'
    expect(flow.flowStackVisible.value).toBe(false)
  })

  it('shows the flow stack for awaiting review only while the plan is finishing', () => {
    const { flow, researchState, planFinishing } = makeFlow()
    researchState.value = 'awaiting_review'
    expect(flow.flowStackVisible.value).toBe(false)
    planFinishing.value = true
    expect(flow.flowStackVisible.value).toBe(true)
  })

  it('derives flow questions from running questions, falling back to the plan', () => {
    const { flow, runningQuestions, runningPlan } = makeFlow()
    runningQuestions.value = ['Q1', 'Q2']
    expect(flow.flowQuestions.value).toEqual(['Q1', 'Q2'])
    runningQuestions.value = []
    runningPlan.value = { sub_questions: [{ text: 'P1' }, { text: 'P2' }] } as Parameters<
      typeof useResearchFlow
    >[0]['runningPlan']['value']
    expect(flow.flowQuestions.value).toEqual(['P1', 'P2'])
  })

  it('derives flow revision and sub-question total from facts and plan', () => {
    const { flow, researchReviewRounds, runningRevision, researchFacts, runningQuestions } = makeFlow()
    researchReviewRounds.value = 2
    expect(flow.flowRevision.value).toBe(3)
    runningRevision.value = 5
    expect(flow.flowRevision.value).toBe(5)
    researchFacts.value = { sub_question_total: 4 } as never
    expect(flow.flowSubQuestionTotal.value).toBe(4)
    researchFacts.value = null
    runningQuestions.value = ['a', 'b']
    expect(flow.flowSubQuestionTotal.value).toBe(2)
  })

  it('uses the status error as detail for a failed job', () => {
    const { flow, researchState, researchStatusError } = makeFlow()
    researchState.value = 'failed'
    researchStatusError.value = 'The planner failed.'
    expect(flow.narrationDetailRaw.value).toBe('The planner failed.')
  })

  it('returns the empty detail when narration is not live', () => {
    const { flow } = makeFlow()
    expect(flow.narrationDetailRaw.value).toBe('')
    expect(flow.narrationFlavourLines.value).toEqual([])
  })

  it('returns Initializing flavour while planning status is pending', () => {
    const { flow, researchStatus, planningStatusPending } = makeFlow()
    researchStatus.value = 'planning'
    planningStatusPending.value = true
    expect(flow.narrationFlavourLines.value).toEqual(['Initializing...'])
  })

  it('deduplicates and trims unique flavour lines', () => {
    const { flow } = makeFlow()
    expect(flow.uniqueFlavourLines([' a ', 'a', '', 'b'])).toEqual(['a', 'b'])
    expect(flow.usableFlavourLines(['Initializing...', 'x', 'x'])).toEqual(['x'])
  })

  it('feeds the narrator when narration turns live', async () => {
    const { flow, researchStatus } = makeFlow()
    researchStatus.value = 'planning'
    await nextTick()
    expect(flow.narration.detail.value).not.toBeUndefined()
  })
})
