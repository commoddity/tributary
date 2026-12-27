import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useChatSubmit } from '@/composables/useChatSubmit'

function makeSubmit(overrides: Record<string, unknown> = {}) {
  const deps = {
    messages: ref<ChatMessage[]>([]),
    streaming: ref(false),
    clarifying: ref(false),
    dockOpen: ref(false),
    composerText: ref(''),
    researchState: ref(''),
    openJobState: ref(''),
    researchMethods: ref<{ name: string; works_mode?: string; needs_range?: boolean; requirement?: string }[]>([
      { name: 'literature-review' },
    ]),
    scopeMethod: ref('literature-review'),
    scopeKinds: ref<{ kind: string }[]>([{ kind: 'book' }]),
    scopeKindsOn: ref<string[]>(['book']),
    scopeNewsMode: ref<'all' | 'only' | 'exclude'>('all'),
    scopeWorks: ref<string[]>([]),
    scopeFocusOnly: ref(false),
    scopeAllTime: ref(true),
    scopeFrom: ref(''),
    scopeTo: ref(''),
    journalismCount: ref(-1),
    activePlan: ref<ChatMessage | null>(null),
    followUpReport: ref(null),
    planStagedMethod: ref(''),
    latestReportJobId: ref(''),
    latestReportMethod: ref(''),
    focusWorks: ref<string[]>([]),
    focusOnly: ref(false),
    followUpAction: ref<'further' | 'clarify'>('further'),
    aims: ref<unknown[]>([]),
    isSimpleRetrievalReport: ref(false),
    clearStaged: vi.fn(),
    restoreComposer: vi.fn(),
    requestStop: vi.fn(),
    showToast: vi.fn(),
    questionText: (text: string) => text.trim(),
    askResearch: vi.fn(),
    askClarification: vi.fn(),
    planStopped: () => false,
    ...overrides,
  }
  const submit = useChatSubmit(deps as never)
  return { submit, deps }
}

