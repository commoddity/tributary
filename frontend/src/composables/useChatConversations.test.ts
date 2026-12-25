import { describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'

import { useChatConversations } from '@/composables/useChatConversations'

function makeConversations(overrides: Record<string, unknown> = {}) {
  const deps = {
    conversationId: ref('conv-1'),
    streaming: ref(false),
    routeConversationId: ref<string | undefined>(undefined),
    router: { replace: vi.fn(), push: vi.fn() },
    newConversation: vi.fn(),
    archiveConversation: vi.fn(async () => {}),
    removeConversation: vi.fn(async () => {}),
    refreshConversations: vi.fn(async () => {}),
    loadSuggestions: vi.fn(async () => {}),
    raise: vi.fn(),
    ...overrides,
  }
  const actions = useChatConversations(deps as never)
  return { actions, deps }
}

describe('useChatConversations', () => {
  it('maps phases to words', () => {
    const { actions } = makeConversations()
    expect(actions.phaseWord('searching')).toBe('Searching')
    expect(actions.phaseWord('reading')).toBe('Reading')
    expect(actions.phaseWord('writing')).toBe('Writing')
    expect(actions.phaseWord('other')).toBe('Waiting')
  })

  it('push-routes to a chosen conversation and refuses while streaming', () => {
    const { actions, deps } = makeConversations()
    actions.chooseConversation('conv-2')
    expect(deps.router.push).toHaveBeenCalledWith({ path: '/', query: { conversation_id: 'conv-2' } })
    deps.streaming.value = true
    actions.chooseConversation('conv-3')
    expect(deps.router.push).toHaveBeenCalledTimes(1)
  })

  it('starts a new conversation and refreshes suggestions', () => {
    const { actions, deps } = makeConversations()
    actions.startNew()
    expect(deps.newConversation).toHaveBeenCalled()
    expect(deps.router.replace).toHaveBeenCalledWith({ path: '/', query: {} })
    expect(deps.loadSuggestions).toHaveBeenCalled()
  })

  it('archives a conversation and clears the route when it is open', async () => {
    const { actions, deps } = makeConversations()
    await actions.toggleArchive('conv-1', true)
    expect(deps.archiveConversation).toHaveBeenCalledWith('conv-1', true)
    expect(deps.router.replace).toHaveBeenCalledWith({ path: '/', query: {} })
    expect(deps.refreshConversations).toHaveBeenCalled()
  })

  it('raises when archiving fails', async () => {
    const archiveConversation = vi.fn(async () => {
      throw new Error('boom')
    })
    const { actions, deps } = makeConversations({ archiveConversation })
    await actions.toggleArchive('conv-1', false)
    expect(deps.raise).toHaveBeenCalled()
  })

  it('deletes the open conversation and clears the route', async () => {
    const { actions, deps } = makeConversations()
    await actions.removeChat('conv-1')
    expect(deps.removeConversation).toHaveBeenCalledWith('conv-1')
    expect(deps.router.replace).toHaveBeenCalledWith({ path: '/', query: {} })
    expect(deps.refreshConversations).toHaveBeenCalled()
  })

  it('replaces the route when the conversation id changes', async () => {
    const { deps } = makeConversations()
    deps.conversationId.value = 'conv-9'
    await nextTick()
    expect(deps.router.replace).toHaveBeenCalledWith({ path: '/', query: { conversation_id: 'conv-9' } })
  })

  it('does not replace when the id already matches the route', async () => {
    const { deps } = makeConversations({ routeConversationId: ref('conv-9') })
    deps.conversationId.value = 'conv-9'
    await nextTick()
    expect(deps.router.replace).not.toHaveBeenCalled()
  })
})
