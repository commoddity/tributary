import { nanoid } from 'nanoid'
import { ref } from 'vue'

import {
  APIError,
  deleteConversation,
  getConversation,
  listConversations,
  postChat,
  setConversationArchived,
  type CitationPayload,
  type ConversationSummary,
  type ResearchTurnPayload,
} from '@/lib/api'
import { noticeFor } from '@/lib/errors'
import type { SSEMessage } from '@/lib/sse'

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
   * plain prose: a plan, or a report. Chat leaves it undefined.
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

function isAbort(err: unknown): boolean {
  return err instanceof Error && err.name === 'AbortError'
}

function record(data: unknown): Record<string, unknown> | null {
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    return null
  }
  return data as Record<string, unknown>
}

export function useChat() {
  const messages = ref<ChatMessage[]>([])
  const conversationId = ref('')
  const streaming = ref(false)
  const conversations = ref<ConversationSummary[]>([])
  const listLoading = ref(false)
  const listError = ref('')
  const loadError = ref('')
  let generation = 0
  let controller: AbortController | undefined

  function applyEvent(assistant: ChatMessage, ev: SSEMessage) {
    const data = record(ev.data)
    switch (ev.event) {
      case 'meta': {
        if (!data) {
          return
        }
        if (typeof data.conversation_id === 'string') {
          conversationId.value = data.conversation_id
        }
        if (typeof data.message_id === 'string') {
          assistant.id = data.message_id
        }
        return
      }
      case 'status': {
        const phase = data?.phase
        if (phase === 'searching' || phase === 'reading' || phase === 'writing') {
          assistant.phase = phase
        }
        return
      }
      case 'token': {
        if (typeof data?.text === 'string') {
          assistant.content += data.text
        }
        return
      }
      case 'citation': {
        if (data) {
          const citation = data as CitationPayload
          if (!assistant.citations.some((item) => item.n === citation.n)) {
            assistant.citations.push(citation)
          }
        }
        return
      }
      case 'warning': {
        if (typeof data?.message === 'string') {
          assistant.warning = data.message
        }
        return
      }
      case 'error': {
        const message = typeof data?.message === 'string' ? data.message : ''
        const code = typeof data?.code === 'string' ? data.code : ''
        assistant.error = message || code
        return
      }
      default:
        return
    }
  }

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
   * A streaming chat answer owns the transcript: reloading mid-stream would
   * drop the tokens already on screen. A research run is the opposite — nothing
   * streams, the server writes turns, and the thread must be reloaded to see
   * them. `force` is that distinction, and it is set only by the research
   * follower.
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
    controller?.abort()
  }

  function newConversation() {
    stop()
    generation += 1
    conversationId.value = ''
    messages.value = []
    loadError.value = ''
  }

  async function send(text: string, filters?: { kinds?: string[]; sources?: string[] }) {
    const message = text.trim()
    if (!message || streaming.value) {
      return
    }
    generation += 1
    streaming.value = true
    const assistant: ChatMessage = {
      id: '',
      role: 'assistant',
      content: '',
      citations: [],
      warning: '',
      error: '',
      phase: '',
      streaming: true,
    }
    messages.value.push(
      {
        id: nanoid(),
        role: 'user',
        content: message,
        citations: [],
        warning: '',
        error: '',
        phase: '',
        streaming: false,
      },
      assistant,
    )
    const live = messages.value[messages.value.length - 1] ?? assistant
    controller = new AbortController()
    try {
      await postChat({
        message,
        conversationId: conversationId.value || undefined,
        kinds: filters?.kinds,
        sources: filters?.sources,
        signal: controller.signal,
        onEvent: (ev) => {
          applyEvent(live, ev)
        },
      })
    } catch (err) {
      if (isAbort(err)) {
        if (live.content.trim() === '') {
          messages.value = messages.value.filter((item) => item !== live)
        }
      } else if (err instanceof APIError) {
        live.error = err.message
      } else if (live.error === '') {
        live.error = 'The answer failed.'
      }
    } finally {
      live.streaming = false
      streaming.value = false
      await refreshConversations()
    }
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
    send,
    stop,
    newConversation,
    archiveConversation,
    removeConversation,
  }
}
