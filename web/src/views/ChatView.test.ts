// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useSourcePane } from '@/composables/useSourcePane'
import { setToken } from '@/lib/api'
import { installSession, resetSession } from '@/lib/session'
import { createAuth } from '@/lib/auth'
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
  // Panel width and collapse state persist in localStorage; clear it so one
  // test's collapsed panel cannot leak into the next.
  localStorage.clear()
  setToken('dev')
}

function sse(events: { event: string; data: string }[]) {
  const text = events.map((e) => `event: ${e.event}\ndata: ${e.data}\n\n`).join('')
  return new Response(
    new ReadableStream({
      start(controller) {
        controller.enqueue(new TextEncoder().encode(text))
        controller.close()
      },
    }),
    { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
  )
}

function facetsResponse(status = 200, body: unknown = {
  topics: [],
  sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }],
  kinds: [{ kind: 'book', count: 1 }],
  dates: [],
  counts: { documents: 1 },
}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function listResponse() {
  return new Response(JSON.stringify({
    conversations: [{ id: 'abc', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z' }],
  }), { status: 200, headers: { 'Content-Type': 'application/json' } })
}

function runtimeResponse() {
  return new Response(JSON.stringify({ chat: { mode: 'live', ready: true } }), {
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
    navigate: () => { },
    now: () => Date.now(),
    challengeFor: async () => 'c',
    randomString: () => 'r',
  })
  auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt', expiresIn: 3600 }, 3600)
  installSession(auth)
}

async function mountChat() {
  class ResizeObserverStub {
    observe() { }
    unobserve() { }
    disconnect() { }
  }
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  signIn()
  await router.push({ path: '/', query: {} })
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('ChatView', () => {
  afterEach(() => {
    useSourcePane().close()
    resetSession()
    vi.unstubAllGlobals()
  })

  it('shows the question and the streamed answer', async () => {
    stubStorage()
    const bodies: unknown[] = []
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return sse([
          { event: 'meta', data: '{"conversation_id":"c1","message_id":"m1"}' },
          { event: 'token', data: '{"text":"Kept"}' },
          { event: 'citation', data: '{"n":1,"quote":"sealed citation quote","title":"River Notes","document_id":7}' },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Kept')
    })
    expect(wrapper.text()).toContain('hello corpus')
    expect(bodies[0]).toEqual({ message: 'hello corpus' })
    expect(router.currentRoute.value.path).toBe('/')
    expect(router.currentRoute.value.query.conversation_id).toBe('c1')
    expect(wrapper.get('[aria-label="Settings"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('sealed citation quote')
    const copy = wrapper.get('[aria-label="Copy answer"]')
    expect(copy).toBeTruthy()
    await copy.trigger('click')
    expect(writeText).toHaveBeenCalledWith('Kept\n\nSources\nRiver Notes')
    wrapper.unmount()
  })

  it('shows a chip for a verified marker and muted text for the rest', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return sse([
          { event: 'token', data: '{"text":"See [1] and [2]."}' },
          {
            event: 'citation',
            data: '{"n":1,"quote":"quoted span","title":"River Notes","source":"pg-1","published_at":"1912-01-01T00:00:00Z","document_id":7}',
          },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('See')
    })
    // A verified marker is a numbered chip; the work's name lives in the
    // popover it opens, not in the prose.
    expect(wrapper.findAll('button').some((button) => button.text() === '[1]')).toBe(true)
    expect(wrapper.findAll('span.text-muted-foreground').some((span) => span.text() === '[2]')).toBe(true)
    expect(wrapper.text()).toContain('Sources')
    expect(wrapper.text()).toContain('and')
    // The unverified marker has no citation, so it is never a chip.
    expect(wrapper.findAll('button').filter((button) => button.text() === '[2]')).toHaveLength(0)
    expect(wrapper.findAll('a').every((anchor) => !anchor.text().includes('[2]'))).toBe(true)
    expect(bodies[0]).toEqual({ message: 'hello corpus' })
    expect(wrapper.html()).not.toMatch(/<script/i)
    wrapper.unmount()
  })

  it('sends the selected kind and source on the next question', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return sse([{ event: 'done', data: '{}' }])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const filters = wrapper.findAll('button').find((button) => button.text() === 'Filters')
    expect(filters).toBeTruthy()
    await filters?.trigger('click')
    const book = wrapper.findAll('button').find((button) => button.text().startsWith('Book'))
    expect(book).toBeTruthy()
    await book?.trigger('click')
    await wrapper.get('[aria-label="Choose sources"]').trigger('click')
    // The picker is portalled, so its options are in the document body rather
    // than inside the wrapper's own tree.
    await flushPromises()
    const source = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('Public Domain Shelf'),
    )
    expect(source).toBeTruthy()
    source?.click()
    await flushPromises()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(bodies[0]).toEqual({ message: 'hello', kinds: ['book'], sources: ['pg-1'] })
    await book?.trigger('click')
    await area.setValue('again')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(bodies[1]).toEqual({ message: 'again', sources: ['pg-1'] })
    wrapper.unmount()
  })

  it('still sends the question when facets fail to load', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse(500, { error: 'unavailable', message: 'facets down' })
      }
      if (String(url).startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return sse([{ event: 'done', data: '{}' }])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    await flushPromises()
    expect(wrapper.text()).toContain('Could not load filters')
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(bodies[0]).toEqual({ message: 'hello' })
    wrapper.unmount()
  })

  it('stops an open stream and keeps the partial answer', async () => {
    stubStorage()
    let signal: AbortSignal | undefined
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        signal = init?.signal ?? undefined
        const stream = new ReadableStream({
          start(controller) {
            controller.enqueue(new TextEncoder().encode('event: token\ndata: {"text":"Part"}\n\n'))
            init?.signal?.addEventListener('abort', () => {
              controller.error(new DOMException('aborted', 'AbortError'))
            })
          },
        })
        return new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Part')
    })
    const stop = wrapper.findAll('button').find((b) => b.attributes('aria-label') === 'Stop')
    expect(stop).toBeTruthy()
    await stop?.trigger('click')
    await flushPromises()
    expect(signal?.aborted).toBe(true)
    expect(wrapper.text()).toContain('Part')
    wrapper.unmount()
  })

  it('shows a failed answer in the thread', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        return sse([
          { event: 'status', data: '{"phase":"searching"}' },
          { event: 'error', data: '{"code":"answer_failed","message":"answer failed"}' },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('The answer failed.')
    })
    expect(wrapper.text()).toContain('hello corpus')
    wrapper.unmount()
  })

  it('sends a suggestion and lists conversations', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return sse([
          { event: 'token', data: '{"text":"Noted"}' },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.text()).toContain('New chat')
    expect(wrapper.text()).toContain('Ask a question.')
    const suggestion = wrapper.findAll('button').find((b) => b.text() === 'What subjects are in the corpus?')
    expect(suggestion).toBeTruthy()
    await suggestion?.trigger('click')
    await flushPromises()
    expect(bodies[0]).toEqual({ message: 'What subjects are in the corpus?' })
    wrapper.unmount()
  })

  it('archives a chat into the collapsed archived section and deletes a chat', async () => {
    stubStorage()
    const calls: { method: string; url: string; body?: string }[] = []
    let archived = false
    const rows = () => [
      { id: 'abc', title: 'First question', created_at: '2026-01-01T00:00:00Z', updated_at: new Date().toISOString(), archived },
    ]
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      const method = init?.method ?? 'GET'
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/conversations') && method === 'PATCH') {
        calls.push({ method, url: target, body: String(init?.body) })
        archived = JSON.parse(String(init?.body)).archived
        return new Response(JSON.stringify({ id: 'abc', archived }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/conversations') && method === 'DELETE') {
        calls.push({ method, url: target })
        return new Response(null, { status: 204 })
      }
      if (target.startsWith('/v1/conversations')) {
        return new Response(JSON.stringify({ conversations: rows() }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return new Response(JSON.stringify({ conversations: rows() }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }))

    const wrapper = await mountChat()
    expect(wrapper.text()).toContain('First question')
    expect(wrapper.text()).not.toContain('Archived (')
    expect(wrapper.findAll('button').some((b) => b.attributes('title') === 'Archive')).toBe(true)

    const archiveButton = wrapper.findAll('button').find((b) => b.attributes('title') === 'Archive')
    await archiveButton?.trigger('click')
    await flushPromises()

    expect(calls[0]).toEqual({ method: 'PATCH', url: '/v1/conversations/abc', body: '{"archived":true}' })
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Archived (1)')
    })
    const archivedTrigger = wrapper.findAll('button').find((b) => b.text().includes('Archived (1)'))
    await archivedTrigger?.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('First question')

    const deleteButton = wrapper.findAll('button').find((b) => b.attributes('title') === 'Delete')
    expect(deleteButton).toBeTruthy()
    await deleteButton?.trigger('click')
    await flushPromises()
    expect(calls.some((c) => c.method === 'DELETE' && c.url === '/v1/conversations/abc')).toBe(true)
    wrapper.unmount()
  })

  it('opens the source pane for a book chip and stays on the chat route', async () => {
    stubStorage()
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
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      const path = new URL(target, 'http://local').pathname
      if (path === '/v1/documents/42') {
        return new Response(JSON.stringify(documentJson), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (path.endsWith('/content')) {
        return new Response(JSON.stringify({
          document_id: 42,
          section: ['Part I'],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: 'https://example.com/river',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/chat')) {
        return sse([
          { event: 'token', data: '{"text":"See [1]."}' },
          {
            event: 'citation',
            data: JSON.stringify({
              n: 1,
              quote: 'quoted span',
              title: 'River Notes',
              source: 'pg-1',
              kind: 'book',
              document_id: 42,
              chunk_id: 9,
              locator: { section_path: ['Part I'], char_start: 6, char_end: 10 },
              deep_link: 'https://example.com/original',
            }),
          },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.findAll('button').some((button) => button.text() === '[1]')).toBe(true)
    })
    const chip = wrapper.findAll('button').find((button) => button.text() === '[1]')
    await chip?.trigger('click')
    await flushPromises()
    // The chip opens the detail popover, not the reading panel. Nothing has
    // navigated and no passage is highlighted yet.
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)
    // The popover offers "Show in context", and only that opens the panel.
    const expand = document.body.querySelector('[aria-label="Show in context"]')
    expect(expand).not.toBeNull()
      ; (expand as HTMLElement).click()
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.get('mark').text()).toBe('beta')
    const source = wrapper.get('aside[aria-label="Source"]')
    expect(source.classes()).toContain('fixed')
    expect(source.classes()).toContain('lg:static')
    // There is no Close button: the rail's toggle closes the pane, and it is
    // the only control, so it cannot disappear with the pane.
    expect(wrapper.findAll('button').some((button) => button.text() === 'Close')).toBe(false)
    await wrapper.get('[aria-label="Hide source panel"]').trigger('click')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('collapses and restores the conversations panel from its always-visible toggle', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      return listResponse()
    }))
    const wrapper = await mountChat()

    const show = wrapper.get('[aria-label="Hide conversations"]')
    await show.trigger('click')
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(false)
    // The way back is still on screen.
    const hide = wrapper.get('[aria-label="Show conversations"]')
    await hide.trigger('click')
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(true)

    wrapper.unmount()
  })

  it('keeps a source-panel toggle visible even with no passage open', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      return listResponse()
    }))
    const wrapper = await mountChat()

    // Nothing to show yet, so the control is present but disabled — a visible
    // affordance rather than a button that appears from nowhere.
    const toggle = wrapper.get('[aria-label="Show source panel"]')
    expect(toggle.attributes('disabled')).toBeDefined()

    wrapper.unmount()
  })

  it('hides the source panel without discarding the passage, then restores it', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.includes('/v1/documents/42/content')) {
        return new Response(JSON.stringify({
          document_id: 42, section: ['Part I'], offset: 0,
          text: 'alpha beta gamma', truncated: false, deep_link: 'https://example.com/original',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/documents/42')) {
        return new Response(JSON.stringify({
          id: 42, title: 'River Notes', kind: 'book', authors: ['A. Example'],
          source: { id: 'pg-1', name: 'Public Domain Shelf' },
          published_at: '1912-01-01T00:00:00Z', language: 'en',
          canonical_url: 'https://example.com/river', media_url: '',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/chat')) {
        return sse([
          { event: 'status', data: '{"phase":"writing"}' },
          { event: 'token', data: '{"text":"See [1]."}' },
          {
            event: 'citation',
            data: JSON.stringify({
              n: 1, quote: 'beta', title: 'River Notes', source_name: 'Public Domain Shelf',
              kind: 'book', document_id: 42, chunk_id: 9,
              locator: { section_path: ['Part I'], char_start: 6, char_end: 10 },
              deep_link: 'https://example.com/original',
            }),
          },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.findAll('button').some((button) => button.text() === '[1]')).toBe(true)
    })
    const chip = wrapper.findAll('button').find((button) => button.text() === '[1]')
    await chip?.trigger('click')
    await flushPromises()
    const expand = document.body.querySelector('[aria-label="Show in context"]')
      ; (expand as HTMLElement).click()
    await flushPromises()
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(true)

    await wrapper.get('[aria-label="Hide source panel"]').trigger('click')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)

    await wrapper.get('[aria-label="Show source panel"]').trigger('click')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(true)

    wrapper.unmount()
  })

  it('opens the source pane for a podcast chip and stays on the chat route', async () => {
    stubStorage()
    const documentJson = {
      id: 42,
      title: 'River Notes',
      kind: 'podcast_episode',
      authors: [],
      source: { id: 'pg-1', name: 'Public Domain Shelf' },
      published_at: '1912-01-01T00:00:00Z',
      language: 'en',
      canonical_url: 'https://example.com/river',
      media_url: 'https://cdn.example.com/ep.mp3',
    }
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      const path = new URL(target, 'http://local').pathname
      if (path === '/v1/documents/42') {
        return new Response(JSON.stringify(documentJson), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (path.endsWith('/content')) {
        return new Response(JSON.stringify({
          document_id: 42,
          section: ['Part I'],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: '',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/chat')) {
        return sse([
          { event: 'token', data: '{"text":"See [1]."}' },
          {
            event: 'citation',
            data: JSON.stringify({
              n: 1,
              quote: 'quoted span',
              title: 'River Notes',
              source: 'pg-1',
              kind: 'podcast_episode',
              document_id: 42,
              chunk_id: 9,
              locator: { section_path: ['Part I'], char_start: 6, char_end: 10, start_ms: 12000 },
              deep_link: 'https://cdn.example.com/ep.mp3#t=12',
            }),
          },
          { event: 'done', data: '{}' },
        ])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.findAll('button').some((button) => button.text() === '[1]')).toBe(true)
    })
    const chip = wrapper.findAll('button').find((button) => button.text() === '[1]')
    await chip?.trigger('click')
    await flushPromises()
    // The chip opens the detail popover, not the reading panel.
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.find('aside[aria-label="Source"]').exists()).toBe(false)
    const expand = document.body.querySelector('[aria-label="Show in context"]')
    expect(expand).not.toBeNull()
      ; (expand as HTMLElement).click()
    await flushPromises()
    // A timed passage opens the reader with its player, still on the chat route.
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.get('audio').attributes('src')).toBe('https://cdn.example.com/ep.mp3')
    expect(wrapper.findAll('button').some((button) => button.text() === 'Play from here')).toBe(true)
    wrapper.unmount()
  })

  it('shows the phase until the answer has text and hides warning text', async () => {
    stubStorage()
    let send: ((event: string, data: unknown) => void) | undefined
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (String(url).startsWith('/v1/chat')) {
        const body = new ReadableStream({
          start(controller) {
            send = (event, data) => {
              controller.enqueue(new TextEncoder().encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
            }
          },
        })
        return new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Waiting')
    })
    send!('status', { phase: 'searching' })
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Searching')
    })
    send!('status', { phase: 'reading' })
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Reading')
    })
    send!('status', { phase: 'writing' })
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Writing')
    })
    send!('warning', { message: 'provider_fallback_hidden' })
    send!('error', { message: 'answer_failed_hidden' })
    send!('token', { text: 'Kept' })
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Kept')
    })
    expect(wrapper.text()).not.toContain('Writing')
    expect(wrapper.text()).not.toContain('provider_fallback_hidden')
    expect(wrapper.text()).not.toContain('answer_failed_hidden')
    wrapper.unmount()
  })

  it('alerts when the conversation list fails', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url).startsWith('/v1/facets')) {
        return facetsResponse()
      }
      return new Response(JSON.stringify({ error: 'unavailable', message: 'list down' }), {
        status: 500,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const wrapper = await mountChat()
    expect(wrapper.get('[role="alert"]').text()).toContain('list down')
    wrapper.unmount()
  })

  it('loads a listed thread and alerts when that load fails', async () => {
    stubStorage()
    const urls: string[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      urls.push(target)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.includes('/v1/conversations/abc')) {
        return new Response(JSON.stringify({ error: 'not_found', message: 'missing thread' }), {
          status: 404,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const aside = wrapper.get('aside[aria-label="Conversations"]')
    const item = aside.findAll('button').find((button) => button.text() !== 'New chat')
    expect(item).toBeTruthy()
    await item?.trigger('click')
    await flushPromises()
    expect(urls.some((url) => url.includes('/v1/conversations/abc'))).toBe(true)
    expect(wrapper.get('[role="alert"]').text()).toContain('missing thread')
    expect(router.currentRoute.value.query.conversation_id).toBe('abc')
    wrapper.unmount()
  })

  it('does not load a thread while an answer is streaming', async () => {
    stubStorage()
    const urls: string[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      urls.push(target)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/chat')) {
        return new Response(new ReadableStream({
          start(controller) {
            controller.enqueue(new TextEncoder().encode('event: token\ndata: {"text":"Part"}\n\n'))
          },
        }), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
    await area.setValue('hello corpus')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Part')
    })
    const aside = wrapper.get('aside[aria-label="Conversations"]')
    const item = aside.findAll('button').find((button) => button.text() !== 'New chat')
    await item?.trigger('click')
    await flushPromises()
    expect(urls.some((url) => url.includes('/v1/conversations/abc'))).toBe(false)
    expect(wrapper.text()).toContain('Part')
    wrapper.unmount()
  })

  it('renders a source opened through the shared pane and stays on chat', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      const path = new URL(target, 'http://local').pathname
      if (path === '/v1/documents/42') {
        return new Response(JSON.stringify({
          id: 42,
          title: 'River Notes',
          kind: 'book',
          authors: [],
          source: { id: 'pg-1', name: 'Public Domain Shelf' },
          published_at: '1912-01-01T00:00:00Z',
          language: 'en',
          canonical_url: 'https://example.com/river',
          media_url: '',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (path.endsWith('/content')) {
        return new Response(JSON.stringify({
          document_id: 42,
          section: [],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: 'https://example.com/river',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      return listResponse()
    }))
    useSourcePane().open('/read/42?char_start=6&char_end=10')
    const wrapper = await mountChat()
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.get('mark').text()).toBe('beta')
    wrapper.unmount()
  })

  // Research mode: a plan arrives as a turn in this thread, and the job's
  // progress must be visible while it runs. The three bugs these cover were all
  // invisible to the earlier suite — it only ever asserted the plan's text.
  describe('research mode', () => {
    const planPayload = {
      job_id: 'job-1',
      question: 'One argument or two mechanisms?',
      state: 'awaiting_review',
      version: 'v1',
      method: 'literature-review',
      sub_questions: [
        { id: 'sq1', text: 'How was the colonial economy structured?', rationale: 'Finds the passage on restructuring.' },
        { id: 'sq2', text: 'What did independence change?', rationale: 'Locates what independence did to it.' },
      ],
      concepts: [{ term: 'colonial extraction', kind: 'concept' }],
      relations: [],
    }

    function researchThread(payload: unknown, state = 'awaiting_review') {
      return new Response(JSON.stringify({
        id: 'c1',
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-02T00:00:00Z',
        messages: [
          { id: 'm0', role: 'user', content: payload ? 'One argument or two mechanisms?' : 'hello', created_at: '2026-01-01T00:00:00Z' },
          {
            id: 'm1',
            role: 'assistant',
            content: '',
            kind: 'research_plan',
            payload,
            created_at: '2026-01-01T00:00:01Z',
            state,
          },
        ],
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }

    it('keeps the question visible and shows the plan as the job runs', async () => {
      stubStorage()
      let released: (() => void) | undefined
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          // Hold the stream open, the way a real job does while it works.
          const stream = new ReadableStream({
            start(controller) {
              released = () => {
                controller.enqueue(new TextEncoder().encode(
                  'event: status\ndata: {"state":"harvesting"}\n\n',
                ))
              }
            },
          })
          return new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread(planPayload)
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      const researchMode = wrapper.findAll('button').find((b) => b.text() === 'Research')
      await researchMode?.trigger('click')
      const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
      await area.setValue(planPayload.question)
      await wrapper.get('form').trigger('submit')

      // The question is in the thread after the reload. It reached the server
      // as the user's turn rather than being a bubble the reload wiped.
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('How was the colonial economy structured?')
      })
      expect(wrapper.text()).toContain(planPayload.question)
      expect(wrapper.text()).not.toContain('Searches')

      // Progress is on screen, not just a static plan card.
      released?.()
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-status"]').text()).toContain('Reading the corpus')
      })
      wrapper.unmount()
    })

    it('edits the plan from the card instead of doing nothing', async () => {
      stubStorage()
      const instructions: string[] = []
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target.includes('/v1/research/job-1/edit')) {
          instructions.push(JSON.parse(String(init?.body)).instruction)
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
            change: 'I replaced 1 question',
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread(planPayload)
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
      await change?.trigger('click')
      await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter.')
      await wrapper.get('[data-testid="research-plan"] form').trigger('submit')
      await vi.waitFor(() => {
        expect(instructions).toEqual(['Ask about the chapter.'])
      })
      wrapper.unmount()
    })

    // The bug a reader hit: the question vanished and nothing happened. A
    // refusal wrote no turn, so the error had nowhere to render and the composer
    // had already cleared itself.
    it('shows why a refused question was not accepted, and gives it back', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target === '/v1/research') {
          return new Response(JSON.stringify({
            code: 'limit_reached',
            message: 'daily research limit reached',
            resets_at: '2026-12-06T00:00:00Z',
          }), { status: 429, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await wrapper.findAll('button').find((b) => b.text() === 'Research')?.trigger('click')
      const question = 'What does Rodney argue about extraction?'
      const area = wrapper.get('textarea[placeholder="What would you like to know?"]')
      await area.setValue(question)
      await wrapper.get('form').trigger('submit')

      // The reason is on screen, not swallowed.
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-error"]').text()).toContain('daily research limit')
      })
      // The reader's words are back in the composer, so retrying is one keypress.
      await vi.waitFor(() => {
        expect((wrapper.get('textarea[placeholder="What would you like to know?"]').element as HTMLTextAreaElement).value).toBe(question)
      })
      wrapper.unmount()
    })
  })
})
