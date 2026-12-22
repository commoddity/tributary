// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import ReaderPanelTabs from './ReaderPanelTabs.vue'
import { BROWSE_STATE_STORAGE_KEY, useBrowseState } from '@/composables/useBrowseState'

const documentJson = {
  id: 42,
  title: 'River Notes',
  kind: 'book',
  authors: ['A. Example'],
  source: { id: 'pg-1', name: 'Public Domain Shelf' },
  published_at: '1912-01-01T00:00:00Z',
  language: 'en',
  canonical_url: 'https://example.com/river',
  media_url: '',
}

const contentJson = {
  document_id: 42,
  section: ['Part I'],
  offset: 0,
  text: 'First paragraph.\n\nSecond paragraph.',
  paragraph_starts: [0, 18],
  truncated: false,
}

const browsePage = {
  documents: [
    {
      id: 42,
      title: 'River Notes',
      authors: ['A. Example'],
      kind: 'book',
      source_name: 'Public Domain Shelf',
      published_at: '1912-01-01T00:00:00Z',
      date_precision: 'year',
    },
  ],
  total: 1,
  page: 1,
  per_page: 32,
}

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function stubFetch(overrides: { browse?: unknown; favourites?: unknown } = {}) {
  const requests: { url: string; method: string; body?: string }[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      const method = (init?.method ?? 'GET').toUpperCase()
      requests.push({ url: target, method, body: init?.body ? String(init.body) : undefined })
      if (target.includes('/content')) return jsonResponse(contentJson)
      if (target.includes('/v1/documents?')) return jsonResponse(overrides.browse ?? browsePage)
      if (target.includes('/v1/favourites')) {
        if (method === 'GET') return jsonResponse(overrides.favourites ?? { ...browsePage, documents: [] })
        return jsonResponse({ ok: true })
      }
      return jsonResponse(documentJson)
    }),
  )
  return requests
}

const props = {
  documentId: 42,
  chunkId: null,
  sectionPath: ['Part I'],
}

