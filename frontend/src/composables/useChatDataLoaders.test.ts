// @vitest-environment jsdom

import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'

const listFacets = vi.fn()
const listMethods = vi.fn()
const listSuggestions = vi.fn()

vi.mock('@/lib/api', async () => {
  const actual = await vi.importActual<typeof import('@/lib/api')>('@/lib/api')
  return {
    ...actual,
    listFacets: (...args: unknown[]) => listFacets(...args),
  }
})

vi.mock('@/lib/research', async () => {
  const actual = await vi.importActual<typeof import('@/lib/research')>('@/lib/research')
  return {
    ...actual,
    listMethods: (...args: unknown[]) => listMethods(...args),
    listSuggestions: (...args: unknown[]) => listSuggestions(...args),
  }
})

import { useChatDataLoaders } from './useChatDataLoaders'

function makeDeps() {
  return {
    researchMethods: ref([]),
    scopeMethod: ref(''),
    scopeKinds: ref<{ kind: string; count: number }[]>([]),
    scopeKindsOn: ref<string[]>([]),
    scopeNewsMode: ref<'all' | 'journalism'>('all'),
    journalismCount: ref(-1),
    setRightCollapsed: vi.fn(),
    openSourceHref: vi.fn(),
  }
}

describe('useChatDataLoaders', () => {
  beforeEach(() => {
    listFacets.mockReset()
    listMethods.mockReset()
    listSuggestions.mockReset()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('defaults scopeMethod to literature-review when offered', async () => {
    listMethods.mockResolvedValue([
      { name: 'simple-retrieval' },
      { name: 'literature-review' },
    ])
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await loaders.loadMethods()
    expect(deps.scopeMethod.value).toBe('literature-review')
  })

  it('falls back to the first method when literature-review is absent', async () => {
    listMethods.mockResolvedValue([{ name: 'simple-retrieval' }])
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await loaders.loadMethods()
    expect(deps.scopeMethod.value).toBe('simple-retrieval')
  })

  it('clears methods when loading fails', async () => {
    listMethods.mockRejectedValue(new Error('boom'))
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await loaders.loadMethods()
    expect(deps.researchMethods.value).toEqual([])
  })

  it('populates corpus counts and scope kinds from facets', async () => {
    listFacets.mockResolvedValue({
      counts: { documents: 12, journalism: 3 },
      kinds: [
        { kind: 'book', count: 5 },
        { kind: 'article', count: 7 },
        { kind: 'other', count: 2 },
        { kind: 'empty', count: 0 },
      ],
    })
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await loaders.loadCorpusCounts()
    expect(loaders.corpusCounts.value).toEqual({ documents: 12, books: 5, articles: 7 })
    expect(deps.scopeKinds.value).toEqual([
      { kind: 'book', count: 5 },
      { kind: 'article', count: 7 },
    ])
    expect(deps.scopeKindsOn.value).toEqual(['book', 'article'])
    expect(deps.journalismCount.value).toBe(3)
  })

  it('switches news mode to all when there is no journalism', async () => {
    listFacets.mockResolvedValue({
      counts: { documents: 4, journalism: 0 },
      kinds: [{ kind: 'book', count: 4 }],
    })
    const deps = makeDeps()
    deps.scopeNewsMode.value = 'journalism'
    const loaders = useChatDataLoaders(deps)
    await loaders.loadCorpusCounts()
    expect(deps.scopeNewsMode.value).toBe('all')
  })

  it('leaves corpus counts undefined when facet loading fails', async () => {
    listFacets.mockRejectedValue(new Error('offline'))
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await loaders.loadCorpusCounts()
    expect(loaders.corpusCounts.value).toBeUndefined()
    expect(deps.scopeKinds.value).toEqual([])
    expect(deps.scopeKindsOn.value).toEqual([])
    expect(deps.journalismCount.value).toBe(-1)
  })

  it('marks the start screen ready even when suggestion loading rejects', async () => {
    listSuggestions.mockRejectedValue(new Error('down'))
    listFacets.mockResolvedValue({ counts: { documents: 0 }, kinds: [] })
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    await expect(loaders.startScreenSettled()).rejects.toThrow('down')
    expect(loaders.startReady.value).toBe(true)
  })

  it('reloads suggestions until every offered method has a pool', async () => {
    vi.useFakeTimers()
    listSuggestions
      .mockResolvedValueOnce({
        'literature-review': [{ question: 'What subjects are in the corpus?' }],
      })
      .mockResolvedValueOnce({
        'literature-review': [{ question: 'What subjects are in the corpus?' }],
        'compare-sources': [{ question: 'Which account leaves out the years?' }],
        'build-a-timeline': [{ question: 'How did the harbour change after 1960?' }],
        'simple-retrieval': [{ question: 'How did the river valley change after the dam?' }],
      })
    listFacets.mockResolvedValue({ counts: { documents: 0 }, kinds: [] })
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    try {
      await loaders.startScreenSettled()
      expect(loaders.suggestions.value['compare-sources']).toBeUndefined()
      expect(listSuggestions).toHaveBeenCalledTimes(1)

      await vi.advanceTimersByTimeAsync(4_000)
      expect(listSuggestions).toHaveBeenCalledTimes(2)
      expect(loaders.suggestions.value['compare-sources']).toEqual([
        { question: 'Which account leaves out the years?' },
      ])
      expect(loaders.suggestions.value['build-a-timeline']?.[0]?.question)
        .toBe('How did the harbour change after 1960?')
      expect(loaders.suggestions.value['simple-retrieval']?.[0]?.question)
        .toBe('How did the river valley change after the dam?')

      await vi.advanceTimersByTimeAsync(4_000)
      expect(listSuggestions).toHaveBeenCalledTimes(2)
    } finally {
      loaders.stopSuggestionPoll()
    }
  })

  it('opens a source citation and expands a collapsed pane', () => {
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    loaders.openSource({ n: 1, quote: 'q', kind: 'book', document_id: 7 })
    expect(deps.setRightCollapsed).toHaveBeenCalledWith(false)
    expect(deps.openSourceHref).toHaveBeenCalledWith('/read/7?quote=q')
  })

  it('forces the reader onto its Read tab when a citation opens it', () => {
    localStorage.setItem('tributary.reader.tab', 'browse')
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    loaders.openSource({ n: 1, quote: 'q', kind: 'book', document_id: 7 })
    expect(localStorage.getItem('tributary.reader.tab')).toBe('read')
  })

  it('opens full screen without opening the side panel', () => {
    localStorage.setItem('tributary.reader.tab', 'browse')
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    loaders.openSourceFullscreen({ n: 1, quote: 'q', kind: 'book', document_id: 7 })
    expect(deps.openSourceHref).toHaveBeenCalledWith('/read/7?quote=q')
    expect(deps.setRightCollapsed).not.toHaveBeenCalled()
    expect(localStorage.getItem('tributary.reader.tab')).toBe('read')
  })

  it('leaves the saved tab alone when a work opens from Browse or Favourites', () => {
    localStorage.setItem('tributary.reader.tab', 'favourites')
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    loaders.openBrowsedDocument({ id: 42 })
    expect(localStorage.getItem('tributary.reader.tab')).toBe('favourites')
  })

  it('opens a browsed document by id', () => {
    const deps = makeDeps()
    const loaders = useChatDataLoaders(deps)
    loaders.openBrowsedDocument({ id: 42 })
    expect(deps.setRightCollapsed).toHaveBeenCalledWith(false)
    expect(deps.openSourceHref).toHaveBeenCalledWith('/read/42')
  })
})
