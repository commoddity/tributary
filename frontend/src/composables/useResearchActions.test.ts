import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useResearchActions } from '@/composables/useResearchActions'
import type { ResearchJob } from '@/lib/research'

const approveResearchMock = vi.fn()
const clarifyResearchMock = vi.fn()
const compileResearchMock = vi.fn()
const createResearchMock = vi.fn()
const editResearchMock = vi.fn()
const getResearchMock = vi.fn()
const planningStatusMock = vi.fn()
const savePlanMock = vi.fn()
const clearCheckpointMock = vi.fn()

vi.mock('@/lib/research', () => ({
  approveResearch: (...a: unknown[]) => approveResearchMock(...a),
  clarifyResearch: (...a: unknown[]) => clarifyResearchMock(...a),
  compileResearch: (...a: unknown[]) => compileResearchMock(...a),
  createResearch: (...a: unknown[]) => createResearchMock(...a),
  editResearch: (...a: unknown[]) => editResearchMock(...a),
  getResearch: (...a: unknown[]) => getResearchMock(...a),
  planningStatus: (...a: unknown[]) => planningStatusMock(...a),
  savePlan: (...a: unknown[]) => savePlanMock(...a),
  clearResearchCheckpoint: (...a: unknown[]) => clearCheckpointMock(...a),
}))

vi.mock('@/lib/export', () => ({
  downloadExport: vi.fn(async () => {}),
  exportURL: () => 'http://x/export',
}))

vi.mock('@/lib/research-narration', () => ({
  planningStatusText: () => 'Working.',
  researchDetail: () => '',
}))

function makeDeps(overrides: Record<string, unknown> = {}) {
  const run = {
    researchState: ref(''),
    researchJobId: ref(''),
    researchStatus: ref(''),
    researchStatusError: ref(''),
    researchFinished: ref(0),
    researchTotal: ref(0),
    researchDoneSubs: ref(new Set<string>()),
    researchFacts: ref<Record<string, unknown> | null>(null),
    researchReviewRounds: ref(0),
    researchStartedAt: ref(0),
    researchQuestion: ref(''),
    startedQuestions: ref<string[]>([]),
    enterRunningResearch: vi.fn(),
  }
  const deps = {
    messages: ref<ChatMessage[]>([]),
    conversationId: ref('conv-1'),
    streaming: ref(false),
    clarifying: ref(false),
    planningStatusLines: ref<string[]>([]),
    planningStatusPending: ref(false),
    submittedMethod: ref(''),
    liveJobId: ref(''),
    activePlan: ref<ChatMessage | null>(null),
    researchMethods: ref<{ name: string; needs_range?: boolean; works_mode?: string }[]>([
      { name: 'literature-review' },
    ]),
    scopeMethod: ref('literature-review'),
    scopeKindsOn: ref<string[]>(['book']),
    scopeNewsMode: ref<'all' | 'only' | 'exclude'>('all'),
    scopeAllTime: ref(true),
    scopeFrom: ref(''),
    scopeTo: ref(''),
    scopeWorks: ref<string[]>([]),
    scopeFocusOnly: ref(false),
    journalismCount: ref(-1),
    stagedAdded: ref<string[]>([]),
    stagedRemoved: ref<string[]>([]),
    planStagedExcluded: ref<string[]>([]),
    latestReportJobId: ref(''),
    usableFlavourLines: (lines: string[] | undefined) => lines ?? [],
    run,
    router: { replace: vi.fn() },
    loadConversation: vi.fn(async () => {}),
    refreshConversations: vi.fn(async () => {}),
    collapseSidePanels: vi.fn(),
    raise: vi.fn(),
    restoreComposer: vi.fn(),
    clearPlanStage: vi.fn(),
    startPlanFinishing: vi.fn(),
    turnRevealKeys: () => new Set<string>(),
    suppressExistingTurnReveals: vi.fn(),
    openResumeChoice: vi.fn(async () => 'resume' as const),
    followResearch: vi.fn(async () => {}),
    setLoadingThread: vi.fn(),
    setClarifyAbort: vi.fn(),
    ...overrides,
  }
  const actions = useResearchActions(deps as never)
  return { actions, deps, run }
}

function job(overrides: Partial<ResearchJob> = {}): ResearchJob {
  return {
    id: 'job-1',
    state: 'awaiting_review',
    question: 'Q',
    plan: { sub_questions: [] },
    review_rounds: 0,
    evidence_count: 0,
    ...overrides,
  } as ResearchJob
}

