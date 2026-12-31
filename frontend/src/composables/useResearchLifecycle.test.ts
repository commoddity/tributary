import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useResearchLifecycle } from '@/composables/useResearchLifecycle'
import type { ResearchJob } from '@/lib/research'

const stopResearchMock = vi.fn()
const getResearchMock = vi.fn()
const followResearchEventsMock = vi.fn()

vi.mock('@/lib/research', () => ({
  stopResearch: (...args: unknown[]) => stopResearchMock(...args),
  getResearch: (...args: unknown[]) => getResearchMock(...args),
  followResearchEvents: (...args: unknown[]) => followResearchEventsMock(...args),
}))

function job(overrides: Partial<ResearchJob> = {}): ResearchJob {
  return {
    id: 'job-1',
    state: 'awaiting_review',
    question: 'Q',
    plan: { sub_questions: [] },
    review_rounds: 1,
    evidence_count: 0,
    ...overrides,
  } as ResearchJob
}

function makeLifecycle(overrides: Record<string, unknown> = {}) {
  const runState = {
    researchState: ref('harvesting'),
    researchJobId: ref('job-1'),
    researchStatus: ref(''),
    researchStatusError: ref(''),
    researchCurrent: ref('reading'),
    researchFinished: ref(1),
    researchTotal: ref(2),
    researchDoneSubs: ref(new Set<string>()),
    researchFacts: ref<Record<string, unknown> | null>({ phase: 'reading' }),
    researchReviewRounds: ref(0),
    researchCheckpoint: ref(''),
    researchCoverage: ref<import('@/lib/research').ResearchCoverage | null>(null),
    jobFacts: ref<Record<string, { state: string; error: string; reviewRounds?: number }>>({}),
    researchJobToCancel: () => 'job-1',
    applyStatusEvent: vi.fn(() => false),
    applyProgressEvent: vi.fn(() => false),
  }
  const deps = {
    messages: ref<ChatMessage[]>([]),
    conversationId: ref('conv-1'),
    streaming: ref(true),
    clarifying: ref(false),
    dockOpen: ref(false),
    liveJobId: ref('job-1'),
    clarifyAbort: () => null,
    stop: vi.fn(),
    loadConversation: vi.fn(async () => {}),
    raise: vi.fn(),
    suppressExistingTurnReveals: vi.fn(),
    startReportFinishing: vi.fn(),
    startResearch: vi.fn(async () => {}),
    run: runState,
    ...overrides,
  }
  const lifecycle = useResearchLifecycle(deps as never)
  return { lifecycle, deps, runState }
}

