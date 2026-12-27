import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

import { followUpPlaceholderFor, startPlaceholderFor, useChatComposer } from '@/composables/useChatComposer'
import { METHOD_ORDER } from '@/lib/method-label'
import { shippedMethod } from '@/lib/methods'

function makeComposer(options: {
  methods?: { name: string; works_mode?: '' | 'filter' | 'add'; needs_range?: boolean }[]
  hasMessages?: boolean
  initialMethod?: string
} = {}) {
  const researchMethods = ref(options.methods ?? [
    { name: 'literature-review', works_mode: 'add' as const, needs_range: false },
    { name: 'simple-retrieval', works_mode: '' as const, needs_range: false },
    { name: 'compare-sources', works_mode: 'filter' as const, needs_range: false },
    { name: 'build-a-timeline', works_mode: 'add' as const, needs_range: true },
  ])
  const scopeMethod = ref(options.initialMethod ?? 'literature-review')
  const scopeWorks = ref<string[]>([])
  const scopeFocusOnly = ref(false)
  const scopeAllTime = ref(true)
  const scopeFrom = ref('')
  const scopeTo = ref('')
  const hasMessages = vi.fn(() => options.hasMessages ?? false)
  const composer = useChatComposer({
    researchMethods,
    scopeMethod,
    scopeWorks,
    scopeFocusOnly,
    scopeAllTime,
    scopeFrom,
    scopeTo,
    hasMessages,
  })
  return {
    composer,
    scopeMethod,
    scopeWorks,
    scopeFocusOnly,
    scopeAllTime,
    scopeFrom,
    scopeTo,
  }
}

describe('method placeholders', () => {
  it('registers a start and follow-up placeholder for every shipped method', () => {
    for (const method of METHOD_ORDER) {
      const row = shippedMethod(method)
      expect(startPlaceholderFor(method)).toBe(row!.startPlaceholder)
      expect(followUpPlaceholderFor(method)).toBe(row!.followUpPlaceholder)
    }
  })
})

describe('useChatComposer', () => {
  it('stages an example and adopts its method, works and stated period', () => {
    const { composer, scopeMethod, scopeWorks, scopeAllTime, scopeFrom, scopeTo } = makeComposer()
    composer.stageExample('How did it change between 1990 and 2010?', 'build-a-timeline', ['Book A'])
    expect(composer.composerText.value).toBe('How did it change between 1990 and 2010?')
    expect(composer.composerDraft.value.text).toBe('How did it change between 1990 and 2010?')
    expect(scopeMethod.value).toBe('build-a-timeline')
    expect(scopeWorks.value).toEqual(['Book A'])
    expect(scopeAllTime.value).toBe(false)
    expect(scopeFrom.value).toContain('1990-01-01')
    expect(scopeTo.value).toContain('2010-12-31')
    expect(composer.stagedPulse.value).toBe(true)
  })

  it('ignores an empty example question', () => {
    const { composer, scopeMethod } = makeComposer()
    composer.stageExample('   ', 'compare-sources')
    expect(composer.composerText.value).toBe('')
    expect(scopeMethod.value).toBe('literature-review')
  })

  it('clears works and focus-only when a method offers no works control', () => {
    const { composer, scopeWorks, scopeFocusOnly } = makeComposer()
    scopeFocusOnly.value = true
    composer.stageExample('What is it?', 'simple-retrieval', ['Book A'])
    expect(scopeWorks.value).toEqual([])
    expect(scopeFocusOnly.value).toBe(false)
  })

  it('prompts before switching method when the work is a modified draft', async () => {
    const { composer, scopeMethod } = makeComposer()
    composer.onComposerInput({ target: { value: 'Typed draft' } } as unknown as Event)
    composer.chooseExampleMethod('compare-sources')
    expect(composer.confirmSwitchMethod.value).toBe(true)
    expect(composer.switchMethodPending.value).toBe('compare-sources')
    composer.resolveExampleMethod(true)
    expect(scopeMethod.value).toBe('compare-sources')
    expect(composer.composerText.value).toBe('')
  })

  it('does not prompt when switching away from an untouched staged example', () => {
    const { composer } = makeComposer()
    composer.stageExample('What changed?', 'literature-review')
    composer.chooseExampleMethod('compare-sources')
    expect(composer.confirmSwitchMethod.value).toBe(false)
    expect(composer.confirmSwitchMethod.value).toBe(false)
  })

  it('ignores example method selection once a thread has messages', () => {
    const { composer } = makeComposer({ hasMessages: true })
    composer.chooseExampleMethod('compare-sources')
    expect(composer.confirmSwitchMethod.value).toBe(false)
  })

  it('applies a scope method switch and resets period and composer', () => {
    const { composer, scopeMethod, scopeAllTime, scopeFrom, scopeTo } = makeComposer()
    scopeAllTime.value = false
    scopeFrom.value = '1990-01-01T00:00:00.000Z'
    scopeTo.value = '2010-12-31T23:59:59.999Z'
    composer.applyScopeMethod('literature-review')
    expect(scopeMethod.value).toBe('literature-review')
    expect(scopeAllTime.value).toBe(true)
    expect(scopeFrom.value).toBe('')
    expect(scopeTo.value).toBe('')
    expect(composer.composerText.value).toBe('')
    expect(composer.stagedText.value).toBeNull()
  })

  it('clears a comparison example\'s works when the method changes', () => {
    const { composer, scopeMethod, scopeWorks, scopeFocusOnly } = makeComposer({
      initialMethod: 'compare-sources',
    })
    scopeFocusOnly.value = true
    composer.stageExample(
      'Which account leaves out the years?',
      'compare-sources',
      ['A Work', 'B Work'],
    )
    expect(scopeWorks.value).toEqual(['A Work', 'B Work'])
    composer.chooseExampleMethod('literature-review')
    expect(scopeMethod.value).toBe('literature-review')
    expect(scopeWorks.value).toEqual([])
    expect(scopeFocusOnly.value).toBe(false)
  })

  it('restoreComposer bumps the draft sequence and reports method capabilities', () => {
    const { composer } = makeComposer()
    composer.restoreComposer('one')
    composer.restoreComposer('two')
    expect(composer.composerDraft.value).toEqual({ text: 'two', seq: 2 })
    expect(composer.methodOffersWorks('compare-sources')).toBe(true)
    expect(composer.methodOffersWorks('simple-retrieval')).toBe(false)
    expect(composer.methodNeedsRange('build-a-timeline')).toBe(true)
    expect(composer.methodNeedsRange('literature-review')).toBe(false)
  })

  it('clearStaged ends the pulse but keeps the staged text', () => {
    const { composer } = makeComposer()
    composer.stageExample('What changed?', 'literature-review')
    composer.clearStaged()
    expect(composer.stagedPulse.value).toBe(false)
    expect(composer.stagedText.value).toBe('What changed?')
  })
})
