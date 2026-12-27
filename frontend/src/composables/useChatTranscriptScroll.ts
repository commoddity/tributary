import { nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'

import { readChatScroll, saveChatScroll } from '@/lib/chat-scroll'
import type { ChatMessage } from '@/composables/useConversation'

export type TranscriptControl = {
  holdAutoScroll: (ms?: number) => void
  releaseAutoScroll: () => void
  ensureFlowPanelInView: () => void
  pinFlowTop: () => void
  scrollToTop: () => void
  scrollToFlowTop: () => boolean
  pauseAutoScroll: () => void
  restorePosition: (position: { atBottom: boolean; scrollTop: number }) => void
  scrollToBottom: (behavior?: ScrollBehavior) => void
  pinRevealHead: () => void
  scrollToAnchor: (id: string) => boolean
}

export function useChatTranscriptScroll(deps: {
  conversationId: Ref<string>
  messages: Ref<ChatMessage[]>
  researchState: Ref<string>
  routeConversationId: Ref<string>
  turnSignature: Ref<string>
  transcriptRef: Ref<TranscriptControl | null>
}) {
  const { conversationId, messages, researchState, routeConversationId, turnSignature, transcriptRef } = deps

  const loadScrollPending = ref(false)
  const loadingThread = ref(false)
  let chatScrollTimer: ReturnType<typeof setTimeout> | undefined
  let scrollRestoring = false

  function onTranscriptPosition(position: { atBottom: boolean; scrollTop: number }) {
    if (conversationId.value === '' || loadingThread.value || scrollRestoring) return
    if (chatScrollTimer !== undefined) clearTimeout(chatScrollTimer)
    chatScrollTimer = setTimeout(() => {
      chatScrollTimer = undefined
      saveChatScroll(conversationId.value, position)
    }, 120)
  }

  function onFlowCollapseStart(): void {
    transcriptRef.value?.holdAutoScroll()
  }

  function onFlowPhaseSettled(): void {
    transcriptRef.value?.releaseAutoScroll()
    transcriptRef.value?.ensureFlowPanelInView()
  }

  function onFlowPlanToggle(expanded: boolean): void {
    transcriptRef.value?.holdAutoScroll(360)
    if (expanded) transcriptRef.value?.pinFlowTop()
  }

  function followUpTurn(): boolean {
    return messages.value.some((message) => message.kind === 'research_report')
  }

  function alignWorkingFlow(followUp: boolean, attempt = 0): void {
    if (followUp) {
      const found = transcriptRef.value?.scrollToFlowTop() === true
      if (!found && attempt < 8) {
        requestAnimationFrame(() => alignWorkingFlow(true, attempt + 1))
        return
      }
    } else {
      transcriptRef.value?.scrollToTop()
    }
    transcriptRef.value?.pauseAutoScroll()
  }

  function scheduleWorkingFlowAlign(followUp: boolean): void {
    void nextTick(() => {
      alignWorkingFlow(followUp)
      requestAnimationFrame(() => alignWorkingFlow(followUp))
    })
  }

  watch(
    () => researchState.value,
    (state, previous) => {
      const followUp = followUpTurn()
      const running =
        state === 'planning' ||
        state === 'harvesting' ||
        state === 'writing' ||
        state === 'reviewing'
      if (followUp && previous !== '' && previous !== undefined && state !== previous) {
        if (running || state === 'done') {
          scheduleWorkingFlowAlign(true)
          return
        }
      }
      const begun =
        state === 'planning' ||
        ((state === 'harvesting' || state === 'writing' || state === 'reviewing') &&
          (previous === 'planning' || previous === 'awaiting_review'))
      if (!begun) return
      scheduleWorkingFlowAlign(followUp)
    },
  )

  function restoreScroll(id: string) {
    const saved = readChatScroll(id)
    scrollRestoring = true
    void nextTick(() => {
      if (saved !== null) {
        transcriptRef.value?.restorePosition(saved)
      } else {
        transcriptRef.value?.scrollToBottom('auto')
      }
      requestAnimationFrame(() => {
        scrollRestoring = false
      })
    })
  }

  watch(turnSignature, () => {
    if (messages.value.length === 0) return
    if (loadScrollPending.value) {
      loadScrollPending.value = false
      restoreScroll(routeConversationId.value)
      return
    }
    void nextTick(() => {
      transcriptRef.value?.pinRevealHead()
      requestAnimationFrame(() => transcriptRef.value?.pinRevealHead())
    })
  })

  function setLoadingThread(loading: boolean) {
    loadingThread.value = loading
  }

  function isLoadingThread() {
    return loadingThread.value
  }

  function markScrollPending(pending: boolean) {
    loadScrollPending.value = pending
  }

  function markScrollRestoring(restoring: boolean) {
    scrollRestoring = restoring
  }

  function markLoadScrollPendingCleared(): boolean {
    if (!loadScrollPending.value) return false
    loadScrollPending.value = false
    return true
  }

  function restoreScrollFor(id: string) {
    const saved = readChatScroll(id)
    if (saved !== null) {
      transcriptRef.value?.restorePosition(saved)
    } else {
      transcriptRef.value?.scrollToBottom('auto')
    }
  }

  function clearTimer() {
    if (chatScrollTimer !== undefined) clearTimeout(chatScrollTimer)
  }

  onBeforeUnmount(clearTimer)

  return {
    loadScrollPending,
    onTranscriptPosition,
    onFlowCollapseStart,
    onFlowPhaseSettled,
    onFlowPlanToggle,
    restoreScroll,
    restoreScrollFor,
    setLoadingThread,
    isLoadingThread,
    markScrollPending,
    markLoadScrollPendingCleared,
    markScrollRestoring,
    clearTimer,
  }
}
