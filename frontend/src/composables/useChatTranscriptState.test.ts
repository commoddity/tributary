import { describe, expect, it } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useChatTranscriptState } from '@/composables/useChatTranscriptState'

function msg(overrides: Partial<ChatMessage>): ChatMessage {
  return {
    id: 'm1',
    role: 'assistant',
    content: '',
    citations: [],
    warning: '',
    error: '',
    phase: '',
    streaming: false,
    ...overrides,
  }
}

function makeState(overrides: Record<string, unknown> = {}) {
  const deps = {
    messages: ref<ChatMessage[]>([]),
    researchState: ref(''),
    researchStatus: ref(''),
    researchJobId: ref(''),
    openJobState: ref(''),
    streaming: ref(false),
    planKnown: () => '',
    submittedMethod: ref(''),
    scopeMethod: () => '',
    threadMethod: () => '',
    ...overrides,
  }
  const state = useChatTranscriptState(deps as never)
  return { state, deps }
}

describe('useChatTranscriptState', () => {
  it('finds the latest editable research plan', () => {
    const { state, deps } = makeState()
    deps.messages.value = [
      msg({ id: 'p1', kind: 'research_plan', payload: { job_id: 'job-1' } }),
      msg({ id: 'p2', kind: 'research_plan', payload: { job_id: 'job-2' } }),
    ]
    expect(state.activePlan.value?.id).toBe('p2')
  })

  it('skips spent plans and reports', () => {
    const { state, deps } = makeState()
    deps.messages.value = [
      msg({ id: 'p1', kind: 'research_plan', payload: { job_id: 'job-1' } }),
      msg({ id: 'r1', kind: 'research_report', payload: { job_id: 'job-1' } }),
    ]
    expect(state.activePlan.value).toBeNull()
  })

  it('hides progress messages unless failed or stopped', () => {
    const { state, deps } = makeState()
    deps.messages.value = [
      msg({ id: 'a', kind: 'research_progress', payload: {} }),
      msg({ id: 'b', kind: 'research_progress', payload: { failed: true } }),
      msg({ id: 'c', kind: 'research_progress', payload: { stopped: true } }),
      msg({ id: 'd', role: 'user', content: 'Q' }),
    ]
    expect(state.visibleMessages.value.map((m) => m.id)).toEqual(['b', 'c', 'd'])
  })

  it('pins the first user question and its message', () => {
    const { state, deps } = makeState()
    deps.messages.value = [
      msg({ id: 'a', role: 'assistant', content: 'intro' }),
      msg({ id: 'b', role: 'user', content: '  first?  ' }),
    ]
    expect(state.pinnedQuestionIndex.value).toBe(1)
    expect(state.pinnedQuestionMessage.value?.id).toBe('b')
    expect(state.pinnedQuestion.value).toBe('first?')
  })

  it('derives the pinned question method from report, plan, thread, submitted, or setup', () => {
    const thread = ref('thread-method')
    const { state, deps } = makeState({ threadMethod: () => thread.value })
    deps.messages.value = [msg({ id: 'r', kind: 'research_report', payload: { method: 'report-method' } })]
    expect(state.pinnedQuestionMethod.value).toBe('report-method')

    deps.messages.value = [msg({ id: 'p', kind: 'research_plan', payload: { method: 'plan-method' } })]
    expect(state.pinnedQuestionMethod.value).toBe('plan-method')

    deps.messages.value = []
    deps.researchState.value = 'planning'
    expect(state.pinnedQuestionMethod.value).toBe('thread-method')

    thread.value = ''
    deps.submittedMethod.value = 'submitted-method'
    expect(state.pinnedQuestionMethod.value).toBe('submitted-method')
  })

  it('falls back to the setup method on an empty thread', () => {
    const setup = ref('setup-method')
    const { state } = makeState({ scopeMethod: () => setup.value })
    expect(state.pinnedQuestionMethod.value).toBe('setup-method')
    setup.value = ''
    expect(state.pinnedQuestionMethod.value).toBe('')
  })

  it('reports the newest turn head and a signature that ignores progress', () => {
    const { state, deps } = makeState()
    deps.messages.value = [
      msg({ id: 'u', role: 'user', content: 'Q' }),
      msg({ id: 'p', kind: 'research_progress', payload: {} }),
      msg({ id: 'r', kind: 'research_report', payload: {} }),
    ]
    expect(state.newestTurnHead.value).toBe(1)
    expect(state.turnSignature.value).toBe('1:r:research_report')
  })

  it('matches the active plan job id', () => {
    const { state, deps } = makeState()
    deps.messages.value = [msg({ id: 'p', kind: 'research_plan', payload: { job_id: 'job-1' } })]
    expect(state.isActivePlan({ job_id: 'job-1' } as never)).toBe(true)
    expect(state.isActivePlan({ job_id: 'job-2' } as never)).toBe(false)
  })
})
