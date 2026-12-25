import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useResearchRun } from '@/composables/useResearchRun'
import type { ResearchEvent } from '@/lib/research'

function makeRun(liveJobId = ref('')) {
  const messages = ref<ChatMessage[]>([])
  const calls = {
    reload: vi.fn(async () => {}),
    planStart: vi.fn(),
    planClear: vi.fn(),
    reportStart: vi.fn(),
    reportClear: vi.fn(),
  }
  const run = useResearchRun({
    messages,
    liveJobId,
    onReload: calls.reload,
    onPlanFinishingStart: calls.planStart,
    onPlanFinishingClear: calls.planClear,
    onReportFinishingStart: calls.reportStart,
    onReportFinishingClear: calls.reportClear,
  })
  return { run, messages, liveJobId, calls }
}

function progress(data: ResearchEvent['data']): ResearchEvent {
  return { event: 'progress', data }
}

function status(data: ResearchEvent['data']): ResearchEvent {
  return { event: 'status', data }
}

describe('useResearchRun', () => {
  it('enters running research from a job with no plan turn as planning', () => {
    const { run } = makeRun()
    run.enterRunningResearch('job-1', 3)
    expect(run.researchState.value).toBe('planning')
    expect(run.researchJobId.value).toBe('job-1')
    expect(run.researchTotal.value).toBe(3)
    expect(run.researchFinished.value).toBe(0)
  })

  it('enters running research from a known planning job or one with a plan as harvesting', () => {
    const { run, messages } = makeRun()
    messages.value = [
      {
        id: 'm1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_plan',
        payload: { job_id: 'job-2' },
      },
    ]
    run.enterRunningResearch('job-2', 2)
    expect(run.researchState.value).toBe('harvesting')
  })

  it('collects sub-question done keys once and counts finished subs', () => {
    const { run } = makeRun()
    run.enterRunningResearch('job-1', 3)
    run.applyProgressEvent(progress({ text: 'reading', sub_question: 'sq1' }))
    expect(run.researchFinished.value).toBe(1)
    run.applyProgressEvent(progress({ text: 'reading again', sub_question: 'sq1' }))
    expect(run.researchFinished.value).toBe(1)
    run.applyProgressEvent(progress({ text: 'done', sub_question_index: 2 }))
    expect(run.researchFinished.value).toBe(2)
    expect([...run.researchDoneSubs.value]).toEqual(['sq1', 'index-2'])
  })

  it('sets harvesting when a progress event has no state', () => {
    const { run } = makeRun()
    run.applyProgressEvent(progress({ phase: 'reading', text: 'Reading.' }))
    expect(run.researchState.value).toBe('harvesting')
  })

  it('records review rounds from the revision on progress and status events', () => {
    const { run } = makeRun()
    run.applyProgressEvent(progress({ revision: 3, phase: 'writing' }))
    expect(run.researchReviewRounds.value).toBe(2)
    run.applyStatusEvent(status({ state: 'reviewing', revision: 4 }))
    expect(run.researchReviewRounds.value).toBe(3)
  })

  it('reloads the thread when a status event changes the state', async () => {
    const { run, calls } = makeRun()
    run.applyStatusEvent(status({ state: 'writing' }))
    await flushPromises()
    expect(run.researchState.value).toBe('writing')
    expect(calls.reload).toHaveBeenCalledTimes(1)
    run.applyStatusEvent(status({ state: 'writing' }))
    await flushPromises()
    expect(calls.reload).toHaveBeenCalledTimes(1)
  })

  it('records the reader-facing error sentence on failure status', () => {
    const { run } = makeRun()
    run.applyStatusEvent(status({ state: 'failed', error_message: 'The model refused.' }))
    expect(run.researchStatusError.value).toBe('The model refused.')
  })

  it('queues passages only during harvest and writing, deduplicating by chunk id', () => {
    const { run } = makeRun()
    run.enterRunningResearch('job-1')
    run.researchState.value = 'harvesting'
    run.researchFacts.value = {
      passages: [
        { title: 'A', text: 'first', chunk_id: 7 },
        { title: 'B', text: 'second' },
      ],
    }
    return nextTick().then(() => {
      expect(run.flowPassages.value).toHaveLength(2)
      run.researchFacts.value = {
        passages: [
          { title: 'A', text: 'rewritten', chunk_id: 7 },
          { title: 'B', text: 'second' },
          { title: 'C', text: 'third', chunk_id: 9 },
        ],
      }
      return nextTick()
    }).then(() => {
      expect(run.flowPassages.value.map((p) => p.chunk_id ?? p.title)).toEqual([7, 'B', 9])
      run.researchState.value = 'planning'
      run.researchFacts.value = { passages: [{ title: 'D', text: 'fourth' }] }
      return nextTick()
    }).then(() => {
      expect(run.flowPassages.value).toHaveLength(3)
    })
  })

  it('clears the passage queue when the job changes', async () => {
    const { run } = makeRun()
    run.enterRunningResearch('job-1')
    run.researchState.value = 'harvesting'
    run.researchFacts.value = { passages: [{ title: 'A', text: 'first', chunk_id: 1 }] }
    await nextTick()
    expect(run.flowPassages.value).toHaveLength(1)
    run.researchJobId.value = 'job-2'
    await nextTick()
    expect(run.flowPassages.value).toEqual([])
  })

  it('starts plan finishing only when a live planning job lands on awaiting review', async () => {
    const { run, liveJobId, calls } = makeRun()
    liveJobId.value = 'job-1'
    run.enterRunningResearch('job-1')
    await nextTick()
    run.researchState.value = 'awaiting_review'
    await nextTick()
    expect(calls.planStart).toHaveBeenCalledTimes(1)
    expect(calls.reportStart).not.toHaveBeenCalled()
    run.researchState.value = 'harvesting'
    await nextTick()
    expect(calls.planClear).toHaveBeenCalled()
  })

  it('starts report finishing when a live job reaches done', async () => {
    const { run, liveJobId, calls } = makeRun()
    liveJobId.value = 'job-1'
    run.enterRunningResearch('job-1')
    run.researchState.value = 'done'
    await nextTick()
    expect(calls.reportStart).toHaveBeenCalledTimes(1)
    run.researchState.value = 'harvesting'
    await nextTick()
    expect(calls.reportClear).toHaveBeenCalled()
  })

  it('computes report revisions from stored reports and review rounds', async () => {
    const { run, messages } = makeRun()
    run.researchJobId.value = 'job-1'
    messages.value = [
      {
        id: 'm1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_report',
        payload: { job_id: 'job-1', revision: 2 },
      },
    ]
    run.researchState.value = 'reviewing'
    run.researchReviewRounds.value = 1
    expect(run.runningRevision.value).toBe(2)
    run.researchState.value = 'writing'
    expect(run.runningRevision.value).toBe(3)
  })

  it('exposes running questions and the plan from the matching plan turn', () => {
    const { run, messages } = makeRun()
    messages.value = [
      {
        id: 'm1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_plan',
        payload: {
          job_id: 'job-1',
          sub_questions: [{ id: 'sq1', text: 'Which chapters?' }],
          concepts: [{ id: 'c1', term: 'Narrowing', kind: 'concept' }],
        },
      },
    ]
    run.researchJobId.value = 'job-1'
    expect(run.runningQuestions.value).toEqual(['Which chapters?'])
    expect(run.runningPlan.value?.concepts).toEqual([{ id: 'c1', term: 'Narrowing', kind: 'concept' }])
  })

  it('falls back to started questions when no plan turn has landed', () => {
    const { run } = makeRun()
    run.resetOnJobStart('job-1', 'planning', 0, 2, ['One?', 'Two?'])
    expect(run.runningQuestions.value).toEqual(['One?', 'Two?'])
  })

  it('openJobState prefers the live state and otherwise reads the newest plan turn', () => {
    const { run, messages } = makeRun()
    messages.value = [
      {
        id: 'm1',
        role: 'assistant',
        content: '',
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: 'research_plan',
        payload: { job_id: 'job-9' },
      },
    ]
    run.recordJobFact('job-9', 'failed', 'bad')
    expect(run.openJobState.value).toBe('failed')
    run.researchState.value = 'harvesting'
    expect(run.openJobState.value).toBe('harvesting')
  })

  it('resets all run state cleanly', () => {
    const { run } = makeRun()
    run.enterRunningResearch('job-1', 3)
    run.researchReviewRounds.value = 2
    run.recordJobScope('job-1', { kinds: ['book'] })
    expect(run.jobScopes.value['job-1']).toEqual({ kinds: ['book'] })
    run.resetRunState()
    expect(run.researchJobId.value).toBe('')
    expect(run.researchState.value).toBe('')
    expect(run.researchFacts.value).toBeNull()
    expect(run.researchTotal.value).toBe(0)
    expect(run.researchFinished.value).toBe(0)
    expect(run.researchReviewRounds.value).toBe(0)
  })
})
