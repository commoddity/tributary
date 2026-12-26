import type { ChatMessage } from '@/composables/useConversation'
import type { NavigatorTurn } from '@/components/TurnsNavigator.vue'

/** One entry per research job that has rendered a plan or a report section. */
export function navigatorTurns(messages: ChatMessage[]): NavigatorTurn[] {
  const order: string[] = []
  const seen = new Set<string>()
  const questionOf = new Map<string, string>()
  const summaryOf = new Map<string, string>()
  for (const message of messages) {
    if (message.kind !== 'research_plan' && message.kind !== 'research_report') continue
    const jobId = message.payload?.job_id
    if (typeof jobId !== 'string' || jobId === '') continue
    const question = (message.payload?.question ?? '').trim()
    if (question !== '') questionOf.set(jobId, question)
    const summary = (message.payload?.summary ?? '').trim()
    if (summary !== '') summaryOf.set(jobId, summary)
    if (seen.has(jobId)) continue
    seen.add(jobId)
    order.push(jobId)
  }
  return order.map((jobId) => ({
    jobId,
    question: questionOf.get(jobId),
    summary: summaryOf.get(jobId),
  }))
}
