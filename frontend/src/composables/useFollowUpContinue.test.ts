import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'
import { useFollowUpContinue } from '@/composables/useFollowUpContinue'

function reportMessage(id: string, jobId: string, method = 'literature-review'): ChatMessage {
  return {
    id,
    role: 'assistant',
    content: 'It narrowed.',
    citations: [{ n: 1, quote: 'It narrowed.', title: 'River Notes' }],
    warning: '',
    error: '',
    phase: '',
    streaming: false,
    kind: 'research_report',
    payload: {
      job_id: jobId,
      method,
      open_questions: ['What remains?'],
      contradictions: [{ claim_a: 'A', evidence_a: 1, claim_b: 'B', evidence_b: 2, note: 'Disagree' }],
    },
  }
}

function makeFollowUp(options: { context?: 'none' | 'setup' | 'plan' | 'continue' } = {}) {
  const messages = ref<ChatMessage[]>([])
  const hidden = ref(options.context === 'none')
  const activePlan = ref<{ payload?: ResearchTurnPayload } | null>(
    options.context === 'plan' ? { payload: {} } : null,
  )
  const dockOpen = ref(false)
  const followUp = useFollowUpContinue({ messages, hidden: () => hidden.value, activePlan, dockOpen })
  return { followUp, messages, hidden, activePlan, dockOpen }
}

describe('useFollowUpContinue', () => {
  it('reads the newest report and its method, gaps, citations', () => {
    const { followUp, messages } = makeFollowUp()
    messages.value = [reportMessage('m1', 'job-1'), reportMessage('m2', 'job-2', 'simple-retrieval')]
    expect(followUp.latestReportJobId.value).toBe('job-2')
    expect(followUp.latestReportMethod.value).toBe('simple-retrieval')
    expect(followUp.isSimpleRetrievalReport.value).toBe(true)
    expect(followUp.stillOpen.value).toEqual(['What remains?'])
    expect(followUp.reportGaps.value).toHaveLength(1)
    expect(followUp.reportCitations.value).toHaveLength(1)
  })

  it('frames chosen aims into the outgoing question text', () => {
    const { followUp } = makeFollowUp()
    followUp.aims.value = [
      'Resolve the disagreement over X: A (against B)',
      'What remains?',
    ]
    const framed = followUp.questionText('  Next question  ')
    expect(framed).toContain('Next question')
    expect(framed).toContain('Resolve these disagreements from the earlier report:')
    expect(framed).toContain('Please address these open questions:')
    expect(followUp.questionText('')).toBe(followUp.aimsBlock())
  })

  it('returns the typed question untouched with no aims', () => {
    const { followUp } = makeFollowUp()
    expect(followUp.questionText('  Hello  ')).toBe('Hello')
  })

  it('resets aims, focus works, focus-only and action when a new report lands', async () => {
    const { followUp, messages } = makeFollowUp()
    messages.value = [reportMessage('m1', 'job-1')]
    await nextTick()
    followUp.aims.value = ['Aim']
    followUp.focusWorks.value = ['Book']
    followUp.focusOnly.value = true
    followUp.followUpAction.value = 'clarify'
    messages.value = [...messages.value, reportMessage('m2', 'job-2')]
    await nextTick()
    expect(followUp.aims.value).toEqual([])
    expect(followUp.focusWorks.value).toEqual([])
    expect(followUp.focusOnly.value).toBe(false)
    expect(followUp.followUpAction.value).toBe('further')
  })

  it('adds and removes focus works, deduplicating and switching to further research', () => {
    const { followUp } = makeFollowUp()
    followUp.followUpAction.value = 'clarify'
    followUp.addFocusWork('  Book A ')
    followUp.addFocusWork('Book A')
    expect(followUp.focusWorks.value).toEqual(['Book A'])
    expect(followUp.followUpAction.value).toBe('further')
    followUp.removeFocusWork('Book A')
    expect(followUp.focusWorks.value).toEqual([])
  })

  it('disables the continue dock in clarify mode and restores the open state after', async () => {
    const { followUp, messages, dockOpen } = makeFollowUp()
    messages.value = [reportMessage('m1', 'job-1')]
    await nextTick()
    dockOpen.value = true
    followUp.followUpAction.value = 'clarify'
    await nextTick()
    expect(followUp.continueDockDisabled.value).toBe(true)
    expect(dockOpen.value).toBe(false)
    followUp.followUpAction.value = 'further'
    await nextTick()
    expect(followUp.continueDockDisabled.value).toBe(false)
    expect(dockOpen.value).toBe(true)
  })

  it('closes the continue sidebar when the dock closes', async () => {
    const { followUp, dockOpen } = makeFollowUp()
    dockOpen.value = true
    followUp.continueSidebarOpen.value = true
    await nextTick()
    dockOpen.value = false
    await nextTick()
    expect(followUp.continueSidebarOpen.value).toBe(false)
  })

  it('resolves the add target from the dock context and method', async () => {
    const { followUp, messages, hidden, activePlan } = makeFollowUp()
    expect(followUp.addTarget.value).toBe('setup')
    activePlan.value = { payload: {} }
    await nextTick()
    expect(followUp.addTarget.value).toBe('plan')
    activePlan.value = null
    messages.value = [reportMessage('m1', 'job-1')]
    await nextTick()
    expect(followUp.addTarget.value).toBe('continue')
    messages.value = [reportMessage('m2', 'job-2', 'simple-retrieval')]
    await nextTick()
    expect(followUp.addTarget.value).toBe('')
    hidden.value = true
    await nextTick()
    expect(followUp.addTarget.value).toBe('')
  })

  it('opens the continue dock on a fresh follow-up action and closes via save', () => {
    const { followUp, dockOpen } = makeFollowUp()
    followUp.followUpAction.value = 'clarify'
    followUp.continueSidebarOpen.value = true
    followUp.openContinueFromReport()
    expect(followUp.followUpAction.value).toBe('further')
    expect(dockOpen.value).toBe(true)
    expect(followUp.continueSidebarOpen.value).toBe(false)
    followUp.continueSidebarOpen.value = true
    followUp.saveAndCloseContinue()
    expect(dockOpen.value).toBe(false)
    expect(followUp.continueSidebarOpen.value).toBe(false)
  })
})
