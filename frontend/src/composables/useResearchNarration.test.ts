// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref, nextTick } from 'vue'

import {
  READ_HOLD_FLOOR_MS,
  READ_HOLD_MAX_MS,
  REVEAL_MS,
  TYPE_CHAR_MS,
  readHoldFor,
  useResearchNarration,
} from './useResearchNarration'

describe('readHoldFor', () => {
  it('keeps a typed line readable for at least 4s and at most 10s', () => {
    expect(readHoldFor(0, 0)).toBe(READ_HOLD_FLOOR_MS)
    expect(readHoldFor(10, 100)).toBe(READ_HOLD_FLOOR_MS)
    expect(readHoldFor(500, 0)).toBe(READ_HOLD_MAX_MS)
    expect(readHoldFor(10, 5000)).toBe(5000)
  })
})

describe('useResearchNarration', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('reveals the subtask first, then types the flavour after it settles', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'abc', flavour: 'de', stage: 'searching' })
    expect(narration.revealing.value).toBe(true)
    expect(narration.detail.value).toBe('abc')
    expect(narration.typing.value).toBe(false)
    expect(narration.flavour.value).toBe('')
    vi.advanceTimersByTime(REVEAL_MS)
    expect(narration.revealing.value).toBe(false)
    expect(narration.typing.value).toBe(true)
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.flavour.value).toBe('d')
    vi.advanceTimersByTime(TYPE_CHAR_MS)
    expect(narration.flavour.value).toBe('de')
    expect(narration.typing.value).toBe(false)
  })

  it('holds the typed line for its read time before swapping to a queued change', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'one', flavour: 'short', stage: 'searching' })
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 5)
    expect(narration.flavour.value).toBe('short')
    narration.feed({ detail: 'two', flavour: '', stage: 'searching' })
    expect(narration.detail.value).toBe('one')
    vi.advanceTimersByTime(READ_HOLD_FLOOR_MS - 1)
    expect(narration.detail.value).toBe('one')
    vi.advanceTimersByTime(2)
    expect(narration.detail.value).toBe('two')
  })

  it('does not cut off a line mid-type when a new stage arrives', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'first long detail', flavour: 'longflavour', stage: 'searching' })
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 2)
    expect(narration.flavour.value.length).toBe(2)
    narration.feed({ detail: 'second', flavour: '', stage: 'writing' })
    expect(narration.detail.value).toBe('first long detail')
    vi.advanceTimersByTime(100_000)
    expect(narration.detail.value).toBe('second')
  })

  it('cycles through flavour lines while the subtask stays stable', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'stable', flavour: 'alpha\nbeta', flavours: ['alpha', 'beta'], stage: 'reading' })
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 5)
    const first = narration.flavour.value
    expect(['alpha', 'beta']).toContain(first)
    vi.advanceTimersByTime(READ_HOLD_FLOOR_MS + TYPE_CHAR_MS * 6)
    expect(['alpha', 'beta']).toContain(narration.flavour.value)
    expect(narration.flavour.value).not.toBe(first)
  })

  it('resets all lines when the job stops', async () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    narration.feed({ detail: 'abc', flavour: 'f', stage: 'searching' })
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 5)
    expect(narration.detail.value).toBe('abc')
    running.value = false
    narration.reset()
    expect(narration.detail.value).toBe('')
    expect(narration.flavour.value).toBe('')
    expect(narration.typing.value).toBe(false)
    expect(narration.revealing.value).toBe(false)
  })

  it('stops accepting feeds once the job is no longer running', async () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    running.value = false
    await nextTick()
    narration.feed({ detail: 'ignored', flavour: '', stage: 'writing' })
    expect(narration.detail.value).toBe('')
  })

  it('never repeats a flavour line while unseen lines remain', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    const flavours = ['first line', 'second line', 'third line']
    narration.feed({ detail: 'stable', flavour: flavours.join('\n'), flavours, stage: 'planning' })
    const shown: string[] = []
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 12)
    shown.push(narration.flavour.value)
    for (let step = 0; step < 2; step++) {
      vi.advanceTimersByTime(READ_HOLD_FLOOR_MS + TYPE_CHAR_MS * 12)
      shown.push(narration.flavour.value)
    }
    expect(shown).toEqual(flavours)
  })

  it('keeps the current line when the same lines are fed again', () => {
    const running = ref(true)
    const narration = useResearchNarration(running)
    const flavours = ['day one', 'day two']
    narration.feed({ detail: 'stable', flavour: flavours.join('\n'), flavours, stage: 'planning' })
    vi.advanceTimersByTime(REVEAL_MS + TYPE_CHAR_MS * 5)
    const first = narration.flavour.value
    narration.feed({ detail: 'stable two', flavour: flavours.join('\n'), flavours, stage: 'planning' })
    vi.advanceTimersByTime(READ_HOLD_FLOOR_MS + TYPE_CHAR_MS * 10)
    expect(narration.flavour.value).not.toBe(first)
  })
})
