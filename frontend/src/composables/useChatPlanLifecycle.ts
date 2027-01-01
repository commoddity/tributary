import type { Ref } from 'vue'

import { getResearch } from '@/lib/research'
import type { ResearchTurnPayload } from '@/lib/api'
import type { ChatMessage } from '@/composables/useConversation'
import { runningResearchState } from '@/lib/plan-diff'
import { planLocked as planLockedPure, planSpent as planSpentPure, planStopped as planStoppedPure } from '@/lib/plan-lifecycle'


export function useChatPlanLifecycle(deps: {
  messages: Ref<ChatMessage[]>
  researchState: Ref<string>
  researchStatus: Ref<string>
  researchJobId: Ref<string>
  openJobState: Ref<string>
  streaming: Ref<boolean>
  planKnown: (jobId: string) => string
  jobFacts: Ref<Record<string, { state: string; error: string; reviewRounds?: number }>>
  jobScopes: Ref<Record<string, ResearchTurnPayload['scope']>>
  liveJobId: Ref<string>
  researchCheckpoint: Ref<string>
  researchCoverage: Ref<import('@/lib/research').ResearchCoverage | null>
  followResearch: () => (jobId: string) => Promise<void>
}) {
  const { messages, researchState, researchStatus, researchJobId, openJobState, streaming, planKnown, jobFacts, jobScopes, liveJobId, researchCheckpoint, researchCoverage } = deps

  function planLocked(payload: ResearchTurnPayload): boolean {
    return planLockedPure(
      {
        messages: messages.value,
        researchState: researchState.value,
        researchStatus: researchStatus.value,
        researchJobId: researchJobId.value,
        openJobState: openJobState.value,
        streaming: streaming.value,
        planKnown,
      },
      payload,
    )
  }

  async function settlePlans() {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind !== 'research_plan' || !message.payload) continue
      const jobId = message.payload.job_id
      if (!jobId) continue
      if (planSpentPure(messages.value, message.payload) || planStoppedPure(messages.value, planKnown, message.payload)) {
        return
      }
      const known = planKnown(jobId) !== ''
      if (known && researchCheckpoint.value !== '') {
        return
      }
      try {
        const job = await getResearch(jobId)
        researchCheckpoint.value = job.checkpoint ?? ''
        researchCoverage.value = job.coverage ?? null
        jobFacts.value = {
          ...jobFacts.value,
          [jobId]: { state: job.state, error: job.error_message ?? '', reviewRounds: job.review_rounds ?? 0 },
        }
        if (job.scope) {
          jobScopes.value = { ...jobScopes.value, [jobId]: job.scope }
        }
        if (runningResearchState(job.state) && !streaming.value) {
          researchJobId.value = jobId
          liveJobId.value = jobId
          streaming.value = true
          void deps.followResearch()(jobId).finally(() => {
            streaming.value = false
          })
        }
      } catch {
        return
      }
      return
    }
  }

  return { planLocked, settlePlans }
}
