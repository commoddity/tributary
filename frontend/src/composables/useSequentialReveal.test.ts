import { describe, expect, it } from 'vitest'
import { ref } from 'vue'

import { useSequentialReveal } from './useSequentialReveal'

describe('useSequentialReveal', () => {
  it('opens sections in order until done', () => {
    const enabled = ref(true)
    const count = ref(3)
    const reveal = useSequentialReveal(enabled, count)
    expect(reveal.visible(0)).toBe(true)
    expect(reveal.visible(1)).toBe(false)
    reveal.completeSection(0)
    expect(reveal.visible(1)).toBe(true)
    reveal.completeSection(1)
    reveal.completeSection(2)
    expect(reveal.done.value).toBe(true)
    expect(reveal.visible(2)).toBe(true)
  })

  it('shows every section when disabled', () => {
    const enabled = ref(false)
    const count = ref(2)
    const reveal = useSequentialReveal(enabled, count)
    expect(reveal.visible(0)).toBe(true)
    expect(reveal.visible(1)).toBe(true)
    expect(reveal.done.value).toBe(true)
  })
})