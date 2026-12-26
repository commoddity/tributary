import { ref, type Ref } from 'vue'

import { listFacets, type CitationPayload } from '@/lib/api'
import { METHOD_ORDER, orderMethods } from '@/lib/method-label'
import { listMethods, listSuggestions, type ResearchMethod, type SuggestionPools } from '@/lib/research'
import type { NewsMode } from '@/lib/scope-summary'
import { sourceHref } from '@/lib/reader-url'
import { requestReaderFullscreen, setReaderTab } from '@/composables/useReaderTab'

export function useChatDataLoaders(deps: {
  researchMethods: Ref<ResearchMethod[]>
  scopeMethod: Ref<string>
  scopeKinds: Ref<{ kind: string; count: number }[]>
  scopeKindsOn: Ref<string[]>
  scopeNewsMode: Ref<NewsMode>
  journalismCount: Ref<number>
  setRightCollapsed: (collapsed: boolean) => void
  openSourceHref: (href: string) => void
}) {
  const { researchMethods, scopeMethod, scopeKinds, scopeKindsOn, scopeNewsMode, journalismCount, setRightCollapsed, openSourceHref } = deps

  const suggestions = ref<SuggestionPools>({})
  const startReady = ref(false)
  const corpusCounts = ref<{ documents: number; books: number; articles: number } | undefined>(undefined)
  const suggestionPollMs = 4_000
  let suggestionPoll: ReturnType<typeof setInterval> | undefined

  function poolsReady(pools: SuggestionPools): boolean {
    return METHOD_ORDER.every((method) => (pools[method]?.length ?? 0) > 0)
  }

  function stopSuggestionPoll() {
    if (suggestionPoll === undefined) return
    clearInterval(suggestionPoll)
    suggestionPoll = undefined
  }

  function syncSuggestionPoll() {
    if (poolsReady(suggestions.value)) {
      stopSuggestionPoll()
      return
    }
    if (suggestionPoll !== undefined) return
    suggestionPoll = setInterval(() => {
      void loadSuggestions()
    }, suggestionPollMs)
  }

  async function loadMethods() {
    try {
      researchMethods.value = orderMethods(await listMethods())
      if (scopeMethod.value === '') {
        const names = researchMethods.value.map((method) => method.name)
        scopeMethod.value = names.includes('literature-review') ? 'literature-review' : (names[0] ?? '')
      }
    } catch {
      researchMethods.value = []
    }
  }

  async function loadCorpusCounts() {
    try {
      const facets = await listFacets()
      const countOf = (kind: string) => facets.kinds.find((item) => item.kind === kind)?.count ?? 0
      corpusCounts.value = {
        documents: facets.counts.documents,
        books: countOf('book'),
        articles: countOf('article'),
      }
      scopeKinds.value = facets.kinds.filter((item) => item.kind !== 'other' && item.count > 0)
      scopeKindsOn.value = scopeKinds.value.map((item) => item.kind)
      journalismCount.value = facets.counts.journalism ?? -1
      if (journalismCount.value === 0 && scopeNewsMode.value !== 'all') {
        scopeNewsMode.value = 'all'
      }
    } catch {
      corpusCounts.value = undefined
      scopeKinds.value = []
      scopeKindsOn.value = []
      journalismCount.value = -1
    }
  }

  async function loadSuggestions() {
    suggestions.value = await listSuggestions()
    syncSuggestionPoll()
  }

  async function startScreenSettled() {
    try {
      await Promise.all([loadSuggestions(), loadCorpusCounts()])
    } finally {
      startReady.value = true
    }
  }

  function openSource(citation: CitationPayload) {
    const href = sourceHref(citation)
    if (href !== null) {
      setRightCollapsed(false)
      setReaderTab('read')
      openSourceHref(href)
    }
  }

  function openSourceFullscreen(citation: CitationPayload) {
    const href = sourceHref(citation)
    if (href === null) {
      return
    }
    setReaderTab('read')
    openSourceHref(href)
    requestReaderFullscreen()
  }

  function openBrowsedDocument(doc: { id: number }) {
    setRightCollapsed(false)
    openSourceHref(`/read/${doc.id}`)
  }

  return {
    suggestions,
    startReady,
    corpusCounts,
    loadMethods,
    loadCorpusCounts,
    loadSuggestions,
    startScreenSettled,
    stopSuggestionPoll,
    openSource,
    openSourceFullscreen,
    openBrowsedDocument,
  }
}
