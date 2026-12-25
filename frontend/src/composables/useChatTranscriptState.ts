import { computed, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'
import { planEditable, planSpent, type PlanLifecycleContext } from '@/lib/plan-lifecycle'

export type ChatTranscriptStateDeps = {
  messages: Ref<ChatMessage[]>
  researchState: Ref<string>
  researchStatus: Ref<string>
  researchJobId: Ref<string>
  openJobState: Ref<string>
  streaming: Ref<boolean>
  planKnown: (jobId: string) => string
  submittedMethod: Ref<string>
  scopeMethod: () => string
  threadMethod: () => string
}

export function useChatTranscriptState(deps: ChatTranscriptStateDeps) {
  const {
    messages,
    researchState,
    researchStatus,
    researchJobId,
    openJobState,
    streaming,
    planKnown,
    submittedMethod,
    scopeMethod,
    threadMethod,
  } = deps

  function lifecycleContext(): PlanLifecycleContext {
    return {
      messages: messages.value,
      researchState: researchState.value,
      researchStatus: researchStatus.value,
      researchJobId: researchJobId.value,
      openJobState: openJobState.value,
      streaming: streaming.value,
      planKnown,
    }
  }

  const activePlan = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind !== 'research_plan' || !message.payload) continue
      if (planSpent(messages.value, message.payload)) continue
      if (planEditable(messages.value, planKnown, researchState.value, message.payload)) return message
    }
    return null
  })

  const visibleMessages = computed(() =>
    messages.value.filter(
      (message) =>
        message.kind !== 'research_progress' ||
        message.payload?.failed === true ||
        message.payload?.stopped === true,
    ),
  )

  const pinnedQuestionIndex = computed(() => {
    for (let i = 0; i < messages.value.length; i++) {
      if (messages.value[i]?.role === 'user') return i
    }
    return -1
  })

  const pinnedQuestionMessage = computed(() => {
    const index = pinnedQuestionIndex.value
    if (index < 0) return null
    return messages.value[index] ?? null
  })

  const pinnedQuestion = computed(() => pinnedQuestionMessage.value?.content.trim() ?? '')

  const pinnedQuestionMethod = computed(() => {
    for (let i = 0; i < messages.value.length; i++) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.method) {
        return message.payload.method
      }
    }
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_plan' && message.payload?.method) {
        return message.payload.method
      }
    }
    if (researchState.value !== '' && threadMethod() !== '') {
      return threadMethod()
    }
    if (submittedMethod.value !== '') {
      return submittedMethod.value
    }
    if (messages.value.length === 0 && scopeMethod() !== '') {
      return scopeMethod()
    }
    return ''
  })

  const newestTurnHead = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.role !== 'user') continue
      return i === pinnedQuestionIndex.value ? i + 1 : i
    }
    return -1
  })

  const turnSignature = computed(() => {
    const head = newestTurnHead.value
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind === 'research_progress') continue
      return `${head}:${message.id ?? ''}:${message.kind ?? ''}`
    }
    return `${head}:`
  })

  function isActivePlan(payload: ResearchTurnPayload): boolean {
    return activePlan.value?.payload?.job_id === payload.job_id
  }

  return {
    activePlan,
    visibleMessages,
    pinnedQuestionIndex,
    pinnedQuestionMessage,
    pinnedQuestion,
    pinnedQuestionMethod,
    newestTurnHead,
    turnSignature,
    isActivePlan,
    lifecycleContext,
  }
}