describe('useResearchLifecycle', () => {
  it('asks before cancelling a running research job', () => {
    const { lifecycle, deps, runState } = makeLifecycle()
    lifecycle.requestStop()
    expect(lifecycle.confirmCancelResearch.value).toBe(true)
    expect(deps.stop).not.toHaveBeenCalled()
    runState.researchState.value = 'done'
    lifecycle.requestStop()
    expect(deps.stop).toHaveBeenCalled()
  })

  it('aborts clarification instead of stopping when clarifying', () => {
    const abort = vi.fn()
    const { lifecycle, deps } = makeLifecycle({
      clarifying: ref(true),
      clarifyAbort: () => ({ abort } as unknown as AbortController),
    })
    lifecycle.requestStop()
    expect(abort).toHaveBeenCalled()
    expect(deps.stop).not.toHaveBeenCalled()
  })

  it('resolves the resume choice dialog with the chosen option', async () => {
    const { lifecycle } = makeLifecycle()
    const promise = lifecycle.openResumeChoice('job-1', job({ evidence_count: 3 }))
    expect(lifecycle.resumeChoiceOpen.value).toBe(true)
    expect(lifecycle.resumeChoiceDescription.value).toContain('3 passages kept')
    lifecycle.resolveResumeChoice('fresh')
    await expect(promise).resolves.toBe('fresh')
    expect(lifecycle.resumeChoiceOpen.value).toBe(false)
  })

  it('describes a stopped plan with no kept passages', async () => {
    const { lifecycle } = makeLifecycle()
    const promise = lifecycle.openResumeChoice('job-1', job({ evidence_count: 0 }))
    expect(lifecycle.resumeChoiceDescription.value).toContain('Resume from the checkpoint')
    lifecycle.resolveResumeChoice(null)
    await expect(promise).resolves.toBeNull()
  })

  it('stops a running job, records its state, and opens review dock', async () => {
    stopResearchMock.mockResolvedValue(job({ state: 'awaiting_review', review_rounds: 2 }))
    const { lifecycle, deps, runState } = makeLifecycle()
    await lifecycle.cancelRunningResearch()
    expect(stopResearchMock).toHaveBeenCalledWith('job-1')
    expect(runState.researchState.value).toBe('awaiting_review')
    expect(runState.researchFinished.value).toBe(0)
    expect(runState.jobFacts.value['job-1']).toEqual({
      state: 'awaiting_review',
      error: '',
      reviewRounds: 2,
    })
    expect(deps.dockOpen.value).toBe(true)
    expect(deps.stop).toHaveBeenCalled()
  })

  it('raises when stopping a job fails', async () => {
    stopResearchMock.mockRejectedValue(new Error('boom'))
    const { lifecycle, deps } = makeLifecycle()
    await lifecycle.cancelRunningResearch()
    expect(deps.raise).toHaveBeenCalled()
  })

  it('opens the plan dock and marks the job awaiting review', () => {
    const messages = ref<ChatMessage[]>([
      {
        id: 'p1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_plan',
        payload: { job_id: 'job-1', sub_questions: [{ text: 'Q1' }] },
      } as ChatMessage,
    ])
    const { lifecycle, deps, runState } = makeLifecycle({ messages })
    lifecycle.openPlanDockFor('job-1')
    expect(deps.dockOpen.value).toBe(true)
    expect(runState.jobFacts.value['job-1'].state).toBe('awaiting_review')
  })

  it('resumes a stopped job with the plan sub-question count', async () => {
    const messages = ref<ChatMessage[]>([
      {
        id: 'p1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_plan',
        payload: { job_id: 'job-1', sub_questions: [{ text: 'Q1' }, { text: 'Q2' }] },
      } as ChatMessage,
    ])
    const { lifecycle, deps, runState } = makeLifecycle({ messages, streaming: ref(false) })
    await lifecycle.resumeStoppedResearch('job-1')
    expect(runState.researchJobId.value).toBe('job-1')
    expect(deps.dockOpen.value).toBe(false)
    expect(deps.startResearch).toHaveBeenCalledWith('job-1', 2)
  })

  it('follows a job to a terminal state and starts report finishing on done', async () => {
    const { lifecycle, deps, runState } = makeLifecycle()
    runState.researchState.value = 'harvesting'
    followResearchEventsMock.mockImplementation(
      (_jobId: string, onEvent: (ev: { event: string }) => void) => {
        onEvent({ event: 'done' })
        return Promise.resolve()
      },
    )
    await lifecycle.followResearch('job-1')
    expect(deps.suppressExistingTurnReveals).toHaveBeenCalled()
    await flushPromises()
    expect(deps.loadConversation).toHaveBeenCalledWith('conv-1', { force: true })
  })

  it('follows a settled job to done after more than fifteen minutes of active work', async () => {
    vi.useFakeTimers()
    try {
      const { lifecycle, deps, runState } = makeLifecycle()
      runState.researchState.value = 'writing'
      let current = job({ state: 'writing', review_rounds: 1 })
      getResearchMock.mockImplementation(async () => current)
      followResearchEventsMock.mockImplementation((_id: string, _onEvent: (ev: { event: string }) => void, signal: AbortSignal) => new Promise<void>((resolve) => {
        signal.addEventListener('abort', () => resolve(), { once: true })
      }))
      const following = lifecycle.followResearch('job-1')
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(16 * 60 * 1000)
      expect(deps.loadConversation).toHaveBeenCalledTimes(1)
      current = job({ state: 'done', review_rounds: 1 })
      await vi.advanceTimersByTimeAsync(4000)
      await following
      expect(deps.loadConversation).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })

  it('resolves when the backend job reaches done', async () => {
    const { lifecycle, deps } = makeLifecycle()
    followResearchEventsMock.mockImplementation(() => Promise.resolve())
    getResearchMock.mockResolvedValue(job({ state: 'done', review_rounds: 1 }))
    await lifecycle.followResearch('job-1')
    expect(deps.loadConversation).toHaveBeenCalledTimes(2)
  })
})
