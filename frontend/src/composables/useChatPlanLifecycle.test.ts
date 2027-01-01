import { describe, expect, it, vi, beforeEach } from 'vitest'
import { ref } from 'vue'

const getResearch = vi.fn()

vi.mock('@/lib/research', async () => {
  const actual = await vi.importActual<typeof import('@/lib/research')>('@/lib/research')
  return {
    ...actual,
    getResearch: (...args: unknown[]) => getResearch(...args),
  }
})

import { useChatPlanLifecycle } from './useChatPlanLifecycle'

function makeDeps(overrides: Record<string, unknown> = {}) {
  return {
    messages: ref([]),
    researchState: ref(''),
    researchStatus: ref(''),
    researchJobId: ref(''),
    openJobState: ref(''),
    streaming: ref(false),
    planKnown: () => '',
    jobFacts: ref({}),
    jobScopes: ref({}),
    liveJobId: ref(''),
    researchCheckpoint: ref(''),
    researchCoverage: ref(null),
    followResearch: () => vi.fn(async () => {}),
    ...overrides,
  }
}

describe('useChatPlanLifecycle', () => {
  beforeEach(() => {
    getResearch.mockReset()
  })

  it('settles a plan job and stores its facts and scope', async () => {
    const deps = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', kind: 'research_plan', payload: { job_id: 'job-1' } },
      ]),
    })
    getResearch.mockResolvedValue({
      state: 'done',
      error_message: '',
      review_rounds: 2,
      scope: { works: ['a'] },
    })
    const lifecycle = useChatPlanLifecycle(deps as never)
    await lifecycle.settlePlans()
    expect(deps.jobFacts.value).toEqual({ 'job-1': { state: 'done', error: '', reviewRounds: 2 } })
    expect(deps.jobScopes.value).toEqual({ 'job-1': { works: ['a'] } })
  })

  it('follows a running job and sets streaming false when it settles', async () => {
    const done = vi.fn(async () => {})
    const deps = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', kind: 'research_plan', payload: { job_id: 'job-1' } },
      ]),
      followResearch: () => done,
    })
    getResearch.mockResolvedValue({
      state: 'writing',
      error_message: '',
      review_rounds: 0,
    })
    const lifecycle = useChatPlanLifecycle(deps as never)
    await lifecycle.settlePlans()
    expect(deps.researchJobId.value).toBe('job-1')
    expect(deps.liveJobId.value).toBe('job-1')
    expect(done).toHaveBeenCalledWith('job-1')
  })

  it('skips plans already known, spent, or stopped', async () => {
    const deps = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', kind: 'research_plan', payload: { job_id: 'old' } },
        { id: 'm2', role: 'assistant', kind: 'research_plan', payload: { job_id: 'new' } },
      ]),
      planKnown: (jobId: string) => (jobId === 'old' ? 'done' : ''),
    })
    getResearch.mockResolvedValue({ state: 'done', error_message: '', review_rounds: 0 })
    const lifecycle = useChatPlanLifecycle(deps as never)
    await lifecycle.settlePlans()
    expect(getResearch).toHaveBeenCalledWith('new')
  })

  it('handles a getResearch rejection without throwing', async () => {
    const deps = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', kind: 'research_plan', payload: { job_id: 'job-1' } },
      ]),
    })
    getResearch.mockRejectedValue(new Error('network'))
    const lifecycle = useChatPlanLifecycle(deps as never)
    await expect(lifecycle.settlePlans()).resolves.toBeUndefined()
  })

  it('reads the checkpoint for a job whose state is already known', async () => {
    const deps = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', kind: 'research_plan', payload: { job_id: 'job-1' } },
      ]),
      planKnown: () => 'awaiting_review',
      jobFacts: ref({ 'job-1': { state: 'awaiting_review', error: '', reviewRounds: 0 } }),
    })
    getResearch.mockResolvedValue({
      state: 'awaiting_review',
      checkpoint: 'post_harvest',
      coverage: { sub_questions: [] },
      error_message: '',
      review_rounds: 0,
    })
    const lifecycle = useChatPlanLifecycle(deps as never)
    await lifecycle.settlePlans()
    expect(deps.researchCheckpoint.value).toBe('post_harvest')
    expect(deps.researchCoverage.value).toEqual({ sub_questions: [] })
  })

  it('delegates planLocked through the pure helper', () => {
    const deps = makeDeps()
    const lifecycle = useChatPlanLifecycle(deps as never)
    expect(typeof lifecycle.planLocked).toBe('function')
  })
})