describe('ReaderPanelTabs', () => {
  beforeEach(() => {
    setToken('dev')
    if (!Element.prototype.scrollIntoView) {
      Element.prototype.scrollIntoView = () => {}
    }
    vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(() => {})
    localStorage.setItem('tributary.reader.tab', 'read')
    localStorage.setItem(`${BROWSE_STATE_STORAGE_KEY}.kind`, '')
    localStorage.setItem(`${BROWSE_STATE_STORAGE_KEY}.query`, '')
    if (typeof IntersectionObserver === 'undefined') {
      vi.stubGlobal(
        'IntersectionObserver',
        class {
          observe() {}
          disconnect() {}
        },
      )
    }
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    document.body.innerHTML = ''
  })

  it('shows Read, Search/Browse and Favourites tabs and the Read kind badge', async () => {
    stubFetch()
    const wrapper = mount(ReaderPanelTabs, { props })
    await flushPromises()
    expect(wrapper.find('[data-testid="reader-tab-read"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="reader-tab-browse"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="reader-tab-favourites"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="reader-kind-badge"]').text()).toBe('Book')
  })

  it('opens the passage full screen with a close button and backdrop blur', async () => {
    stubFetch()
    const wrapper = mount(ReaderPanelTabs, { props, attachTo: document.body })
    await flushPromises()
    await wrapper.get('[data-testid="reader-fullscreen-toggle"]').trigger('click')
    await flushPromises()
    const dialog = document.body.querySelector('[data-testid="reader-fullscreen-dialog"]')
    expect(dialog).not.toBeNull()
    expect(dialog?.textContent).toContain('River Notes')
    expect(document.body.querySelector('[data-testid="reader-fullscreen-close"]')).not.toBeNull()
    const body = document.body.querySelector('[data-testid="reader-fullscreen-body"]')
    expect(body?.className).toContain('max-w-3xl')
    wrapper.unmount()
  })

  it('loads Browse cards and opens a chosen document', async () => {
    stubFetch()
    const wrapper = mount(ReaderPanelTabs, { props })
    await flushPromises()
    await wrapper.get('[data-testid="reader-tab-browse"]').trigger('click')
    await flushPromises()
    const card = wrapper.get('[data-testid="document-card-title"]')
    expect(card.text()).toBe('River Notes')
    await card.trigger('click')
    await flushPromises()
    expect(wrapper.emitted('openDocument')?.[0]?.[0]).toMatchObject({ id: 42 })
    expect(wrapper.find('[data-testid="reader-tabpanel-read"]').exists()).toBe(true)
  })

  it('switches kind filters without showing a loading flash or clearing cards', async () => {
    let resolveBrowse: ((value: Response) => void) | null = null
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        const target = String(url)
        if (target.includes('/content')) return jsonResponse(contentJson)
        if (target.includes('/v1/documents?')) {
          if (target.includes('kind=')) {
            return await new Promise<Response>((resolve) => {
              resolveBrowse = resolve
            })
          }
          return jsonResponse(browsePage)
        }
        return jsonResponse(documentJson)
      }),
    )
    const wrapper = mount(ReaderPanelTabs, { props })
    await flushPromises()
    await wrapper.get('[data-testid="reader-tab-browse"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="document-card-title"]').text()).toBe('River Notes')

    await wrapper.get('[data-testid="browse-kind-article"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="browse-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="document-card-title"]').text()).toBe('River Notes')

    resolveBrowse?.(jsonResponse(browsePage))
    await flushPromises()
    wrapper.unmount()
  })

  it('restores the saved browse kind and query from storage', async () => {
    localStorage.setItem('tributary.reader.tab', 'browse')
    localStorage.setItem(`${BROWSE_STATE_STORAGE_KEY}.kind`, 'book')
    localStorage.setItem(`${BROWSE_STATE_STORAGE_KEY}.query`, 'river')
    stubFetch()
    const wrapper = mount(ReaderPanelTabs, { props: { ...props, documentId: null } })
    await flushPromises()
    expect((wrapper.get('[data-testid="browse-search-input"]').element as HTMLInputElement).value).toBe('river')
    expect(wrapper.get('[data-testid="browse-kind-book"]').attributes('aria-pressed')).toBe('true')
    wrapper.unmount()
  })

  it('persists the selected tab and restores it on reload', async () => {
    localStorage.setItem('tributary.reader.tab', 'read')
    stubFetch()
    const wrapper = mount(ReaderPanelTabs, { props })
    await flushPromises()
    await wrapper.get('[data-testid="reader-tab-favourites"]').trigger('click')
    expect(localStorage.getItem('tributary.reader.tab')).toBe('favourites')
    wrapper.unmount()
    const reopened = mount(ReaderPanelTabs, { props })
    await flushPromises()
    expect(reopened.find('[data-testid="reader-tabpanel-favourites"]').exists()).toBe(true)
    reopened.unmount()
  })

  it('formats a large result count with comma separators', async () => {
    localStorage.setItem('tributary.reader.tab', 'browse')
    const state = useBrowseState()
    state.documents.value = []
    state.total.value = 0
    stubFetch({ browse: { ...browsePage, total: 12345 } })
    const wrapper = mount(ReaderPanelTabs, { props: { ...props, documentId: null } })
    await flushPromises()
    expect(wrapper.get('[data-testid="browse-count"]').text()).toBe('12,345 items')
    wrapper.unmount()
  })

  it('shows a light green add-to-focus banner in browse and favourites only when add mode is on', async () => {
    localStorage.setItem('tributary.reader.tab', 'browse')
    stubFetch({ favourites: browsePage })
    const wrapper = mount(ReaderPanelTabs, { props: { ...props, documentId: null, addTarget: '', addedTitles: [] } })
    await flushPromises()
    expect(wrapper.find('[data-testid="browse-add-mode-banner"]').exists()).toBe(false)
    wrapper.unmount()

    const adding = mount(ReaderPanelTabs, {
      props: { ...props, documentId: null, addTarget: 'plan', addedTitles: [] },
    })
    await flushPromises()
    const banner = adding.get('[data-testid="browse-add-mode-banner"]')
    expect(banner.text()).toContain('Add to focus mode is on')
    expect(banner.classes().some((c) => c.startsWith('bg-emerald'))).toBe(true)
    await adding.get('[data-testid="reader-tab-favourites"]').trigger('click')
    await flushPromises()
    expect(adding.find('[data-testid="favourites-add-mode-banner"]').exists()).toBe(true)
    adding.unmount()
  })

  it('prompts before removing a favourite', async () => {
    const requests = stubFetch({ favourites: browsePage })
    const wrapper = mount(ReaderPanelTabs, { props })
    await flushPromises()
    await wrapper.get('[data-testid="reader-tab-favourites"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="favourites-list"]').exists()).toBe(true)
    await wrapper.get('[data-testid="document-card-remove"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="favourite-remove-prompt"]')).not.toBeNull()
    expect(requests.some((r) => r.method === 'DELETE')).toBe(false)
    ;(document.querySelector('[data-testid="favourite-remove-confirm"]') as HTMLElement).click()
    await flushPromises()
    expect(requests.some((r) => r.method === 'DELETE')).toBe(true)
  })
})