describe('useResearchActions', () => {
  it('asks clarification and keeps server-stored turns', async () => {
    clarifyResearchMock.mockImplementation(
      async (_id: string, _q: string, onEvent: (ev: { event: string; data: Record<string, unknown> }) => void) => {
        onEvent({ event: 'meta', data: {} })
        onEvent({ event: 'token', data: { text: 'Answer' } })
        onEvent({ event: 'done', data: {} })
      },
    )
    const { actions, deps, run } = makeDeps({ conversationId: ref('') })
    await actions.askClarification('job-1', 'Why?')
    expect(deps.restoreComposer).not.toHaveBeenCalled()
    expect(run.researchStatusError.value).toBe('')
    expect(deps.setClarifyAbort).toHaveBeenCalled()
  })

  it('restores the composer when clarification wrote nothing', async () => {
    clarifyResearchMock.mockRejectedValue(new Error('nope'))
    const { actions, deps } = makeDeps({ conversationId: ref('') })
    await actions.askClarification('job-1', 'Why?')
    expect(deps.restoreComposer).toHaveBeenCalledWith('Why?')
    expect(deps.raise).toHaveBeenCalled()
  })

  it('approves a plan and follows the job', async () => {
    approveResearchMock.mockResolvedValue(job())
    const { actions, deps, run } = makeDeps()
    await actions.startResearch('job-1', 3)
    expect(approveResearchMock).toHaveBeenCalledWith('job-1')
    expect(deps.followResearch).toHaveBeenCalledWith('job-1')
    expect(run.enterRunningResearch).toHaveBeenCalledWith('job-1', 3)
    expect(deps.collapseSidePanels).toHaveBeenCalled()
    expect(deps.streaming.value).toBe(false)
  })

  it('clears the checkpoint before approving a fresh start', async () => {
    approveResearchMock.mockResolvedValue(job())
    const { actions } = makeDeps()
    await actions.runApproval('job-1', 'fresh')
    expect(clearCheckpointMock).toHaveBeenCalledWith('job-1')
  })

  it('returns the plan to review when approval fails', async () => {
    approveResearchMock.mockRejectedValue(new Error('nope'))
    const { actions, deps, run } = makeDeps()
    await actions.runApproval('job-1', 'resume')
    expect(run.researchState.value).toBe('awaiting_review')
    expect(deps.raise).toHaveBeenCalled()
  })

  it('asks the resume choice when a stopped plan already read the corpus', async () => {
    getResearchMock.mockResolvedValue(job({ evidence_count: 4 }))
    approveResearchMock.mockResolvedValue(job())
    const openResumeChoice = vi.fn(async () => 'fresh' as const)
    const { actions, deps } = makeDeps({ openResumeChoice })
    await actions.submitPlanResearch('job-1', 2)
    expect(openResumeChoice).toHaveBeenCalled()
    expect(clearCheckpointMock).toHaveBeenCalledWith('job-1')
    expect(deps.followResearch).toHaveBeenCalled()
  })

  it('returns to review when the resume choice is dismissed', async () => {
    getResearchMock.mockResolvedValue(job({ evidence_count: 4 }))
    const openResumeChoice = vi.fn(async () => null)
    const { actions, deps, run } = makeDeps({ openResumeChoice })
    await actions.submitPlanResearch('job-1', 2)
    expect(deps.streaming.value).toBe(false)
    expect(run.researchState.value).toBe('awaiting_review')
    expect(approveResearchMock).not.toHaveBeenCalled()
  })

  it('stages and clears plan change mirrors around a plan edit', async () => {
    getResearchMock.mockResolvedValue(job({ plan_revision: 2, plan: { sub_questions: [{ text: 'a' }] } }))
    savePlanMock.mockResolvedValue(job({ state: 'awaiting_review', plan_revision: 3 }))
    const { actions, deps, run } = makeDeps()
    await actions.applyPlanChange('job-1', {
      method: 'literature-review',
      addedSources: ['Book A'],
      removedSources: ['Book B'],
      excludedSources: ['Book C'],
      instruction: '',
    } as never)
    expect(deps.stagedAdded.value).toEqual([])
    expect(deps.stagedRemoved.value).toEqual([])
    expect(deps.clearPlanStage).toHaveBeenCalledWith('job-1')
    expect(run.researchState.value).toBe('awaiting_review')
    expect(deps.streaming.value).toBe(false)
  })

  it('applies focus stage changes by saving the diffed plan', async () => {
    getResearchMock.mockResolvedValue(job({ plan_revision: 1, plan: { sub_questions: [{ text: 'Q1' }] } }))
    savePlanMock.mockResolvedValue(job({ state: 'awaiting_review' }))
    const { actions } = makeDeps()
    await actions.applyFocusStage('job-1', { method: '', addedSources: [], instruction: '', focusOnly: true } as never)
    expect(savePlanMock).toHaveBeenCalled()
  })

  it('submits a first question, creating a job and following it', async () => {
    planningStatusMock.mockResolvedValue(['Planning line'])
    createResearchMock.mockResolvedValue(
      job({ id: 'job-9', state: 'planning', conversation_id: 'conv-new' }),
    )
    const { actions, deps, run } = makeDeps({ conversationId: ref('') })
    await actions.askResearch('What happened?')
    expect(createResearchMock).toHaveBeenCalled()
    expect(deps.collapseSidePanels).toHaveBeenCalled()
    expect(deps.followResearch).toHaveBeenCalled()
    expect(run.researchState.value).toBe('planning')
    expect(deps.router.replace).toHaveBeenCalled()
  })

  it('keeps the side panels open when asking a follow-up question', async () => {
    planningStatusMock.mockResolvedValue(['Planning line'])
    createResearchMock.mockResolvedValue(job({ id: 'job-9', state: 'planning' }))
    const { actions, deps } = makeDeps()
    await actions.askResearch('What changed?', 'job-1', 'literature-review', [], false)
    expect(deps.collapseSidePanels).not.toHaveBeenCalled()
  })

  it('starts a fresh elapsed clock as soon as a new run begins planning', async () => {
    planningStatusMock.mockResolvedValue(['Planning line'])
    let release: ((value: ResearchJob) => void) | undefined
    createResearchMock.mockImplementation(
      () =>
        new Promise<ResearchJob>((resolve) => {
          release = resolve
        }),
    )
    const { actions, run } = makeDeps()
    const previousStart = Date.now() - 32 * 60 * 1000
    run.researchStartedAt.value = previousStart
    run.researchState.value = 'done'
    const pending = actions.askResearch('What does the corpus say?')
    await Promise.resolve()
    expect(run.researchState.value).toBe('planning')
    expect(run.researchStartedAt.value).toBeGreaterThan(previousStart)
    expect(Date.now() - run.researchStartedAt.value).toBeLessThan(2000)
    const started = run.researchStartedAt.value
    release?.(job({ id: 'job-2', state: 'planning' }))
    await pending
    expect(run.researchStartedAt.value).toBe(started)
  })

  it('starts a fresh elapsed clock as soon as a follow-up begins planning', async () => {
    planningStatusMock.mockResolvedValue(['Planning line'])
    let release: ((value: ResearchJob) => void) | undefined
    createResearchMock.mockImplementation(
      () =>
        new Promise<ResearchJob>((resolve) => {
          release = resolve
        }),
    )
    const { actions, run } = makeDeps()
    const previousStart = Date.now() - 32 * 60 * 1000
    run.researchStartedAt.value = previousStart
    run.researchJobId.value = 'job-1'
    run.researchState.value = 'done'
    const pending = actions.askResearch('What changed?', 'job-1', 'simple-retrieval', [], false)
    await Promise.resolve()
    expect(run.researchState.value).toBe('planning')
    expect(run.researchStartedAt.value).toBeGreaterThan(previousStart)
    expect(Date.now() - run.researchStartedAt.value).toBeLessThan(2000)
    const started = run.researchStartedAt.value
    release?.(job({ id: 'job-2', state: 'planning' }))
    await pending
    expect(run.researchStartedAt.value).toBe(started)
  })

  it('detaches the finished job before a follow-up starts planning', async () => {
    planningStatusMock.mockResolvedValue(['Planning line'])
    let release: ((value: ResearchJob) => void) | undefined
    createResearchMock.mockImplementation(
      () =>
        new Promise<ResearchJob>((resolve) => {
          release = resolve
        }),
    )
    const { actions, deps, run } = makeDeps()
    run.researchJobId.value = 'job-1'
    deps.liveJobId.value = 'job-1'
    run.researchState.value = 'done'
    const pending = actions.askResearch('What changed?', 'job-1', 'simple-retrieval', [], false)
    await Promise.resolve()
    expect(run.researchState.value).toBe('planning')
    expect(run.researchJobId.value).toBe('')
    expect(deps.liveJobId.value).toBe('')
    release?.(job({ id: 'job-2', state: 'planning' }))
    await pending
    expect(run.researchJobId.value).toBe('job-2')
  })

  it('restores the composer when starting research fails', async () => {
    planningStatusMock.mockResolvedValue([])
    createResearchMock.mockRejectedValue(new Error('down'))
    const { actions, deps, run } = makeDeps()
    await actions.askResearch('Question?')
    expect(deps.restoreComposer).toHaveBeenCalledWith('Question?')
    expect(run.researchState.value).toBe('')
    expect(run.researchStartedAt.value).toBe(0)
    expect(deps.streaming.value).toBe(false)
  })
})
