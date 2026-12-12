import { ref } from 'vue'

import {
  deleteConversation,
  getConversation,
  listConversations,
  setConversationArchived,
  type CitationPayload,
  type ConversationSummary,
  type ResearchTurnPayload,
} from '@/lib/api'
import { noticeFor } from '@/lib/errors'

export type ChatMessage = {
  id: string
  role: 'user' | 'assistant'
  content: string
  citations: CitationPayload[]
  warning: string
  error: string
  phase: string
  streaming: boolean
  /**
   * A research turn carries a structured payload the view renders instead of
   * plain prose: a plan, or a report. A clarification is plain prose.
   */
  kind?: string
  payload?: ResearchTurnPayload
  /**
   * pending marks a local message the server has not confirmed yet. A research
   * request drafts its plan synchronously and can take half a minute, so the
   * question is shown immediately; the first thread reload replaces the whole
   * array, which is what removes it.
   */
  pending?: boolean
}

/**
 * useConversation owns the conversation list and the transcript.
 *
 * It no longer sends anything. Every answer on this page is either a research job
 * the server narrates into the thread, or a clarification the server writes into
 * it, so the view sends and this composable reads.
 */
export function useConversation() {
  const messages = ref<ChatMessage[]>([])
  const conversationId = ref('')
  const streaming = ref(false)
  const conversations = ref<ConversationSummary[]>([])
  const listLoading = ref(false)
  const listError = ref('')
  const loadError = ref('')
  let generation = 0

  async function refreshConversations() {
    listLoading.value = true
    try {
      conversations.value = await listConversations()
      listError.value = ''
    } catch (err) {
      // A sentence, not the engine's text. The view raises this as a toast; keeping
      // the raw message here is what made a listing failure read like log output.
      listError.value = noticeFor(err, 'The conversation list could not be loaded.').message
    } finally {
      listLoading.value = false
    }
  }

  async function archiveConversation(id: string, archived: boolean) {
    await setConversationArchived(id, archived)
    const item = conversations.value.find((c) => c.id === id)
    if (item) {
      item.archived = archived
    }
    if (archived && conversationId.value === id) {
      newConversation()
    }
  }

  async function removeConversation(id: string) {
    await deleteConversation(id)
    conversations.value = conversations.value.filter((c) => c.id !== id)
    if (conversationId.value === id) {
      newConversation()
    }
  }

  /**
   * loadConversation replaces the thread from the server.
   *
   * A running clarification streams tokens into the transcript, so a reload while
   * it streams would drop what is on screen. A research run is the opposite —
   * nothing streams, the server writes turns, and the thread must be reloaded to
   * see them. `force` is that distinction, and it is set by the research follower
   * and by the clarification's reload after the stream ends.
   */
  async function loadConversation(id: string, options: { force?: boolean } = {}) {
    const gen = generation
    try {
      const detail = await getConversation(id)
      if (gen !== generation) {
        return
      }
      if (streaming.value && !options.force) {
        return
      }
      conversationId.value = detail.id
      loadError.value = ''
      messages.value = detail.messages.map((m) => ({
        id: m.id,
        role: m.role === 'assistant' ? 'assistant' : 'user',
        content: m.content,
        citations: m.citations ?? [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
        kind: m.kind,
        payload: m.payload,
      }))
    } catch (err) {
      if (gen !== generation || streaming.value) {
        return
      }
      loadError.value = noticeFor(err, 'That conversation could not be loaded.').message
    }
  }

  function stop() {
    streaming.value = false
  }

  function newConversation() {
    generation += 1
    conversationId.value = ''
    messages.value = []
    loadError.value = ''
  }

  return {
    messages,
    conversationId,
    streaming,
    conversations,
    listLoading,
    listError,
    loadError,
    refreshConversations,
    loadConversation,
    stop,
    newConversation,
    archiveConversation,
    removeConversation,
  }
}
