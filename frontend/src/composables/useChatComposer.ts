import { computed, ref, type Ref } from 'vue'

import type { ResearchMethod } from '@/lib/research'
import { periodFor, spanOf } from '@/lib/period-years'

export function methodOffersWorks(methods: ResearchMethod[], name: string): boolean {
  return (methods.find((item) => item.name === name)?.works_mode ?? '') !== ''
}

export function methodNeedsRange(methods: ResearchMethod[], name: string): boolean {
  return methods.find((item) => item.name === name)?.needs_range === true
}

export function startPlaceholderFor(method: string): string {
  const placeholders: Record<string, string> = {
    'literature-review':
      'Describe the research plan you would like to begin: what do you want to learn, research, analyze, retrieve or deconstruct...',
    'simple-retrieval':
      'Describe the question you would like answered: what do you want to retrieve, look up or find in the corpus...',
    'compare-sources':
      'Describe the comparison you would like to begin: what do you want to compare, contrast or set beside other sources...',
    'build-a-timeline':
      'Describe the timeline you would like to begin: what do you want to trace, order or follow over time...',
  }
  return placeholders[method] ?? placeholders['literature-review']!
}

export function followUpPlaceholderFor(method: string): string {
  const placeholders: Record<string, string> = {
    'literature-review': 'Ask a follow-up in this thread — it will plan a new research turn.',
    'simple-retrieval':
      'Ask a follow-up — it answers directly from the corpus without a plan.',
    'compare-sources':
      'Ask a follow-up — it will plan a new research turn comparing the sources.',
    'build-a-timeline':
      'Ask a follow-up — it will plan a new research turn ordered by period.',
  }
  return placeholders[method] ?? placeholders['literature-review']!
}

export function useChatComposer(deps: {
  researchMethods: Ref<ResearchMethod[]>
  scopeMethod: Ref<string>
  scopeWorks: Ref<string[]>
  scopeFocusOnly: Ref<boolean>
  scopeAllTime: Ref<boolean>
  scopeFrom: Ref<string>
  scopeTo: Ref<string>
  hasMessages: () => boolean
}) {
  const {
    researchMethods,
    scopeMethod,
    scopeWorks,
    scopeFocusOnly,
    scopeAllTime,
    scopeFrom,
    scopeTo,
    hasMessages,
  } = deps

  const stagedPulse = ref(false)
  const stagedText = ref<string | null>(null)
  const composerText = ref('')
  const switchMethodPending = ref<string | null>(null)
  const confirmSwitchMethod = computed(() => switchMethodPending.value !== null)
  const composerDraft = ref<{ text: string; seq: number }>({ text: '', seq: 0 })
  const startPromptHeight = ref(131)
  const dockPromptHeight = ref(64)

  function restoreComposer(text: string) {
    composerText.value = text
    composerDraft.value = { text, seq: composerDraft.value.seq + 1 }
  }

  function methodOffersWorksFor(name: string): boolean {
    return methodOffersWorks(researchMethods.value, name)
  }

  function methodNeedsRangeFor(name: string): boolean {
    return methodNeedsRange(researchMethods.value, name)
  }

  function resetPeriod() {
    scopeAllTime.value = true
    scopeFrom.value = ''
    scopeTo.value = ''
  }

  function adoptStatedPeriod(method: string, text: string) {
    if (!methodNeedsRangeFor(method)) {
      resetPeriod()
      return
    }
    const span = spanOf(text)
    if (span === null) {
      resetPeriod()
      return
    }
    const bounds = periodFor(span)
    scopeAllTime.value = false
    scopeFrom.value = bounds.after
    scopeTo.value = bounds.before
  }

  function clearComposerForMethodSwitch() {
    restoreComposer('')
    stagedText.value = null
    stagedPulse.value = false
  }

  function applyScopeMethod(method: string) {
    scopeMethod.value = method
    scopeWorks.value = []
    scopeFocusOnly.value = false
    adoptStatedPeriod(method, '')
    clearComposerForMethodSwitch()
  }

  function chooseExampleMethod(method: string) {
    if (method === '' || method === scopeMethod.value) return
    if (hasMessages()) return
    const typed = composerText.value.trim()
    const modified = typed !== '' && stagedText.value !== typed
    if (modified) {
      switchMethodPending.value = method
      return
    }
    applyScopeMethod(method)
  }

  function resolveExampleMethod(confirm: boolean) {
    const method = switchMethodPending.value
    switchMethodPending.value = null
    if (!confirm || method === null) return
    applyScopeMethod(method)
  }

  function onComposerInput(event: Event) {
    const target = event.target as HTMLTextAreaElement | null
    if (target) composerText.value = target.value
  }

  function stageExample(question: string, method: string, works: string[] = []) {
    const text = question.trim()
    if (text === '') return
    if (method !== '') {
      scopeMethod.value = method
      if (methodOffersWorksFor(method)) {
        scopeWorks.value = [...works]
      } else {
        scopeWorks.value = []
        scopeFocusOnly.value = false
      }
      adoptStatedPeriod(method, text)
    }
    restoreComposer(text)
    stagedText.value = text
    stagedPulse.value = true
  }

  function clearStaged() {
    stagedPulse.value = false
  }

  return {
    stagedPulse,
    stagedText,
    composerText,
    switchMethodPending,
    confirmSwitchMethod,
    composerDraft,
    startPromptHeight,
    dockPromptHeight,
    restoreComposer,
    methodOffersWorks: methodOffersWorksFor,
    methodNeedsRange: methodNeedsRangeFor,
    adoptStatedPeriod,
    resetPeriod,
    applyScopeMethod,
    clearComposerForMethodSwitch,
    chooseExampleMethod,
    resolveExampleMethod,
    onComposerInput,
    stageExample,
    clearStaged,
  }
}
