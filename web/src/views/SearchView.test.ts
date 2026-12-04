// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import App from '@/App.vue'
import { useSourcePane } from '@/composables/useSourcePane'
import { setToken } from '@/lib/api'
import { createAuth } from '@/lib/auth'
import { installSession, resetSession } from '@/lib/session'
import { router } from '@/router'

import type { VueWrapper } from '@vue/test-utils'
import type { SearchHit } from '@/lib/api'

const facetsBody = {
  topics: [],
  sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }],
  kinds: [{ kind: 'book', count: 1 }],
  dates: [],
  counts: { documents: 1 },
}

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function documentJson(mediaUrl: string) {
  return {
    id: 42,
    title: 'River Notes',
    kind: mediaUrl === '' ? 'book' : 'podcast_episode',
    authors: [],
    source: { id: 'pg-1', name: 'Public Domain Shelf' },
    published_at: '1912-01-01T00:00:00Z',
    language: 'en',
    canonical_url: 'https://example.com/river',
    media_url: mediaUrl,
  }
}

function contentJson() {
  return {
    document_id: 42,
    section: ['Part I'],
    offset: 0,
    text: 'alpha beta gamma',
    truncated: false,
    deep_link: 'https://example.com/river',
  }
}

function bookHit(overrides: Partial<SearchHit> = {}): SearchHit {
  return {
    chunk_id: 9,
    document_id: 42,
    title: 'River Notes',
    kind: 'book',
    source: 'pg-1',
    authors: [],
    published_at: '1912-01-01T00:00:00Z',
    snippet: 'alpha beta',
    locator: {
      document_id: 42,
      section_path: ['Part I'],
      char_start: 6,
      char_end: 10,
    },
    deep_link: 'https://example.com/original',
    score: 1,
    rank_sources: { bm25: null, vector: null, rerank: null },
    ...overrides,
  }
}

function searchBody(results: SearchHit[]) {
  return { results, warnings: [], meta: { took_ms: 1, reranked: false } }
}

function stubStorage() {
  const storage = new Map<string, string>()
  vi.stubGlobal('sessionStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => {
      storage.set(key, value)
    },
    removeItem: (key: string) => {
      storage.delete(key)
    },
  })
  setToken('dev')
  signIn()
}

function installFetch(options: {
  facetsStatus?: number
  search?: (init?: RequestInit) => Promise<Response> | Response
  mediaUrl?: string
} = {}) {
  const calls: { url: string; init?: RequestInit }[] = []
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const target = String(url)
    calls.push({ url: target, init })
    const path = new URL(target, 'http://local').pathname
    if (path === '/v1/runtime') {
      return json(200, { chat: { mode: 'live', ready: true } })
    }
    if (path === '/v1/facets') {
      if ((options.facetsStatus ?? 200) !== 200) {
        return json(options.facetsStatus ?? 500, { error: 'internal', message: 'facets down' })
      }
      return json(200, facetsBody)
    }
    if (path === '/v1/search') {
      return options.search?.(init) ?? json(200, searchBody([]))
    }
    if (path === '/v1/documents/42') {
      return json(200, documentJson(options.mediaUrl ?? ''))
    }
    if (path === '/v1/documents/42/content') {
      return json(200, contentJson())
    }
    return new Response('not found', { status: 404 })
  }))
  return calls
}

