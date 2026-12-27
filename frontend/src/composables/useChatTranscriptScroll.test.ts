import { afterAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'

const saveChatScroll = vi.fn()
const readChatScroll = vi.fn()

vi.mock('@/lib/chat-scroll', () => ({
  saveChatScroll: (...args: unknown[]) => saveChatScroll(...args),
  readChatScroll: (...args: unknown[]) => readChatScroll(...args),
}))

import { useChatTranscriptScroll, type TranscriptControl } from './useChatTranscriptScroll'

function control() {
  return {
    holdAutoScroll: vi.fn(),
    releaseAutoScroll: vi.fn(),
    ensureFlowPanelInView: vi.fn(),
    pinFlowTop: vi.fn(),
    scrollToTop: vi.fn(),
    scrollToFlowTop: vi.fn(() => true),
    pauseAutoScroll: vi.fn(),
    restorePosition: vi.fn(),
    scrollToBottom: vi.fn(),
    pinRevealHead: vi.fn(),
  } satisfies TranscriptControl
}

function makeDeps(overrides: Record<string, unknown> = {}) {
  const transcript = control()
  return {
    transcript,
    deps: {
      conversationId: ref('conv-1'),
      messages: ref([{ id: 'm1', role: 'assistant', content: 'hi' }]),
      researchState: ref(''),
      routeConversationId: ref('conv-1'),
      turnSignature: ref('sig-1'),
      transcriptRef: ref<TranscriptControl | null>(transcript),
      ...overrides,
    },
  }
}

describe('useChatTranscriptScroll', () => {
  const originalRaf = globalThis.requestAnimationFrame
  const raf = vi.fn((cb: FrameRequestCallback) => {
    cb(0)
    return 1
  })

  beforeEach(() => {
    saveChatScroll.mockReset()
    readChatScroll.mockReset()
    raf.mockClear()
    globalThis.requestAnimationFrame = raf as never
  })

  afterAll(() => {
    globalThis.requestAnimationFrame = originalRaf
  })

  it('debounces scroll position persistence by conversation', () => {
    vi.useFakeTimers()
    try {
      const { deps } = makeDeps()
      const scroll = useChatTranscriptScroll(deps as never)
      scroll.onTranscriptPosition({ atBottom: true, scrollTop: 100 })
      scroll.onTranscriptPosition({ atBottom: false, scrollTop: 40 })
      expect(saveChatScroll).not.toHaveBeenCalled()
      vi.advanceTimersByTime(120)
      expect(saveChatScroll).toHaveBeenCalledTimes(1)
      expect(saveChatScroll).toHaveBeenCalledWith('conv-1', { atBottom: false, scrollTop: 40 })
    } finally {
      vi.useRealTimers()
    }
  })

  it('skips saving while a thread is loading or restoring', () => {
    vi.useFakeTimers()
    try {
      const { deps } = makeDeps()
      const scroll = useChatTranscriptScroll(deps as never)
      scroll.setLoadingThread(true)
      scroll.onTranscriptPosition({ atBottom: true, scrollTop: 10 })
      vi.advanceTimersByTime(200)
      expect(saveChatScroll).not.toHaveBeenCalled()
      scroll.setLoadingThread(false)
      scroll.onTranscriptPosition({ atBottom: true, scrollTop: 20 })
      vi.advanceTimersByTime(120)
      expect(saveChatScroll).toHaveBeenCalledTimes(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('forwards flow collapse and phase-settled hooks to the transcript control', () => {
    const { deps, transcript } = makeDeps()
    const scroll = useChatTranscriptScroll(deps as never)
    scroll.onFlowCollapseStart()
    expect(transcript.holdAutoScroll).toHaveBeenCalled()
    scroll.onFlowPhaseSettled()
    expect(transcript.releaseAutoScroll).toHaveBeenCalled()
    expect(transcript.ensureFlowPanelInView).toHaveBeenCalled()
  })

  it('holds auto scroll and pins flow top when the plan expands', () => {
    const { deps, transcript } = makeDeps()
    const scroll = useChatTranscriptScroll(deps as never)
    scroll.onFlowPlanToggle(true)
    expect(transcript.holdAutoScroll).toHaveBeenCalledWith(360)
    expect(transcript.pinFlowTop).toHaveBeenCalled()
    transcript.holdAutoScroll.mockReset()
    transcript.pinFlowTop.mockReset()
    scroll.onFlowPlanToggle(false)
    expect(transcript.holdAutoScroll).toHaveBeenCalledWith(360)
    expect(transcript.pinFlowTop).not.toHaveBeenCalled()
  })

  it('scrolls to top and pauses auto scroll when a new research turn begins', async () => {
    const { deps, transcript } = makeDeps()
    useChatTranscriptScroll(deps as never)
    deps.researchState.value = 'planning'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.scrollToTop).toHaveBeenCalled()
    expect(transcript.pauseAutoScroll).toHaveBeenCalled()
  })

  it('scrolls to the follow-up working panels when a later turn begins', async () => {
    const { deps, transcript } = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', content: 'It narrowed.', kind: 'research_report' },
        { id: 'm2', role: 'user', content: 'What remains?' },
      ]),
    })
    useChatTranscriptScroll(deps as never)
    deps.researchState.value = 'planning'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.scrollToFlowTop).toHaveBeenCalled()
    expect(transcript.scrollToTop).not.toHaveBeenCalled()
    expect(transcript.pauseAutoScroll).toHaveBeenCalled()
  })

  it('keeps following the follow-up working panels when a simple-retrieval turn finishes', async () => {
    const { deps, transcript } = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', content: 'It narrowed.', kind: 'research_report' },
        { id: 'm2', role: 'user', content: 'What remains?' },
      ]),
    })
    useChatTranscriptScroll(deps as never)
    deps.researchState.value = 'planning'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    transcript.scrollToFlowTop.mockClear()
    deps.researchState.value = 'done'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.scrollToFlowTop).toHaveBeenCalled()
    expect(transcript.scrollToTop).not.toHaveBeenCalled()
  })

  it('follows the follow-up working panels as later phases appear', async () => {
    const { deps, transcript } = makeDeps({
      messages: ref([
        { id: 'm1', role: 'assistant', content: 'It narrowed.', kind: 'research_report' },
        { id: 'm2', role: 'user', content: 'What remains?' },
      ]),
    })
    useChatTranscriptScroll(deps as never)
    deps.researchState.value = 'planning'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    transcript.scrollToFlowTop.mockClear()
    deps.researchState.value = 'harvesting'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.scrollToFlowTop).toHaveBeenCalled()
    transcript.scrollToFlowTop.mockClear()
    deps.researchState.value = 'writing'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.scrollToFlowTop).toHaveBeenCalled()
  })

  it('restores a saved scroll position when a thread loads', async () => {
    readChatScroll.mockReturnValue({ atBottom: false, scrollTop: 55 })
    const { deps, transcript } = makeDeps()
    const scroll = useChatTranscriptScroll(deps as never)
    scroll.markScrollPending(true)
    deps.turnSignature.value = 'sig-2'
    await nextTick()
    await nextTick()
    expect(transcript.restorePosition).toHaveBeenCalledWith({ atBottom: false, scrollTop: 55 })
  })

  it('falls back to the bottom when no saved scroll exists', async () => {
    readChatScroll.mockReturnValue(null)
    const { deps, transcript } = makeDeps()
    const scroll = useChatTranscriptScroll(deps as never)
    scroll.markScrollPending(true)
    deps.turnSignature.value = 'sig-3'
    await nextTick()
    await nextTick()
    expect(transcript.scrollToBottom).toHaveBeenCalledWith('auto')
  })

  it('pins the reveal head when a turn is added without a pending load', async () => {
    const { deps, transcript } = makeDeps()
    useChatTranscriptScroll(deps as never)
    deps.turnSignature.value = 'sig-4'
    await nextTick()
    await nextTick()
    await Promise.resolve()
    expect(transcript.pinRevealHead).toHaveBeenCalled()
  })

  it('exposes loading thread state for reveal suppression', () => {
    const { deps } = makeDeps()
    const scroll = useChatTranscriptScroll(deps as never)
    expect(scroll.isLoadingThread()).toBe(false)
    scroll.setLoadingThread(true)
    expect(scroll.isLoadingThread()).toBe(true)
  })
})
