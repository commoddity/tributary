import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'

import { useTypewriterText } from './useTypewriterText'

describe('useTypewriterText', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('types the text when active', () => {
    const active = ref(true)
    const text = ref('abc')
    const { shown } = useTypewriterText(active, text, 10)
    expect(shown.value).toBe('a')
    vi.advanceTimersByTime(20)
    expect(shown.value).toBe('abc')
  })

  it('shows the full text when inactive', () => {
    const active = ref(false)
    const text = ref('whole')
    const { shown } = useTypewriterText(active, text, 10)
    expect(shown.value).toBe('whole')
  })
})