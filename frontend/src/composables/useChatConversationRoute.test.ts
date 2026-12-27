import { afterAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'

import { useChatConversationRoute } from './useChatConversationRoute'

describe('useChatConversationRoute', () => {
  const originalRaf = globalThis.requestAnimationFrame
  const raf = vi.fn((cb: FrameRequestCallback) => {
    cb(0)
    return 1
  })

  beforeEach(() => {
    raf.mockClear()
    globalThis.requestAnimationFrame = raf as never
  })

  afterAll(() => {
    globalThis.requestAnimationFrame = originalRaf
  })

  function makeDeps(overrides: Record<string, unknown> = {}) {
    const loadConversation = vi.fn(async () => {})
    const deps = {
      conversationId: ref(''),
      routeConversationId: ref<string | undefined>(undefined),
      streaming: ref(false),
      messages: ref([]),
      liveJobId: ref('live'),
      researchJobId: ref('job'),
      researchState: ref('writing'),
      submittedMethod: ref('method'),
      researchReviewRounds: ref(2),
      researchStartedAt: ref(1_700_000_000_000),
      clearReportFinishing: vi.fn(),
      suppressExistingTurnReveals: vi.fn(),
      setLoadingThread: vi.fn(),
      markScrollPending: vi.fn(),
      markScrollRestoring: vi.fn(),
      restoreScrollFor: vi.fn(),
      markLoadScrollPendingCleared: vi.fn(() => true),
      loadConversation,
      ...overrides,
    }
    return { deps, loadConversation }
  }

  it('loads a conversation when the route names a different thread', async () => {
    const { deps, loadConversation } = makeDeps({ routeConversationId: ref<string | undefined>('conv-2') })
    useChatConversationRoute(deps as never)
    expect(loadConversation).toHaveBeenCalledWith('conv-2')
    expect(deps.liveJobId.value).toBe('')
    expect(deps.researchJobId.value).toBe('')
    expect(deps.researchState.value).toBe('')
    expect(deps.submittedMethod.value).toBe('')
    expect(deps.researchReviewRounds.value).toBe(0)
    expect(deps.researchStartedAt.value).toBe(0)
    expect(deps.clearReportFinishing).toHaveBeenCalled()
    expect(deps.setLoadingThread).toHaveBeenCalledWith(true)
    await Promise.resolve()
    await nextTick()
    expect(deps.setLoadingThread).toHaveBeenLastCalledWith(false)
    expect(deps.restoreScrollFor).toHaveBeenCalledWith('conv-2')
  })

  it('ignores a route id that matches the active conversation', () => {
    const { deps, loadConversation } = makeDeps({
      conversationId: ref('conv-1'),
      routeConversationId: ref<string | undefined>('conv-1'),
    })
    useChatConversationRoute(deps as never)
    expect(loadConversation).not.toHaveBeenCalled()
  })

  it('does not load while a stream is active', () => {
    const { deps, loadConversation } = makeDeps({
      streaming: ref(true),
      routeConversationId: ref<string | undefined>('conv-3'),
    })
    useChatConversationRoute(deps as never)
    expect(loadConversation).not.toHaveBeenCalled()
  })

  it('skips scroll restoration when the pending flag was already cleared', async () => {
    const { deps } = makeDeps({
      routeConversationId: ref<string | undefined>('conv-4'),
      markLoadScrollPendingCleared: vi.fn(() => false),
    })
    useChatConversationRoute(deps as never)
    await Promise.resolve()
    await nextTick()
    expect(deps.restoreScrollFor).not.toHaveBeenCalled()
  })
})
