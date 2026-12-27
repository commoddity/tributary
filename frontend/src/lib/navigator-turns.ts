import type { ChatMessage } from '@/composables/useConversation'
import type { NavigatorTurn } from '@/components/TurnsNavigator.vue'

/** One entry per research job that has rendered a plan or a report section. */
export function navigatorTurns(
  messages: ChatMessage[],
  live?: { jobId: string; question?: string; method?: string },
): NavigatorTurn[] {
  const order: string[] = []
  const seen = new Set<string>()
  const questionOf = new Map<string, string>()
  const summaryOf = new Map<string, string>()
  const methodOf = new Map<string, string>()
  for (const message of messages) {
    if (message.kind !== 'research_plan' && message.kind !== 'research_report') continue
    const jobId = message.payload?.job_id
    if (typeof jobId !== 'string' || jobId === '') continue
    const question = (message.payload?.question ?? '').trim()
    if (question !== '') questionOf.set(jobId, question)
    const summary = (message.payload?.summary ?? '').trim()
    if (summary !== '') summaryOf.set(jobId, summary)
    const method = (message.payload?.method ?? '').trim()
    if (method !== '') methodOf.set(jobId, method)
    if (seen.has(jobId)) continue
    seen.add(jobId)
    order.push(jobId)
  }
  const liveId = (live?.jobId ?? '').trim()
  if (liveId !== '' && !seen.has(liveId)) {
    const question = (live?.question ?? '').trim()
    if (question !== '') questionOf.set(liveId, question)
    const method = (live?.method ?? '').trim()
    if (method !== '') methodOf.set(liveId, method)
    order.push(liveId)
  }
  return order.map((jobId) => ({
    jobId,
    question: questionOf.get(jobId),
    summary: summaryOf.get(jobId),
    method: methodOf.get(jobId),
  }))
}

/** turnStartJobByMessageId maps the user message that opened each research
 * job, so a follow-up with no plan card still has a place the rail can jump to. */
export function turnStartJobByMessageId(messages: ChatMessage[]): Map<string, string> {
  const starts = new Map<string, string>()
  const assigned = new Set<string>()
  let pendingUserId = ''
  for (const message of messages) {
    if (message.role === 'user' && message.id) pendingUserId = message.id
    if (message.kind !== 'research_plan' && message.kind !== 'research_report') continue
    const jobId = message.payload?.job_id
    if (typeof jobId !== 'string' || jobId === '' || assigned.has(jobId)) continue
    assigned.add(jobId)
    if (pendingUserId !== '') starts.set(pendingUserId, jobId)
  }
  return starts
}