describe('useChatSubmit', () => {
  it('locks the composer while a research job is active', () => {
    const { submit, deps } = makeSubmit()
    expect(submit.composerLocked.value).toBe(false)
    deps.openJobState.value = 'planning'
    expect(submit.composerLocked.value).toBe(true)
    deps.openJobState.value = 'awaiting_review'
    expect(submit.composerLocked.value).toBe(false)
  })

  it('locks the composer while an awaiting review plan is open', () => {
    const { submit, deps } = makeSubmit()
    deps.openJobState.value = 'awaiting_review'
    deps.activePlan.value = { id: 'p1', payload: { job_id: 'job-1' } } as ChatMessage
    expect(submit.composerLocked.value).toBe(true)
  })

  it('builds a start scope line and placeholder', () => {
    const { submit, deps } = makeSubmit()
    deps.scopeMethod.value = 'news-brief'
    expect(submit.startScopeLine.value).toBeTypeOf('string')
    expect(submit.startPlaceholder.value).toContain('')
  })

  it('requires a range for a timeline method on the first turn', () => {
    const { submit, deps } = makeSubmit()
    deps.researchMethods.value = [{ name: 'timeline', needs_range: true }]
    deps.scopeMethod.value = 'timeline'
    deps.scopeAllTime.value = false
    deps.scopeFrom.value = '2024-02-01'
    deps.scopeTo.value = '2024-01-01'
    expect(submit.firstTurnRequirement.value).not.toBe('')
  })

  it('requires two works for a filter-works method on the first turn', () => {
    const { submit, deps } = makeSubmit()
    deps.researchMethods.value = [{ name: 'compare', works_mode: 'filter', requirement: 'Pick two.' }]
    deps.scopeMethod.value = 'compare'
    expect(submit.firstTurnRequirement.value).toBe('Pick two.')
    deps.scopeWorks.value = ['A', 'B']
    expect(submit.firstTurnRequirement.value).toBe('')
  })

  it('labels the submit button by research state', () => {
    const { submit, deps } = makeSubmit()
    expect(submit.submitLabel.value).toBe('Ask')
    deps.streaming.value = true
    deps.researchState.value = 'harvesting'
    expect(submit.submitLabel.value).toBe('STOP')
    expect(submit.submitTone.value).toContain('bg-stop')
  })

  it('shows a clarify label for a simple retrieval report', () => {
    const { submit, deps } = makeSubmit()
    deps.latestReportJobId.value = 'job-1'
    deps.isSimpleRetrievalReport.value = true
    expect(submit.submitLabel.value).toBe('Retrieval')
  })

  it('stops streaming when submit fires while streaming', () => {
    const { submit, deps } = makeSubmit()
    deps.streaming.value = true
    submit.onSubmit({ text: 'question' })
    expect(deps.requestStop).toHaveBeenCalled()
    expect(deps.askResearch).not.toHaveBeenCalled()
  })

  it('opens the dock and toasts when a first-turn requirement blocks submit', () => {
    const { submit, deps } = makeSubmit()
    deps.researchMethods.value = [{ name: 'compare', works_mode: 'filter' }]
    deps.scopeMethod.value = 'compare'
    submit.onSubmit({ text: 'question' })
    expect(deps.dockOpen.value).toBe(true)
    expect(deps.showToast).toHaveBeenCalled()
    expect(deps.askResearch).not.toHaveBeenCalled()
  })

  it('asks a first question when there is no report yet', () => {
    const { submit, deps } = makeSubmit()
    submit.onSubmit({ text: 'first?' })
    expect(deps.askResearch).toHaveBeenCalledWith('first?')
    expect(deps.composerText.value).toBe('')
    expect(deps.clearStaged).toHaveBeenCalled()
  })

  it('asks clarification for a clarify follow-up', () => {
    const { submit, deps } = makeSubmit()
    deps.latestReportJobId.value = 'job-1'
    deps.followUpAction.value = 'clarify'
    submit.onSubmit({ text: 'why?' })
    expect(deps.askClarification).toHaveBeenCalledWith('job-1', 'why?')
  })

  it('asks a follow-up research question with the report method and focus works', () => {
    const { submit, deps } = makeSubmit()
    deps.latestReportJobId.value = 'job-1'
    deps.followUpReport.value = { method: 'literature-review' } as never
    deps.focusWorks.value = ['Book A']
    deps.focusOnly.value = true
    submit.onSubmit({ text: 'more?' })
    expect(deps.askResearch).toHaveBeenCalledWith('more?', 'job-1', 'literature-review', ['Book A'], true)
  })

  it('normalizes answer errors', () => {
    const { submit } = makeSubmit()
    expect(submit.answerError('answer failed')).toContain('first thing')
    expect(submit.answerError('')).toBe('')
    expect(submit.answerError('Plain sentence.')).toBe('Plain sentence.')
    expect(submit.answerError('no period')).toBe('no period.')
  })

  it('collects conversation citations from all messages', () => {
    const { submit, deps } = makeSubmit()
    deps.messages.value = [
      { citations: [{ n: 1 }] } as ChatMessage,
      { citations: [{ n: 2 }] } as ChatMessage,
    ]
    expect(submit.conversationSources.value).toHaveLength(2)
  })

  it('stamps follow-up report citations with the round that added them', () => {
    const { submit, deps } = makeSubmit()
    deps.messages.value = [
      {
        kind: 'research_report',
        payload: { job_id: 'job-1' },
        citations: [{ n: 1, quote: 'a' }],
      } as ChatMessage,
      {
        kind: 'research_report',
        payload: { job_id: 'job-2' },
        citations: [{ n: 2, quote: 'b' }],
      } as ChatMessage,
    ]
    expect(submit.conversationSources.value.map((source) => source.round)).toEqual([1, 2])
  })

  it('counts the thread reports the export rail stands on', () => {
    const { submit, deps } = makeSubmit()
    deps.messages.value = [
      { kind: 'research_report', payload: { compiled: false } } as ChatMessage,
      { kind: 'research_report', payload: { compiled: false } } as ChatMessage,
    ]
    expect(submit.reportCount.value).toBe(2)
  })

  it('hints that the corpus is being read during harvest', () => {
    const { submit, deps } = makeSubmit()
    deps.openJobState.value = 'harvesting'
    expect(submit.composerHint.value).toContain('Reading the corpus')
  })
})
