import { describe, expect, it } from 'vitest'

import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'
import {
  planEditable,
  planLocked,
  planSpent,
  planStopped,
  type PlanLifecycleContext,
} from '@/lib/plan-lifecycle'

function message(overrides: Partial<ChatMessage>): ChatMessage {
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

function payload(overrides: Partial<ResearchTurnPayload> = {}): ResearchTurnPayload {
  return { job_id: 'job-1', question: 'Q', ...overrides } as ResearchTurnPayload
}

function context(overrides: Partial<PlanLifecycleContext> = {}): PlanLifecycleContext {
  return {
    messages: [],
    researchState: '',
    researchStatus: '',
    researchJobId: '',
    openJobState: '',
    streaming: false,
    planKnown: () => '',
    ...overrides,
  }
}

describe('planSpent', () => {
  it('is spent when a report exists for the job', () => {
    const messages = [message({ kind: 'research_report', payload: { job_id: 'job-1' } })]
    expect(planSpent(messages, payload())).toBe(true)
  })

  it('is not spent without a job id or report', () => {
    expect(planSpent([], payload())).toBe(false)
    expect(planSpent([], payload({ job_id: '' }))).toBe(false)
  })
})

describe('planStopped', () => {
  it('is stopped when the known job state failed or cancelled', () => {
    expect(planStopped([], () => 'failed', payload())).toBe(true)
    expect(planStopped([], () => 'cancelled', payload())).toBe(true)
    expect(planStopped([], () => 'harvesting', payload())).toBe(false)
  })

  it('is stopped when a failed progress message exists for the job', () => {
    const messages = [
      message({ kind: 'research_progress', payload: { job_id: 'job-1', failed: true } }),
    ]
    expect(planStopped(messages, () => '', payload())).toBe(true)
  })
})

describe('planEditable', () => {
  it('is never editable when spent or stopped', () => {
    const spent = [message({ kind: 'research_report', payload: { job_id: 'job-1' } })]
    expect(planEditable(spent, () => '', '', payload())).toBe(false)
    expect(planEditable([], () => 'cancelled', '', payload())).toBe(false)
  })

  it('trusts a known state over the live research state', () => {
    expect(planEditable([], () => 'awaiting_review', 'done', payload())).toBe(true)
    expect(planEditable([], () => 'planning', 'done', payload())).toBe(true)
    expect(planEditable([], () => 'harvesting', 'awaiting_review', payload())).toBe(false)
  })

  it('falls back to the live state when the job is unknown', () => {
    expect(planEditable([], () => '', '', payload())).toBe(true)
    expect(planEditable([], () => '', 'awaiting_review', payload())).toBe(true)
    expect(planEditable([], () => '', 'planning', payload())).toBe(true)
    expect(planEditable([], () => '', 'harvesting', payload())).toBe(false)
  })
})

describe('planLocked', () => {
  it('is unlocked without a job id', () => {
    expect(planLocked(context({ researchStatus: 'planning' }), payload({ job_id: '' }))).toBe(false)
  })

  it('locks while any status override is active', () => {
    expect(planLocked(context({ researchStatus: 'switching' }), payload())).toBe(true)
  })

  it('locks while the same job is open and running', () => {
    expect(planLocked(context({ researchJobId: 'job-1', openJobState: 'writing' }), payload())).toBe(true)
    expect(planLocked(context({ researchJobId: 'job-2', openJobState: 'writing' }), payload())).toBe(false)
  })

  it('locks when the known job state is running', () => {
    expect(planLocked(context({ planKnown: () => 'harvesting' }), payload())).toBe(true)
    expect(planLocked(context({ planKnown: () => 'awaiting_review' }), payload())).toBe(false)
  })

  it('locks while streaming the same running job', () => {
    const ctx = context({ streaming: true, researchState: 'writing', researchJobId: 'job-1' })
    expect(planLocked(ctx, payload())).toBe(true)
    const other = context({ streaming: true, researchState: 'writing', researchJobId: 'job-2' })
    expect(planLocked(other, payload())).toBe(false)
  })
})
