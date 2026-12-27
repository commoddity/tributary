import { nextTick, watch, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'

export type ConversationRouteDeps = {
  conversationId: Ref<string>
  routeConversationId: Ref<string | undefined>
  streaming: Ref<boolean>
  messages: Ref<ChatMessage[]>
  liveJobId: Ref<string>
  researchJobId: Ref<string>
  researchState: Ref<string>
  submittedMethod: Ref<string>
  researchReviewRounds: Ref<number>
  researchStartedAt: Ref<number>
  clearReportFinishing: () => void
  suppressExistingTurnReveals: () => void
  setLoadingThread: (loading: boolean) => void
  markScrollPending: (pending: boolean) => void
  markScrollRestoring: (restoring: boolean) => void
  restoreScrollFor: (id: string) => void
  markLoadScrollPendingCleared: () => boolean
  loadConversation: (id: string) => Promise<unknown>
}

export function useChatConversationRoute(deps: ConversationRouteDeps) {
  const {
    conversationId,
    routeConversationId,
    streaming,
    messages,
    liveJobId,
    researchJobId,
    researchState,
    submittedMethod,
    researchReviewRounds,
    researchStartedAt,
    clearReportFinishing,
    suppressExistingTurnReveals,
    setLoadingThread,
    markScrollPending,
    markScrollRestoring,
    restoreScrollFor,
    markLoadScrollPendingCleared,
    loadConversation,
  } = deps

  function resetThreadState(): void {
    liveJobId.value = ''
    researchJobId.value = ''
    researchState.value = ''
    submittedMethod.value = ''
    researchReviewRounds.value = 0
    researchStartedAt.value = 0
    clearReportFinishing()
  }

  watch(
    routeConversationId,
    (id) => {
      if (typeof id !== 'string' || id === '' || id === conversationId.value || streaming.value) return
      resetThreadState()
      markScrollPending(true)
      setLoadingThread(true)
      markScrollRestoring(true)
      void loadConversation(id).then(async () => {
        suppressExistingTurnReveals()
        await nextTick()
        suppressExistingTurnReveals()
        setLoadingThread(false)
        if (markLoadScrollPendingCleared()) {
          restoreScrollFor(id)
        }
        requestAnimationFrame(() => {
          markScrollRestoring(false)
        })
      })
    },
    { immediate: true },
  )

  return { resetThreadState, messages }
}
