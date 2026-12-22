// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref, nextTick } from 'vue'

import {
  DWELL_FLOOR_MS,
  DWELL_MAX_MS,
  TYPE_CHAR_MS,
  dwellFor,
  useResearchNarration,
} from './useResearchNarration'

describe('dwellFor', () => {
  it('scales with length between 2s and 4s and floors the post-typing hold at 600ms', () => {
    expect(dwellFor(0, 0)).toBe(2000)
    expect(dwellFor(10, 0)).toBe(2180)
    expect(dwellFor(500, 0)).toBe(DWELL_MAX_MS)
    expect(dwellFor(10, 2500)).toBe(DWELL_FLOOR_MS)
  })
})

describe('useResearchNarration', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('types both lines in parallel at the configured speed', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'abc', flavour: 'de', stage: 'searching' })
    expect(narration.typing.value).toBe(true)
    expect(narration.detail.value).toBe('')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('a')
    expect(narration.flavour.value).toBe('d')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('ab')
    expect(narration.flavour.value).toBe('de')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('abc')
    expect(narration.typing.value).toBe(false)
  })

  it('dedupes identical messages and swaps a queued same-stage update once typing ends', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'short', flavour: 'f', stage: 'searching' })
    narration.feed({ detail: 'short', flavour: 'f', stage: 'searching' })
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('s')
    narration.feed({ detail: 'short', flavour: 'f', stage: 'searching' })
    expect(narration.detail.value).toBe('s')
    narration.feed({ detail: 'other', flavour: '', stage: 'searching' })
    expect(narration.detail.value).toBe('s')
    vi.advanceTimersByTime(TYPE_CHAR_MS * 4)
    expect(narration.detail.value).toBe('')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('o')
  })

  it('interrupts typing immediately when the stage changes', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'first long detail', flavour: 'flavour', stage: 'searching' })
    vi.advanceTimersByTime(TYPE_CHAR_MS * 2)
    expect(narration.detail.value).toBe('fi')
    narration.feed({ detail: 'second', flavour: '', stage: 'writing' })
    expect(narration.detail.value).toBe('')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('s')
  })

  it('waits until typing finishes to swap a same-stage update, without an extra dwell', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'abc', flavour: '', stage: 'searching' })
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    narration.feed({ detail: 'next', flavour: '', stage: 'searching' })
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('ab')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.detail.value).toBe('n')
  })

  it('resets all lines after typing completes', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'abc', flavour: 'f', stage: 'searching' })
    vi.advanceTimersByTime(TYPE_CHAR_MS * 5)
    expect(narration.detail.value).toBe('abc')
    running.value = false
    narration.reset()
    expect(narration.detail.value).toBe('')
    expect(narration.flavour.value).toBe('')
    expect(narration.typing.value).toBe(false)
  })

  it('stops accepting feeds once the job is no longer running', async () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    running.value = false
    await nextTick()
    narration.feed({ detail: 'ignored', flavour: '', stage: 'writing' })
    expect(narration.detail.value).toBe('')
  })
})
