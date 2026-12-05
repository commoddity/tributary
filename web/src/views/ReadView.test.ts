// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import { createAuth } from '@/lib/auth'
import { installSession, resetSession } from '@/lib/session'
import App from '@/App.vue'
import { router } from '@/router'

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

const documentJson = {
  id: 42,
  title: 'River Notes',
  kind: 'book',
  authors: [],
  source: { id: 'pg-1', name: 'Public Domain Shelf' },
  published_at: '1912-01-01T00:00:00Z',
  language: 'en',
  canonical_url: 'https://example.com/river',
  media_url: '',
}

function jsonResponse(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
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

describe('ReadView', () => {
  afterEach(async () => {
    resetSession()
    await router.push('/')
    vi.unstubAllGlobals()
  })

  it('shows the cited span on the full page', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path === '/v1/runtime') {
        return jsonResponse({ chat: { mode: 'live', ready: true } })
      }
      if (path === '/v1/documents/42') {
        return jsonResponse(documentJson)
      }
      if (path.endsWith('/content')) {
        return jsonResponse({
          document_id: 42,
          section: ['Part I'],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: 'https://example.com/river',
        })
      }
      return jsonResponse({})
    }))
    class ResizeObserverStub {
      observe() { }
      unobserve() { }
      disconnect() { }
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    await router.push('/read/42?chunk_id=9&section=Part+I&char_start=6&char_end=10')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.get('mark').text()).toBe('beta')
    expect(wrapper.find('audio').exists()).toBe(false)
    expect(wrapper.find('[aria-label="Conversations"]').exists()).toBe(false)
    expect(wrapper.findAll('button').some((button) => button.text() === 'Close')).toBe(false)
    wrapper.unmount()
  })

  // A real document's section almost never starts at character 0, so the reader
  // sends a document-absolute char_start against a section-scoped fetch. This is
  // the case that left the panel blank: the server treated the offset as
  // section-relative and returned no text.
  it('shows the cited span when the section does not start at the document start', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const parsed = new URL(String(url), 'http://local')
      const path = parsed.pathname
      if (path === '/v1/runtime') {
        return jsonResponse({ chat: { mode: 'live', ready: true } })
      }
      if (path === '/v1/documents/42') {
        return jsonResponse(documentJson)
      }
      if (path.endsWith('/content')) {
        const offset = Number(parsed.searchParams.get('offset') ?? '0')
        // The section is fetched from just before the cited span. The server
        // reports the absolute offset it actually started at.
        const start = 2000
        const body = 'lorem ipsum alpha beta gamma dolor sit amet'
        return jsonResponse({
          document_id: 42,
          section: ['Part I'],
          offset: start,
          text: body,
          truncated: false,
          deep_link: 'https://example.com/river',
        })
      }
      return jsonResponse({})
    }))
    class ResizeObserverStub {
      observe() { }
      unobserve() { }
      disconnect() { }
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    // char_start is 2018 in document coordinates: "lorem ipsum " is 12 characters,
    // so 2000 + 12 = 2012 is "alpha" and 2018 is "beta".
    await router.push('/read/42?chunk_id=9&section=Part+I&char_start=2018&char_end=2022')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.get('mark').text()).toBe('beta')
    expect(wrapper.text()).toContain('lorem ipsum')
    wrapper.unmount()
  })

  it('shows a missing document id and does not fetch', async () => {    const fetchMock = vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path === '/v1/runtime') {
        return jsonResponse({ chat: { mode: 'live', ready: true } })
      }
      return new Response('not found', { status: 404 })
    })
    vi.stubGlobal('fetch', fetchMock)
    class ResizeObserverStub {
      observe() { }
      unobserve() { }
      disconnect() { }
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    signIn()
    await router.push('/read/nope')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.text()).toContain('No document id in this URL.')
    expect(fetchMock.mock.calls.map((c) => String(c[0]))).toEqual(['/v1/runtime'])
    wrapper.unmount()
  })

  it('plays podcast audio from the reader URL and hides conversations', async () => {
    stubStorage()
    const podcast = {
      ...documentJson,
      kind: 'podcast_episode',
      media_url: 'https://cdn.example.com/ep.mp3',
    }
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path === '/v1/runtime') {
        return jsonResponse({ chat: { mode: 'live', ready: true } })
      }
      if (path === '/v1/documents/42') {
        return jsonResponse(podcast)
      }
      if (path.endsWith('/content')) {
        return jsonResponse({
          document_id: 42,
          section: ['Part I'],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: '',
        })
      }
      return jsonResponse({})
    }))
    class ResizeObserverStub {
      observe() { }
      unobserve() { }
      disconnect() { }
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    signIn()
    await router.push('/read/42?start_ms=12000&char_start=6&char_end=10')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.find('audio').exists()).toBe(true)
    expect(wrapper.find('[aria-label="Conversations"]').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('the app gate', () => {
  afterEach(() => {
    resetSession()
    vi.unstubAllGlobals()
  })

  it('never renders the app without a configured sign-in', async () => {
    // No installSession and no /v1/auth/config: the app must not render the
    // transcript, because there is no way to get a token.
    vi.stubGlobal('fetch', vi.fn(async () => new Response('not found', { status: 404 })))
    await router.push('/')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.text()).toContain('Sign-in is not configured')
    expect(wrapper.text()).not.toContain('What would you like to know?')
    wrapper.unmount()
  })
})
