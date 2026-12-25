import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'
import { runningResearchState } from '@/lib/plan-diff'

export type PlanLifecycleContext = {
  messages: readonly ChatMessage[]
  researchState: string
  researchStatus: string
  researchJobId: string
  openJobState: string
  streaming: boolean
  planKnown: (jobId: string) => string
}

export function planSpent(messages: readonly ChatMessage[], payload: ResearchTurnPayload): boolean {
  const jobId = payload.job_id
  if (!jobId) return false
  return messages.some(
    (message) => message.kind === 'research_report' && message.payload?.job_id === jobId,
  )
}

export function planStopped(
  messages: readonly ChatMessage[],
  planKnown: (jobId: string) => string,
  payload: ResearchTurnPayload,
): boolean {
  const jobId = payload.job_id
  if (!jobId) return false
  const known = planKnown(jobId)
  if (known === 'failed' || known === 'cancelled') return true
  return messages.some(
    (message) =>
      message.kind === 'research_progress' &&
      message.payload?.job_id === jobId &&
      message.payload?.failed === true,
  )
}

export function planEditable(
  messages: readonly ChatMessage[],
  planKnown: (jobId: string) => string,
  researchState: string,
  payload: ResearchTurnPayload,
): boolean {
  if (planSpent(messages, payload) || planStopped(messages, planKnown, payload)) return false
  const known = planKnown(payload.job_id ?? '')
  if (known !== '') return known === 'awaiting_review' || known === 'planning'
  if (researchState === '') return true
  return researchState === 'awaiting_review' || researchState === 'planning'
}

export function planLocked(ctx: PlanLifecycleContext, payload: ResearchTurnPayload): boolean {
  const jobId = payload.job_id
  if (!jobId) return false
  if (ctx.researchStatus !== '') return true
  if (ctx.researchJobId === jobId && runningResearchState(ctx.openJobState)) return true
  const state = ctx.planKnown(jobId)
  if (state !== '' && runningResearchState(state)) return true
  return ctx.streaming && runningResearchState(ctx.researchState) && ctx.researchJobId === jobId
}