async function mountSearch() {
  class ResizeObserverStub {
    observe() { }
    unobserve() { }
    disconnect() { }
  }
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  await router.push({ path: '/search' })
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

async function submitQuery(wrapper: VueWrapper, value: string) {
  await wrapper.get('#search-query').setValue(value)
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

// signIn installs a session that is already signed in, so App.vue renders the
// app rather than the sign-in view.
function signIn() {
  const auth = createAuth({
    config: {
      issuer: 'https://auth.test/',
      clientId: 'spa',
      audience: 'https://api.test',
      redirectURI: 'http://127.0.0.1:5173/callback',
      logoutRedirectURI: 'http://127.0.0.1:5173/',
    },
    discover: async () => ({
      issuer: 'https://auth.test/',
      authorization_endpoint: 'https://auth.test/authorize',
      token_endpoint: 'https://auth.test/token',
    }),
    exchangeCode: async () => ({ accessToken: 'at', refreshToken: 'rt', expiresIn: 3600 }),
    refresh: async () => ({ accessToken: 'at', refreshToken: 'rt', expiresIn: 3600 }),
    navigate: () => {},
    now: () => Date.now(),
    challengeFor: async () => 'c',
    randomString: () => 'r',
  })
  auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt', expiresIn: 3600 }, 3600)
  installSession(auth)
}

describe('SearchView', () => {
  let wrapper: VueWrapper | undefined

  afterEach(() => {
    resetSession()
    useSourcePane().close()
    wrapper?.unmount()
    wrapper = undefined
    vi.unstubAllGlobals()
  })

  it('shows a labelled query and the facet filters', async () => {
    stubStorage()
    installFetch()
    wrapper = await mountSearch()
    const label = wrapper.findAll('label').find((item) => item.text() === 'Query')
    expect(label?.attributes('for')).toBe('search-query')
    expect(wrapper.get('#search-query').exists()).toBe(true)
    expect(wrapper.findAll('button').some((button) => button.text() === 'Search')).toBe(true)
    expect(wrapper.get('[aria-label="Content type"]').exists()).toBe(true)
    expect(wrapper.get('[aria-label="Choose sources"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('No results.')
  })

  it('lists a hit for the query and the selected filters', async () => {
    stubStorage()
    const calls = installFetch({
      search: () => json(200, searchBody([bookHit()])),
    })
    wrapper = await mountSearch()
    await wrapper.get('#search-query').setValue('pigeons')
    const book = wrapper.findAll('button').find((button) => button.text().startsWith('Book'))
    await book?.trigger('click')
    await wrapper.get('[aria-label="Choose sources"]').trigger('click')
    // The picker is portalled into the document body.
    await flushPromises()
    const source = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('Public Domain Shelf'),
    )
    expect(source).toBeTruthy()
    source?.click()
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const searchCall = calls.find((call) => new URL(call.url, 'http://local').pathname === '/v1/search')
    expect(JSON.parse(String(searchCall?.init?.body))).toEqual({
      q: 'pigeons',
      kinds: ['book'],
      sources: ['pg-1'],
    })
    const result = wrapper.findAll('button').find((button) => button.text().includes('River Notes'))
    expect(result?.text()).toContain('River Notes')
    expect(result?.text()).toContain('book')
    expect(result?.text()).toContain('pg-1')
    expect(result?.text()).toContain('alpha beta')
  })

  it('sends only the query when no filter is selected', async () => {
    stubStorage()
    const calls = installFetch({
      search: () => json(200, searchBody([bookHit()])),
    })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    const searchCall = calls.find((call) => new URL(call.url, 'http://local').pathname === '/v1/search')
    expect(JSON.parse(String(searchCall?.init?.body))).toEqual({ q: 'pigeons' })
  })

  it('shows an empty result without an error alert', async () => {
    stubStorage()
    installFetch({ search: () => json(200, searchBody([])) })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    expect(wrapper.text()).toContain('No results.')
    expect(wrapper.findAll('button').some((button) => button.text().includes('River Notes'))).toBe(false)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  })

  it('shows a search error without the empty state', async () => {
    stubStorage()
    installFetch({
      search: () => json(500, { error: 'internal', message: 'internal error' }),
    })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    expect(wrapper.get('[role="alert"]').text()).toBe('internal error')
    expect(wrapper.text()).not.toContain('No results.')
  })

  it('asks for a query and does not call search', async () => {
    stubStorage()
    const calls = installFetch()
    wrapper = await mountSearch()
    await submitQuery(wrapper, '   ')
    expect(calls.some((call) => new URL(call.url, 'http://local').pathname === '/v1/search')).toBe(false)
    expect(wrapper.get('[role="alert"]').text()).toBe('Enter a query.')
  })

  it('still searches when facets fail to load', async () => {
    stubStorage()
    const calls = installFetch({
      facetsStatus: 500,
      search: () => json(200, searchBody([])),
    })
    wrapper = await mountSearch()
    expect(wrapper.text()).toContain('Could not load filters')
    await submitQuery(wrapper, 'pigeons')
    const searchCall = calls.find((call) => new URL(call.url, 'http://local').pathname === '/v1/search')
    expect(JSON.parse(String(searchCall?.init?.body))).toEqual({ q: 'pigeons' })
  })

  it('shows Searching until the request resolves', async () => {
    stubStorage()
    let resolveSearch: (response: Response) => void = () => { }
    const pending = new Promise<Response>((resolve) => {
      resolveSearch = resolve
    })
    installFetch({ search: () => pending })
    wrapper = await mountSearch()
    await wrapper.get('#search-query').setValue('pigeons')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Searching')
    expect(wrapper.text()).not.toContain('No results.')
    resolveSearch(json(200, searchBody([])))
    await flushPromises()
    expect(wrapper.text()).not.toContain('Searching')
    expect(wrapper.text()).toContain('No results.')
  })

  it('opens a book hit in the source pane and stays on search', async () => {
    stubStorage()
    installFetch({ search: () => json(200, searchBody([bookHit()])) })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    const result = wrapper.findAll('button').find((button) => button.text().includes('River Notes'))
    await result?.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/search')
    expect(wrapper.get('mark').text()).toBe('beta')
    const source = wrapper.get('aside[aria-label="Source"]')
    expect(source.classes()).toContain('fixed')
    expect(source.classes()).toContain('lg:static')
    const close = wrapper.findAll('button').find((button) => button.text() === 'Close')
    await close?.trigger('click')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)
  })

  it('opens a podcast hit in the source pane and stays on search', async () => {
    stubStorage()
    installFetch({
      mediaUrl: 'https://cdn.example.com/ep.mp3',
      search: () => json(200, searchBody([bookHit({
        kind: 'podcast_episode',
        locator: {
          document_id: 42,
          section_path: ['Part I'],
          char_start: 6,
          char_end: 10,
          start_ms: 12000,
        },
        deep_link: 'https://cdn.example.com/ep.mp3#t=12',
      })])),
    })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    const result = wrapper.findAll('button').find((button) => button.text().includes('River Notes'))
    await result?.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/search')
    expect(wrapper.get('audio').attributes('src')).toBe('https://cdn.example.com/ep.mp3')
    expect(wrapper.findAll('button').some((button) => button.text() === 'Play from here')).toBe(true)
  })

  it('renders a source opened through the shared pane and stays on search', async () => {
    stubStorage()
    installFetch()
    useSourcePane().open('/read/42?char_start=6&char_end=10')
    wrapper = await mountSearch()
    expect(router.currentRoute.value.path).toBe('/search')
    expect(wrapper.get('mark').text()).toBe('beta')
  })

  it('lists a kind other hit and does not open the pane', async () => {
    stubStorage()
    installFetch({
      search: () => json(200, searchBody([bookHit({ kind: 'other' })])),
    })
    wrapper = await mountSearch()
    await submitQuery(wrapper, 'pigeons')
    const result = wrapper.findAll('button').find((button) => button.text().includes('River Notes'))
    expect(result).toBeTruthy()
    await result?.trigger('click')
    await flushPromises()
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)
  })
})
