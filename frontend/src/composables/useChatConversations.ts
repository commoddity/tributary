import { watch, type Ref } from 'vue'

type RouterLike = {
  replace: (to: { path: string; query: Record<string, string> }) => unknown | Promise<unknown>
  push: (to: { path: string; query: Record<string, string> }) => unknown | Promise<unknown>
}

export type ChatConversationsDeps = {
  conversationId: Ref<string>
  streaming: Ref<boolean>
  routeConversationId: Ref<string | undefined>
  router: RouterLike
  newConversation: () => void
  archiveConversation: (id: string, archived: boolean) => Promise<unknown>
  removeConversation: (id: string) => Promise<unknown>
  refreshConversations: () => Promise<void>
  loadSuggestions: () => Promise<void>
  raise: (err: unknown, fallback: string) => void
}

export function useChatConversations(deps: ChatConversationsDeps) {
  const {
    conversationId,
    streaming,
    routeConversationId,
    router,
    newConversation,
    archiveConversation,
    removeConversation,
    refreshConversations,
    loadSuggestions,
    raise,
  } = deps

  function phaseWord(phase: string): string {
    if (phase === 'searching') return 'Searching'
    if (phase === 'reading') return 'Reading'
    if (phase === 'writing') return 'Writing'
    return 'Waiting'
  }

  function chooseConversation(id: string) {
    if (streaming.value) {
      return
    }
    void router.push({ path: '/', query: { conversation_id: id } })
  }

  function startNew() {
    newConversation()
    void router.replace({ path: '/', query: {} })
    void loadSuggestions()
  }

  async function toggleArchive(id: string, archived: boolean) {
    try {
      await archiveConversation(id, archived)
      if (archived && conversationId.value === id) {
        void router.replace({ path: '/', query: {} })
      }
      await refreshConversations()
    } catch (err) {
      raise(err, 'The conversation could not be updated.')
    }
  }

  async function removeChat(id: string) {
    try {
      await removeConversation(id)
      if (conversationId.value === id) {
        void router.replace({ path: '/', query: {} })
      }
      await refreshConversations()
    } catch (err) {
      raise(err, 'The conversation could not be deleted.')
    }
  }

  watch(conversationId, (id) => {
    if (id === '' || id === routeConversationId.value) {
      return
    }
    void router.replace({ path: '/', query: { conversation_id: id } })
  })

  return {
    phaseWord,
    chooseConversation,
    startNew,
    toggleArchive,
    removeChat,
  }
}
