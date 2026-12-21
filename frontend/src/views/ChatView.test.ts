// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useSourcePane } from '@/composables/useSourcePane'
import { setToken } from '@/lib/api'
import { resetSession } from '@/lib/session'
import { signIn } from '@/lib/session.fake'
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
  counts: { documents: 1, journalism: 0 },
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
  // Attached to the body because the panels portal their dialogs there, and a
  // detached tree leaves those queries empty.
  const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

describe('ChatView', () => {
  afterEach(() => {
    useSourcePane().close()
    resetSession()
    vi.unstubAllGlobals()
  })

  it('stages a chosen example without asking it, then sends it on Start', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'literature-review': [{ question: 'What subjects are in the corpus?' }],
            'compare-sources': [{ question: 'Which account leaves out the years?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' },
            {
              name: 'compare-sources',
              description: 'Set sources beside each other.',
              works_mode: 'filter',
              requirement: 'Compare sources needs at least two works to compare.',
            },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)))
        return new Response(JSON.stringify({
          id: 'job-1', question: 'What subjects are in the corpus?', state: 'planning',
          method: 'literature-review', conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) {
        return sse([])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.text()).toContain('New chat')
    expect(wrapper.text()).toContain('Start a new research session')

    const badge = () => wrapper.get('[data-testid="scope-panel-method-label"]').text()
    expect(badge()).toBe('Literature Review')

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    expect(badge(), 'choosing a segment sets the setup method when no draft exists').toBe('Compare Sources')

    await wrapper.get('[data-testid="example-method-literature-review"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()

    const suggestion = wrapper.findAll('[data-testid="suggestion-bubble"]')
      .find((b) => b.find('span').text() === 'Which account leaves out the years?')
    expect(suggestion).toBeTruthy()
    await suggestion!.trigger('click')
    await flushPromises()
    expect(badge(), 'choosing a question sets the method it was written for').toBe('Compare Sources')
    expect(bodies, 'a staged example must not reach the server').toHaveLength(0)
    expect((wrapper.get('textarea[name="message"]').element as HTMLTextAreaElement).value)
      .toBe('Which account leaves out the years?')
    await flushPromises()
    expect(wrapper.find('[data-testid="start-research"]').classes()).toContain('start-pulse')
    expect(document.body.querySelector('[data-testid="staged-tip"]')).toBeNull()

    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()
    expect(bodies[0]).toMatchObject({ question: 'Which account leaves out the years?', method: 'compare-sources' })
    wrapper.unmount()
  })

  it('prompts before switching the method when the draft is dirty', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'literature-review': [{ question: 'What subjects are in the corpus?' }],
            'compare-sources': [{ question: 'Which account leaves out the years?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' },
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const badge = () => wrapper.get('[data-testid="scope-panel-method-label"]').text()

    const suggestion = wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!
    await suggestion.trigger('click')
    await flushPromises()
    const textarea = wrapper.get('[data-testid="new-research-session"] textarea')
    await textarea.setValue('What subjects are in the corpus? edited')
    await flushPromises()

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    expect(badge(), 'dirty draft holds the method until confirmed').toBe('Literature Review')
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="switch-method-confirm"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="switch-method-cancel"]') as HTMLElement).click()
    await flushPromises()
    expect(badge()).toBe('Literature Review')
    expect((wrapper.get('[data-testid="new-research-session"] textarea').element as HTMLTextAreaElement).value)
      .toBe('What subjects are in the corpus? edited')

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="switch-method-confirm"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="switch-method-confirm"]') as HTMLElement).click()
    await flushPromises()
    expect(badge()).toBe('Compare Sources')
    expect((wrapper.get('[data-testid="new-research-session"] textarea').element as HTMLTextAreaElement).value)
      .toBe('')
    wrapper.unmount()
  })

  it('switches the method without prompting after an example populates the composer', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'literature-review': [{ question: 'What subjects are in the corpus?' }],
            'compare-sources': [{ question: 'Which account leaves out the years?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' },
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="scope-panel-method-label"]').text()).toBe('Compare Sources')
    expect(document.querySelector('[data-testid="switch-method-confirm"]')).toBeNull()
    wrapper.unmount()
  })

  it('sends the pre-question setup on a first question', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) {
        return facetsResponse(200, {
          topics: [],
          sources: [],
          kinds: [{ kind: 'book', count: 3 }, { kind: 'article', count: 9 }, { kind: 'other', count: 1 }],
          dates: [],
          counts: { documents: 13, journalism: 4 },
        })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'literature-review',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.' },
            { name: 'compare-sources', description: 'Set sources beside each other.' },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.get('[data-testid="scope-panel-icon"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="scope-panel-method-label"]').text()).toBe('Literature Review')
    expect(wrapper.get('[data-testid="new-research-session"] textarea').attributes('placeholder')).toBe(
      'Describe the research plan you would like to begin: what do you want to learn, research, analyze, retrieve or deconstruct...',
    )
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="new-research-session"] textarea').attributes('disabled')).toBeDefined()

    const book = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    book.click()
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-save"]') as HTMLElement).click()
    await flushPromises()

    expect(wrapper.find('[data-testid="scope-banner"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="start-scope-line"]').text()).toContain('Articles only')
    expect(wrapper.get('[data-testid="new-research-session"] textarea').attributes('disabled')).toBeUndefined()

    await wrapper.get('[data-testid="new-research-session"] textarea').setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const body = bodies[0]
    expect(body).toBeDefined()
    expect(body!.kinds).toEqual(['article'])
    expect(body!.include_journalism).toBeUndefined()
    wrapper.unmount()
  })

  it('changes the empty-state placeholder with the chosen method', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.' },
            { name: 'simple-retrieval', description: 'Answer directly from the corpus.' },
            { name: 'compare-sources', description: 'Set sources beside each other.' },
            { name: 'build-a-timeline', description: 'Order by period.', needs_range: true },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    const placeholder = () => wrapper.get('[data-testid="new-research-session"] textarea').attributes('placeholder')
    expect(placeholder()).toContain('Describe the research plan')

    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    const pick = async (method: string) => {
      ;(document.querySelector(`[data-testid="method-choice-${method}"]`) as HTMLElement).click()
      await flushPromises()
      ;(document.querySelector('[data-testid="scope-save"]') as HTMLElement).click()
      await flushPromises()
    }
    await pick('simple-retrieval')
    expect(placeholder()).toBe('What question do you want answered from the corpus?')
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    await pick('compare-sources')
    expect(placeholder()).toBe('What claim or question do you want to compare across sources?')
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    await pick('build-a-timeline')
    expect(placeholder()).toBe('How did a concept, idea or practice change over time?')
    wrapper.unmount()
  })

  it('sends the works the reader chose as focus works on a first question', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/sources')) {
        return new Response(JSON.stringify({
          sources: [{ id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'literature-review',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-choose-works"]') as HTMLElement).click()
    await flushPromises()

    const search = document.querySelector('[data-testid="works-dialog-search"]') as HTMLInputElement
    search.value = 'underdeveloped'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="works-dialog-search-button"]') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="works-dialog-result"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="works-dialog-result"]') as HTMLElement).click()
    await flushPromises()
    ;(document.querySelector('[data-testid="works-dialog-done"]') as HTMLElement).click()
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-save"]') as HTMLElement).click()
    await flushPromises()

    expect(wrapper.get('[data-testid="start-scope-line"]').text()).toContain('1 work')

    await wrapper.get('[data-testid="new-research-session"] textarea').setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const body = bodies[0]
    expect(body).toBeDefined()
    expect(body!.focus_works).toEqual(['How Europe Underdeveloped Africa'])
    expect(body!.focus_only).toBeUndefined()
    wrapper.unmount()
  })

  it('confines the search when the reader chose only those works', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/sources')) {
        return new Response(JSON.stringify({
          sources: [{ id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'literature-review',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-choose-works"]') as HTMLElement).click()
    await flushPromises()

    const search = document.querySelector('[data-testid="works-dialog-search"]') as HTMLInputElement
    search.value = 'underdeveloped'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="works-dialog-search-button"]') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="works-dialog-result"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="works-dialog-result"]') as HTMLElement).click()
    await flushPromises()
    ;(document.querySelector('[data-testid="works-dialog-done"]') as HTMLElement).click()
    await flushPromises()

    const only = document.querySelector('[data-testid="scope-focus-only"]') as HTMLElement
    expect(only).not.toBeNull()
    only.click()
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-save"]') as HTMLElement).click()
    await flushPromises()

    expect(wrapper.get('[data-testid="start-scope-line"]').text()).toContain('1 work only')

    await wrapper.get('[data-testid="new-research-session"] textarea').setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const body = bodies[0]
    expect(body).toBeDefined()
    expect(body!.focus_works).toEqual(['How Europe Underdeveloped Africa'])
    expect(body!.focus_only).toBe(true)
    wrapper.unmount()
  })

  it('confines the search when the method declares its works as a filter', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/sources')) {
        return new Response(JSON.stringify({
          sources: [
            { id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 },
            { id: 8, title: 'Class Struggles in Tanzania', kind: 'book', year: 1975 },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey.', works_mode: 'add' },
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'compare-sources',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="method-choice-compare-sources"]') as HTMLElement).click()
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-choose-works"]') as HTMLElement).click()
    await flushPromises()

    const search = document.querySelector('[data-testid="works-dialog-search"]') as HTMLInputElement
    search.value = 'underdeveloped'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="works-dialog-search-button"]') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="works-dialog-result"]')).not.toBeNull()
    })
    for (let i = 0; i < 2; i++) {
      const next = document.querySelector('[data-testid="works-dialog-result"]') as HTMLElement | null
      expect(next).not.toBeNull()
      next!.click()
      await flushPromises()
    }
    ;(document.querySelector('[data-testid="works-dialog-done"]') as HTMLElement).click()
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-save"]') as HTMLElement).click()
    await flushPromises()

    await wrapper.get('[data-testid="new-research-session"] textarea').setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const body = bodies[0]
    expect(body).toBeDefined()
    expect(body!.method).toBe('compare-sources')
    expect(body!.focus_works).toEqual(['How Europe Underdeveloped Africa', 'Class Struggles in Tanzania'])
    expect(body!.focus_only).toBe(true)
    wrapper.unmount()
  })

  it('refuses a comparison with fewer than two works at the composer, and says why there', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            {
              name: 'compare-sources',
              description: 'Set sources beside each other.',
              works_mode: 'filter',
              requirement: 'Compare sources needs at least two works to compare.',
            },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'compare-sources',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()

    const textarea = wrapper.get('[data-testid="new-research-session"] textarea')
    expect(wrapper.get('[data-testid="start-requirement"]').text()).toContain('at least two works')

    await textarea.setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(bodies, 'the question must not reach the server without its works').toHaveLength(0)
    wrapper.unmount()
  })

  it('adopts the period a timeline example states in its own words', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'build-a-timeline': [
              { question: 'How did Cuba\'s foreign policy in Africa change between 1960 and 1991, and what ended that engagement?' },
            ],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'build-a-timeline', description: 'Order by period.', needs_range: true }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'build-a-timeline',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()

    await wrapper.get('[data-testid="example-method-build-a-timeline"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()
    const after = new Date(String(bodies[0]!.published_after))
    const before = new Date(String(bodies[0]!.published_before))
    expect(after.getFullYear(), 'the period began where the question said').toBe(1960)
    expect(before.getFullYear()).toBe(1991)
    expect(bodies[0]!.range_stated).toBe(true)
    wrapper.unmount()
  })

  it('adopts a period a timeline example leaves open at one end', async () => {
    const cases = [
      { question: 'How has the movement\'s strategy shifted since 1989?', from: 1989, to: new Date().getFullYear() },
      { question: 'How did the practice change up to 1979?', from: 1700, to: 1979 },
    ]
    for (const tt of cases) {
      stubStorage()
      const bodies: Record<string, unknown>[] = []
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.startsWith('/v1/research/suggestions')) {
          return new Response(JSON.stringify({
            pools: { 'build-a-timeline': [{ question: tt.question }] },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.startsWith('/v1/research/methods')) {
          return new Response(JSON.stringify({
            methods: [{ name: 'build-a-timeline', description: 'Order by period.', needs_range: true }],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
          return new Response(JSON.stringify({
            id: 'job-1', question: 'q', state: 'planning', method: 'build-a-timeline',
            conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) return sse([])
        return listResponse()
      }))
      const wrapper = await mountChat()
      await wrapper.get('[data-testid="example-method-build-a-timeline"]').trigger('click')
      await flushPromises()
      await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="start-research"]').trigger('click')
      await flushPromises()
      expect(new Date(String(bodies[0]!.published_after)).getFullYear(), tt.question).toBe(tt.from)
      expect(new Date(String(bodies[0]!.published_before)).getFullYear(), tt.question).toBe(tt.to)
      wrapper.unmount()
    }
  })

  it('drops a comparison\'s works when a timeline example is chosen after it', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'compare-sources': [{ question: 'Which account leaves out the years?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
            'build-a-timeline': [{ question: 'How did the idea change between 1912 and 1921?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
            { name: 'build-a-timeline', description: 'Order by period.', needs_range: true },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'build-a-timeline',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="example-method-build-a-timeline"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()
    expect(bodies[0]!.method).toBe('build-a-timeline')
    expect(bodies[0]!.focus_works, 'a timeline must not inherit a comparison\'s works').toBeUndefined()
    expect(bodies[0]!.focus_only).toBeUndefined()
    wrapper.unmount()
  })

  it('drops a timeline\'s period when a comparison example is chosen after it', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        return new Response(JSON.stringify({
          pools: {
            'compare-sources': [{ question: 'Which account leaves out the years?', works: [{ title: 'A Work', authors: ['A Author'], year: 1900, kind: 'book' }, { title: 'B Work', authors: ['B Author'], year: 1901, kind: 'book' }] }],
            'build-a-timeline': [{ question: 'How did the idea change between 1912 and 1921?' }],
          },
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
            { name: 'build-a-timeline', description: 'Order by period.', needs_range: true },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'compare-sources',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    const summary = () => wrapper.get('[data-testid="start-scope-line"]').text()

    await wrapper.get('[data-testid="example-method-build-a-timeline"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()
    expect(summary()).toContain('1912–1921')

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()
    expect(summary(), 'a comparison has no date control, so a stale period is invisible').not.toContain('1912')

    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()
    expect(bodies[0]!.method).toBe('compare-sources')
    expect(bodies[0]!.published_after, 'the period a timeline example adopted must not survive').toBeFalsy()
    expect(bodies[0]!.published_before).toBeFalsy()
    wrapper.unmount()
  })

  it('offers a right-aligned Start research button with the enter mark', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    const start = wrapper.get('[data-testid="start-research"]')
    expect(start.attributes('type')).toBe('submit')
    expect(start.text()).toContain('Start research')
    expect(start.classes()).toContain('rounded-md')
    expect(start.classes()).not.toContain('rounded-full')
    expect(start.classes()).toContain('bg-start')
    expect(start.classes()).not.toContain('font-display')
    expect(start.find('svg').exists()).toBe(true)
    const stripe = start.element.parentElement!.parentElement!
    expect(stripe.className).toContain('justify-end')
    expect(stripe.className).toContain('border-t')
    expect(stripe.className).toContain('bg-muted')
    const grip = wrapper.get('[data-testid="composer-grip"]')
    expect(grip.element.parentElement?.className ?? '').toContain('bottom-full')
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
    expect(document.querySelector('[data-testid="chat-delete-confirm"]')).not.toBeNull()
    ;(document.querySelector('[data-testid="chat-delete-confirm"]') as HTMLElement).click()
    await flushPromises()
    expect(calls.some((c) => c.method === 'DELETE' && c.url === '/v1/conversations/abc')).toBe(true)
    wrapper.unmount()
  })

  it('asks before deleting an active chat and keeps it when cancelled', async () => {
    stubStorage()
    const calls: { method: string; url: string }[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      const method = init?.method ?? 'GET'
      if (target.startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (target.startsWith('/v1/facets')) {
        return facetsResponse()
      }
      if (target.startsWith('/v1/conversations') && method === 'DELETE') {
        calls.push({ method, url: target })
        return new Response(null, { status: 204 })
      }
      return new Response(JSON.stringify({
        conversations: [
          { id: 'abc', title: 'Active chat', created_at: '2026-01-01T00:00:00Z', updated_at: new Date().toISOString(), archived: false },
        ],
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }))

    const wrapper = await mountChat()
    const deleteButton = wrapper.findAll('button').find((b) => b.attributes('title') === 'Delete')
    expect(deleteButton).toBeTruthy()
    await deleteButton?.trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('Delete Active chat?')
    expect(calls).toHaveLength(0)

    ;(document.querySelector('[data-testid="chat-delete-cancel"]') as HTMLElement).click()
    await flushPromises()
    expect(calls).toHaveLength(0)
    expect(wrapper.text()).toContain('Active chat')

    await deleteButton?.trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="chat-delete-confirm"]') as HTMLElement).click()
    await flushPromises()
    expect(calls.some((c) => c.method === 'DELETE' && c.url === '/v1/conversations/abc')).toBe(true)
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
    const hide = wrapper.get('[aria-label="Show conversations"]')
    await hide.trigger('click')
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(true)

    wrapper.unmount()
  })

  it('writes the conversations panel state to storage as it changes', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()

    await wrapper.get('[aria-label="Hide conversations"]').trigger('click')
    await flushPromises()
    expect(localStorage.getItem('tributary.panel.left_collapsed')).toBe('true')

    await wrapper.get('[aria-label="Show conversations"]').trigger('click')
    await flushPromises()
    expect(localStorage.getItem('tributary.panel.left_collapsed')).toBe('false')

    wrapper.unmount()
  })

  it('opens with the conversations panel as the last visit left it', async () => {
    stubStorage()
    localStorage.setItem('tributary.panel.left_collapsed', 'true')
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()

    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(false)
    expect(wrapper.get('[aria-label="Show conversations"]').attributes('aria-expanded')).toBe('false')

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

    const toggle = wrapper.get('[data-testid="source-toggle"]')
    expect(toggle.attributes('disabled')).toBeUndefined()
    expect(wrapper.get('[data-testid="reader-tab-read"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="reader-tabpanel-browse"]').exists()).toBe(true)
    await toggle.trigger('click')
    expect(wrapper.get('[data-testid="source-toggle"]').attributes('disabled')).toBeUndefined()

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
    const alert = wrapper.get('[role="alert"]').text()
    expect(alert).toContain('The server could not finish that request.')
    expect(alert).not.toContain('list down')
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
    const alert = wrapper.get('[role="alert"]').text()
    expect(alert).toContain('Reload the thread')
    expect(alert).not.toContain('missing thread')
    expect(router.currentRoute.value.query.conversation_id).toBe('abc')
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

  it('opens the usage modal from the right capsule', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url) === '/v1/usage/me') {
        return new Response(JSON.stringify({
          daily_quick_limit: 5,
          daily_quick_used: 2,
          daily_research_limit: 3,
          daily_research_used: 1,
          research_plans_today: 1,
          research_plans_all_time: 4,
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="usage-open"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="usage-modal"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('renders floating capsules with no side rails', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.find('[data-testid="app-chrome-left"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="app-chrome-right"]').exists()).toBe(true)
    expect(wrapper.findAll('.w-9')).toHaveLength(0)
    expect(wrapper.get('[data-testid="app-chrome-left"]').classes()).toContain('fixed')
    expect(wrapper.get('[data-testid="app-chrome-left"]').classes()).toContain('z-40')
    expect(wrapper.get('[data-testid="app-chrome-left"]').classes()).toContain('bg-background')
    expect(wrapper.get('[data-testid="app-chrome-right"]').classes()).toContain('fixed')
    expect(wrapper.get('[data-testid="app-chrome-right"]').classes()).toContain('z-40')
    expect(wrapper.get('[data-testid="app-chrome-right"]').classes()).toContain('bg-background')
    expect(wrapper.get('[data-testid="new-chat-capsule"]').attributes('aria-label')).toBe('New chat')
    wrapper.unmount()
  })

  it('collapses the left capsule to an icon-only brand mark and expands it again', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.find('[data-testid="brand-wide"]').exists()).toBe(true)
    await wrapper.get('[data-testid="sidebar-toggle"]').trigger('click')
    expect(wrapper.find('[data-testid="brand-wide"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="brand-icon"]').exists()).toBe(true)
    await wrapper.get('[data-testid="brand-icon"]').trigger('click')
    expect(wrapper.find('[data-testid="brand-wide"]').exists()).toBe(true)
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('starts a fresh conversation from the capsule New chat button', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="new-chat-capsule"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/')
    expect(wrapper.find('[data-testid="new-chat-capsule"]').attributes('aria-label')).toBe('New chat')
    wrapper.unmount()
  })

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

    function failedThread() {
      return new Response(JSON.stringify({
        id: 'c1',
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-02T00:00:00Z',
        messages: [
          { id: 'm0', role: 'user', content: planPayload.question, created_at: '2026-01-01T00:00:00Z' },
          {
            id: 'm1',
            role: 'assistant',
            content: '',
            kind: 'research_plan',
            payload: planPayload,
            created_at: '2026-01-01T00:00:01Z',
          },
          {
            id: 'm2',
            role: 'assistant',
            content: 'The report could not be written: the model reply was cut short.',
            kind: 'research_progress',
            payload: { job_id: 'job-1', failed: true },
            created_at: '2026-01-01T00:00:02Z',
          },
        ],
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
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
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(planPayload.question)
      await wrapper.get('form').trigger('submit')

      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('How was the colonial economy structured?')
      })
      expect(wrapper.text()).toContain(planPayload.question)
      expect(wrapper.text()).not.toContain('Searches')
      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.html()).toContain('text-balance')
      expect(question.text()).toContain('Literature Review')
      const transcript = wrapper.get('[role="log"]')
      expect(transcript.element.contains(question.element)).toBe(false)
      expect(wrapper.find('[data-testid="research-status"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-plan-modify-toggle"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="scope-panel-toggle"]').exists()).toBe(false)

      released?.()
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-status"]').text()).toContain('Reading the corpus')
      })
      const submit = wrapper.get('[data-testid="composer-dock"] button[type="submit"]')
      expect(submit.attributes('aria-label')).toBe('Stop')
      expect(
        submit.get('span').classes(),
        'Stop never changes during a run, so it is as wide as its words',
      ).not.toContain('w-[4.75rem]')
      expect(wrapper.find('[data-testid="research-plan-modify-toggle"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="scope-panel-toggle"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('shows the step it is on in the composer row, which the page already reserves', async () => {
      stubStorage()
      let narrate: (() => void) | undefined
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          const stream = new ReadableStream({
            start(controller) {
              narrate = () => controller.enqueue(new TextEncoder().encode(
                'event: progress\ndata: {"phase":"searching","text":"Searching for “land tenure 1867”"}\n\n',
              ))
            },
          })
          return new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(planPayload.question)
      await wrapper.get('form').trigger('submit')
      await vi.waitFor(() => {
        expect(narrate, 'the follow stream must be open before it can narrate').toBeTypeOf('function')
      })

      narrate!()
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="composer-step-narration"]').text())
          .toContain('Searching for')
      })
      const narration = wrapper.get('[data-testid="composer-step-narration"]')
      expect(
        wrapper.get('[data-testid="composer-dock"]').element.contains(narration.element),
        'the step detail sits in the composer, in a row the footer already had',
      ).toBe(true)
      expect(
        narration.attributes('title'),
        'the whole sentence is in the title, so the row stays one line',
      ).toBe('Searching for “land tenure 1867”')
      wrapper.unmount()
    })

    it('stops a running job after confirmation and returns to the modify-plan dock', async () => {
      stubStorage()
      let stopCalled = false
      let approved = false
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/research/job-1/approve') && (init?.method ?? 'GET') === 'POST') {
          approved = true
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/stop') && (init?.method ?? 'GET') === 'POST') {
          stopCalled = true
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return new Response(new ReadableStream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question,
            state: approved && !stopCalled ? 'harvesting' : 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-modify-toggle"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('Reading the corpus')
      })

      await wrapper.get('form').trigger('submit')
      await vi.waitFor(() => {
        expect(document.querySelector('[data-testid="research-cancel-confirm"]')).not.toBeNull()
      })
      ;(document.querySelector('[data-testid="research-cancel-confirm"]') as HTMLElement).click()
      await vi.waitFor(() => {
        expect(stopCalled).toBe(true)
        expect(wrapper.find('[data-testid="research-plan-modify-toggle"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="research-status"]').exists()).toBe(false)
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
            method: 'literature-review', conversation_id: 'c1', plan: {}, plan_revision: 2,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: { version: 'v1', method: 'literature-review', sub_questions: [], concepts: [], relations: [] },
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
      await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter.')
      await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
      await vi.waitFor(() => {
        expect(instructions).toEqual(['Ask about the chapter.'])
      })
      wrapper.unmount()
    })

    it('writes a rewritten sub-question through the plan endpoint', async () => {
      stubStorage()
      const bodies: Record<string, unknown>[] = []
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research/job-1/plan' && (init?.method ?? 'GET') === 'PATCH') {
          bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {}, plan_revision: 2,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: {
              version: 'v1', method: 'literature-review', concepts: [], relations: [],
              sub_questions: planPayload.sub_questions,
            },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-modify-toggle"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="plan-section-questions-trigger"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-subquestion-sq1"]').setValue('How were the mines organised?')
      await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
      await vi.waitFor(() => {
        expect(bodies).toHaveLength(1)
      })
      const sent = (bodies[0]!.plan as { sub_questions: { id: string; text: string }[] }).sub_questions
      expect(sent[0]!.text).toBe('How were the mines organised?')
      expect(sent[1]!.text).toBe('What did independence change?')
      wrapper.unmount()
    })

    it('writes an added question and omits a removed one through the plan endpoint', async () => {
      stubStorage()
      const bodies: Record<string, unknown>[] = []
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research/job-1/plan' && (init?.method ?? 'GET') === 'PATCH') {
          bodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {}, plan_revision: 2,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: {
              version: 'v1', method: 'literature-review', concepts: [], relations: [],
              sub_questions: planPayload.sub_questions,
            },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-modify-toggle"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="plan-section-questions-trigger"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-add-question"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid^="research-plan-subquestion-sq_reader_"]').setValue('Who revised the reading?')
      const remove = wrapper.findAll('[data-testid="research-plan-remove-question"]')
      await remove[0]!.trigger('click')
      await flushPromises()
      const confirmRemove = document.querySelector('[data-testid="research-plan-remove-question-confirm"]') as HTMLElement
      confirmRemove.click()
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
      await vi.waitFor(() => {
        expect(bodies).toHaveLength(1)
      })

      const sent = (bodies[0]!.plan as { sub_questions: { id: string; text: string }[] }).sub_questions
      expect(sent.map((line) => line.id)).toEqual(['sq2', expect.stringContaining('sq_reader_')])
      expect(sent.map((line) => line.text)).toEqual([
        'What did independence change?',
        'Who revised the reading?',
      ])
      wrapper.unmount()
    })

    it('does not offer Start on a job that has already stopped', async () => {      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target.includes('/v1/conversations/c1')) {
          return failedThread()
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })

      expect(wrapper.find('[data-testid="research-plan-failed"]').exists()).toBe(true)
      const start = wrapper.findAll('button').find((b) => b.text() === 'Start research')
      expect(start).toBeUndefined()
      wrapper.unmount()
    })

    it('treats a finished plan as finished when the reader asks a follow-up', async () => {
      stubStorage()
      let editCalls = 0
      let clarifyCalls = 0
      let researchCalls = 0
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.includes('/v1/research/job-1/clarify')) {
          clarifyCalls += 1
          return sse([
            { event: 'meta', data: '{"conversation_id":"c1","message_id":"m3"}' },
            { event: 'token', data: '{"text":"It means the break."}' },
            { event: 'done', data: '{}' },
          ])
        }
        if (target.includes('/edit')) {
          editCalls += 1
          return new Response(JSON.stringify({ error: 'wrong_state' }), { status: 409 })
        }
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          researchCalls += 1
          return new Response(JSON.stringify({
            id: 'job-2', question: 'follow up', state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) {
          return sse([])
        }
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: planPayload.question, created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', content: '', kind: 'research_plan',
                payload: planPayload, created_at: '2026-01-01T00:00:01Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                payload: { job_id: 'job-1', question: planPayload.question, exports: {} },
                created_at: '2026-01-01T00:05:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })

      const clarifyAction = wrapper.find('[data-testid="follow-up-action-clarify"]')
      expect(clarifyAction?.attributes('aria-checked')).toBe('true')

      const area = wrapper.get('textarea[placeholder*="follow-up"]')
      await area.setValue('What does rupture mean here?')
      await wrapper.get('form').trigger('submit')

      await vi.waitFor(() => {
        expect(clarifyCalls).toBe(1)
      })
      expect(editCalls).toBe(0)
      expect(researchCalls).toBe(0)
      wrapper.unmount()
    })

    it('starts a research job when Research further is selected', async () => {
      stubStorage()
      let clarifyCalls = 0
      let researchCalls = 0
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.includes('/clarify')) {
          clarifyCalls += 1
          return sse([{ event: 'done', data: '{}' }])
        }
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          researchCalls += 1
          return new Response(JSON.stringify({
            id: 'job-2', question: 'widen it', state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) {
          return sse([])
        }
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                payload: { job_id: 'job-1', question: 'q', exports: {} },
                created_at: '2026-01-01T00:05:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })

      const further = wrapper.find('[data-testid="follow-up-action-further"]')
      expect(further).toBeTruthy()
      await further?.trigger('click')
      expect(further?.attributes('aria-checked')).toBe('true')

      const area = wrapper.get('textarea[placeholder*="follow-up"]')
      await area.setValue('Widen this to the reception')
      await wrapper.get('form').trigger('submit')

      await vi.waitFor(() => {
        expect(researchCalls).toBe(1)
      })
      expect(clarifyCalls).toBe(0)
      wrapper.unmount()
    })

    it('hides the clarify and research actions after a simple-retrieval report', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), { method: 'simple-retrieval' })
      expect(wrapper.find('[data-testid="follow-up-action-clarify"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="follow-up-action-further"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="follow-up-panel"]').exists()).toBe(false)
      const submit = wrapper.get('[data-testid="composer-dock"] button[type="submit"]')
      expect(submit.attributes('aria-label')).toBe('Retrieval')
      wrapper.unmount()
    })

    it('does not pre-fill the follow-up composer with the question just asked', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method: 'simple-retrieval', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) return sse([])
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm1', role: 'user', content: 'What does the corpus say?', created_at: '2026-01-01T00:01:00Z' },
              {
                id: 'm2', role: 'assistant', content: 'An answer [1].', kind: 'research_report',
                citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
                payload: { job_id: 'job-1', exports: {}, method: 'simple-retrieval' },
                created_at: '2026-01-01T00:02:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))
      const wrapper = await mountChat()
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue('What does the corpus say?')
      await wrapper.get('form').trigger('submit')
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      const followUpBox = wrapper.get('[data-testid="composer-dock"] textarea')
      expect((followUpBox.element as HTMLTextAreaElement).value).toBe('')
      expect(followUpBox.attributes('placeholder')).toContain('answers directly from the corpus')
      wrapper.unmount()
    })

    it('changes the post-report placeholder with the report method', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const placeholder = () => wrapper.get('textarea[placeholder]').attributes('placeholder')
      expect(placeholder()).toBe('Ask a follow-up in this thread — it will plan a new research turn.')
      wrapper.unmount()

      const simple = await mountReportThread(async () => listResponse(), { method: 'simple-retrieval' })
      expect(simple.get('textarea[placeholder]').attributes('placeholder')).toBe(
        'Ask a follow-up — it answers directly from the corpus without a plan.',
      )
      simple.unmount()
    })

    it('rejoins a job that is still running when the thread is reopened', async () => {
      stubStorage()
      let threadReads = 0
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1',
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return sse([
            { event: 'status', data: JSON.stringify({ job_id: 'job-1', state: 'writing' }) },
            { event: 'done', data: JSON.stringify({ job_id: 'job-1', state: 'done' }) },
          ])
        }
        if (target.includes('/v1/conversations/c1')) {
          threadReads += 1
          const withReport = threadReads > 1
          const messages: unknown[] = [
            { id: 'm0', role: 'user', content: planPayload.question, created_at: '2026-01-01T00:00:00Z' },
            {
              id: 'm1', role: 'assistant', content: '', kind: 'research_plan',
              payload: planPayload, created_at: '2026-01-01T00:00:01Z',
            },
          ]
          if (withReport) {
            messages.push({
              id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
              payload: { job_id: 'job-1', question: planPayload.question, exports: {} },
              created_at: '2026-01-01T00:05:00Z',
            })
          }
          return new Response(JSON.stringify({
            id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z', messages,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })

      await vi.waitFor(() => {
        expect(
          (globalThis.fetch as unknown as { mock: { calls: unknown[][] } }).mock.calls.some(
            (call) => String(call[0]).includes('/v1/research/job-1/events'),
          ),
        ).toBe(true)
      })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      wrapper.unmount()
    })

    it('says the thread is continuing once a report is in it', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: planPayload.question, created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', content: '', kind: 'research_plan',
                payload: planPayload, created_at: '2026-01-01T00:00:01Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                payload: { job_id: 'job-1', question: planPayload.question, exports: {} },
                created_at: '2026-01-01T00:00:02Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('textarea[placeholder*="follow-up"]').exists()).toBe(true)
      })
      expect(wrapper.find('[data-testid="new-research-session"] textarea').exists()).toBe(false)
      wrapper.unmount()
    })

    it('carries a review round into the report card, not into a paragraph below it', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: 'q', created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', kind: 'research_progress',
                content: 'The draft is written, and its own review found 9 points it would search again for.',
                payload: { job_id: 'job-1', rounds: 2, gaps: ['gap one', 'gap two', 'gap three'] },
                created_at: '2026-01-01T00:00:01Z',
              },
              {
                id: 'm1b', role: 'assistant', kind: 'research_progress',
                content: 'Two points remain open.',
                payload: { job_id: 'job-1', rounds: 2, unresolved: ['gap one', 'a claim unsupported'] },
                created_at: '2026-01-01T00:00:02Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                payload: { job_id: 'job-1', question: 'q', exports: {}, revision: 2 },
                created_at: '2026-01-01T00:00:03Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      const block = wrapper.get('[data-testid="research-report-revisions"]')
      expect(block.text()).toContain('2 rounds')
      expect(wrapper.find('[data-testid="research-progress"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="research-report-revision"]').text()).toContain('Version 2')
      wrapper.unmount()
    })

    it('keeps a round\'s line when the job never wrote a report', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: 'q', created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', kind: 'research_progress',
                content: 'The draft is written, and its own review found 4 points it would search again for.',
                payload: { job_id: 'job-1', rounds: 1, gaps: ['one gap'] },
                created_at: '2026-01-01T00:00:01Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-progress"]').exists()).toBe(true)
      })
      expect(wrapper.get('[data-testid="research-progress"]').text()).toContain('4 points')
      wrapper.unmount()
    })

    it('keeps a failed job\'s line outside the report card', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: 'q', created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', kind: 'research_progress',
                content: 'The draft is written, and its own review found 4 points it would search again for.',
                payload: { job_id: 'job-1', rounds: 1, gaps: ['one gap'] },
                created_at: '2026-01-01T00:00:01Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                payload: { job_id: 'job-1', question: 'q', exports: {} },
                created_at: '2026-01-01T00:00:02Z',
              },
              {
                id: 'm3', role: 'assistant', kind: 'research_progress',
                content: 'This job stopped before it wrote a report.',
                payload: { job_id: 'job-2', failed: true },
                created_at: '2026-01-01T00:00:03Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report-revisions"]').exists()).toBe(true)
      })
      expect(wrapper.get('[data-testid="research-progress-failed"]').text()).toContain('stopped before')
      wrapper.unmount()
    })

    function reportThread(reports = 1, reportPayload: Record<string, unknown> = {}) {
      const messages: unknown[] = []
      for (let i = 0; i < reports; i++) {
        messages.push({
          id: `m1-${i}`, role: 'user', content: `question ${i + 1}`,
          created_at: '2026-01-01T00:04:00Z',
        })
        messages.push({
          id: `m2-${i}`, role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
          citations: [
            { n: 1, document_id: 42, title: 'A Cited Book', kind: 'book', quote: 'q' },
            { n: 2, document_id: 42, title: 'A Cited Book', kind: 'book', quote: 'q' },
            { n: 3, document_id: 99, title: 'A Cited Article', kind: 'article', quote: 'q' },
          ],
          payload: {
            job_id: `job-${i + 1}`, question: 'q', exports: {}, method: 'literature-review',
            works: [{ title: 'The Focus Work', in_corpus: true }],
            open_questions: ['gap one', 'gap two', 'gap three', 'gap four'],
            ...(i === reports - 1 ? reportPayload : {}),
          },
          created_at: '2026-01-01T00:05:00Z',
        })
      }
      return new Response(JSON.stringify({
        id: 'c1',
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-02T00:00:00Z',
        messages,
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }

    async function mountReportThread(
      fetchImpl: (url: string, init?: RequestInit) => Promise<Response>,
      reportPayload: Record<string, unknown> = {},
      reports = 1,
    ) {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.includes('/v1/conversations/c1')) return reportThread(reports, reportPayload)
        return fetchImpl(target, init)
      }))
      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      return wrapper
    }

    it('drops the composer top rounding when a strip sits above it', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const groups = wrapper.findAll('[data-slot="input-group"]')
      const joined = groups.filter((group) => group.classes().includes('rounded-t-none'))
      expect(joined.length).toBeGreaterThan(0)
      for (const group of joined) {
        expect(group.classes()).toContain('border-t-0')
      }
      wrapper.unmount()
    })

    it('caps what a clarification may take and lets research further take every gap', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const toggle = wrapper.get('[data-testid="follow-up-panel-toggle"]')
      expect(toggle.attributes('aria-expanded')).toBe('false')
      await toggle.trigger('click')
      await flushPromises()
      expect(toggle.attributes('aria-expanded')).toBe('true')

      const adds = () => wrapper.findAll('[data-testid="follow-up-gap-add"]')
      expect(adds()).toHaveLength(4)

      for (let i = 0; i < 4; i++) {
        const next = adds().find((b) => !(b.element as HTMLButtonElement).disabled)
        if (!next) break
        await next.trigger('click')
        await flushPromises()
      }
      expect(wrapper.findAll('[data-testid="follow-up-aim"]')).toHaveLength(3)
      expect(adds()).toHaveLength(1)
      expect((adds()[0]!.element as HTMLButtonElement).disabled).toBe(true)
      expect(wrapper.text()).toContain('up to 3 aims')

      const further = wrapper.find('[data-testid="follow-up-action-further"]')
      await further?.trigger('click')
      await flushPromises()
      expect((adds()[0]!.element as HTMLButtonElement).disabled).toBe(false)
      await adds()[0]!.trigger('click')
      await flushPromises()
      expect(wrapper.findAll('[data-testid="follow-up-aim"]')).toHaveLength(4)
      wrapper.unmount()
    })

    it('sends a comparison as a parameter of the next turn', async () => {
      let posted: Record<string, unknown> | undefined
      const wrapper = await mountReportThread(async (target, init) => {
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = JSON.parse(String(init?.body)) as Record<string, unknown>
          return new Response(JSON.stringify({
            id: 'job-2', question: 'Compare', state: 'planning',
            method: 'compare-sources', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) return sse([])
        return listResponse()
      })

      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      const left = () => wrapper.get('[data-testid="follow-up-compare-left"]')
      const right = () => wrapper.get('[data-testid="follow-up-compare-right"]')
      expect(left().findAll('option').map((o) => o.text())).toEqual([
        'Choose a work…',
        '[1] A Cited Book',
        '[3] A Cited Article',
      ])
      expect(wrapper.find('[data-testid="follow-up-compare-run"]').exists()).toBe(false)

      await left().setValue('42')
      await left().trigger('change')
      await flushPromises()
      expect(right().findAll('option').map((o) => o.text())).toEqual([
        'Choose a work…',
        '[3] A Cited Article',
      ])
      expect(wrapper.find('[data-testid="follow-up-compare-hint"]').exists()).toBe(false)

      await right().setValue('99')
      await right().trigger('change')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-compare-hint"]').text()).toContain('A Cited Book with A Cited Article')
      expect(wrapper.find('[data-testid="follow-up-action-further"]')?.attributes('aria-checked')).toBe('true')
      expect(
        (wrapper.find('[data-testid="follow-up-action-clarify"]')?.element as HTMLButtonElement).disabled,
      ).toBe(true)

      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('Which one explains the collapse?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBeDefined()
      expect(posted!.method).toBe('compare-sources')
      expect(posted!.focus_only).toBe(true)
      expect(posted!.follow_up_of).toBe('job-1')
      expect(posted!.focus_works).toEqual(['A Cited Book', 'A Cited Article'])
      expect(posted!.question).toBe('Which one explains the collapse?')
      wrapper.unmount()
    })

    it('refuses to start a turn with only one work chosen', async () => {
      let posted = false
      const wrapper = await mountReportThread(async (target, init) => {
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = true
          return new Response(JSON.stringify({
            id: 'job-2', question: 'Compare', state: 'planning',
            method: 'compare-sources', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })

      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      const left = wrapper.get('[data-testid="follow-up-compare-left"]')
      await left.setValue('42')
      await left.trigger('change')
      await flushPromises()

      await wrapper.find('[data-testid="follow-up-action-further"]')?.trigger('click')
      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('Compare these')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBe(false)
      expect(document.body.querySelector('[data-testid="toast-message"]')?.textContent ?? '').toContain(
        'Choose a second work',
      )
      wrapper.unmount()
    })

    it('clears the comparison and sends a normal turn', async () => {
      let posted: Record<string, unknown> | undefined
      const wrapper = await mountReportThread(async (target, init) => {
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = JSON.parse(String(init?.body)) as Record<string, unknown>
          return new Response(JSON.stringify({
            id: 'job-2', question: 'x', state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) return sse([])
        return listResponse()
      })

      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      const left = wrapper.get('[data-testid="follow-up-compare-left"]')
      const right = wrapper.get('[data-testid="follow-up-compare-right"]')
      await left.setValue('42')
      await left.trigger('change')
      await right.setValue('99')
      await right.trigger('change')
      await flushPromises()

      await wrapper.get('[data-testid="follow-up-compare-clear"]').trigger('click')
      await flushPromises()
      expect((left.element as HTMLSelectElement).value).toBe('')
      expect((right.element as HTMLSelectElement).value).toBe('')
      expect(wrapper.find('[data-testid="follow-up-compare-hint"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="follow-up-action-further"]')?.attributes('aria-checked')).toBe('true')

      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('And then?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBeDefined()
      expect(posted!.method).toBe('literature-review')
      expect(posted!.focus_only).toBeUndefined()
      expect(posted!.focus_works).toBeUndefined()
      wrapper.unmount()
    })

    it('filters the first compare dropdown by the second pick', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      const left = () => wrapper.get('[data-testid="follow-up-compare-left"]')
      const right = () => wrapper.get('[data-testid="follow-up-compare-right"]')
      await right().setValue('99')
      await right().trigger('change')
      await flushPromises()

      expect(left().findAll('option').map((o) => o.text())).toEqual([
        'Choose a work…',
        '[1] A Cited Book',
      ])
      wrapper.unmount()
    })

    it('counts the works a stored follow-up cites and opens them', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              {
                id: 'm1', role: 'user', content: 'Compare A and B: where do they agree?',
                kind: 'chat', payload: { focus_works: ['A Cited Book', 'A Cited Article'] },
                created_at: '2026-01-01T00:01:00Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'They agree [1].', kind: 'research_report',
                citations: [
                  { n: 1, document_id: 42, title: 'A Cited Book', quote: 'q' },
                  { n: 2, document_id: 99, title: 'A Cited Article', quote: 'q' },
                ],
                payload: { job_id: 'job-1', question: 'Compare A and B', exports: {} },
                created_at: '2026-01-01T00:02:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.findAll('[data-testid="view-sources-button"]').length).toBeGreaterThan(0)
      })
      const button = wrapper.get('[data-testid="view-sources-button"]')
      expect(button.text()).toContain('View all Sources (2)')

      await button.trigger('click')
      await flushPromises()
      const modal = document.body.querySelector('[data-testid="sources-modal"]')
      expect(modal).not.toBeNull()
      expect(modal?.textContent).toContain('A Cited Book')
      expect(modal?.textContent).toContain('A Cited Article')
      wrapper.unmount()
    })

    it('opens the source dialog from the pinned question', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const triggers = wrapper.findAll('[data-testid="view-sources-button"]')
      expect(triggers).toHaveLength(1)
      expect(wrapper.get('[data-testid="research-question"]').find('[data-testid="view-sources-button"]').exists()).toBe(true)

      await triggers[0]!.trigger('click')
      await flushPromises()
      const modal = document.body.querySelector('[data-testid="sources-modal"]')
      expect(modal?.textContent).toContain('A Cited Book')

      document.body.querySelector<HTMLButtonElement>('[data-testid="sources-modal-close"]')?.click()
      await flushPromises()
      expect(document.body.querySelector('[data-testid="sources-modal"]')).toBeNull()
      wrapper.unmount()
    })

    it('puts the continue panel above the prompt where the plan editor sits', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const panel = wrapper.get('[data-testid="follow-up-panel"]')
      const form = wrapper.get('form')
      expect(form.element.contains(panel.element)).toBe(false)
      expect(
        panel.element.compareDocumentPosition(form.element) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy()
      wrapper.unmount()
    })

    it('lets the submit button be as wide as its words except where the label changes', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const submit = wrapper.get('[data-testid="composer-dock"] button[type="submit"]')
      expect(
        submit.classes().join(' '),
        'the button is its content plus padding, not a fixed container',
      ).not.toContain('w-[12.5rem]')
      const label = submit.get('span')
      expect(
        label.classes(),
        'the armed action keeps a pinned slot, so the icon does not slide as the word changes',
      ).toContain('w-[4.75rem]')
      wrapper.unmount()
    })

    it('marks a continued report and says what it continues', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {
        continues: 'This report continues an earlier one on: Where does the mechanism sit?',
      })
      const banner = wrapper.get('[data-testid="research-report-continues"]')
      expect(banner.text()).toContain('continues an earlier one')
      expect(banner.text()).toContain('Where does the mechanism sit?')
      wrapper.unmount()
    })

    it('does not mark a first report as a continuation', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('offers to compile a thread and posts the request', async () => {
      let compiled = false
      const wrapper = await mountReportThread(async (target, init) => {
        if (target.includes('/compile') && (init?.method ?? 'GET') === 'POST') {
          compiled = true
          return new Response(JSON.stringify({ job_id: 'job-1' }), {
            status: 200, headers: { 'Content-Type': 'application/json' },
          })
        }
        return listResponse()
      }, {}, 2)

      const button = wrapper.get('[data-testid="compile-thread"]')
      expect(button.text()).toContain('Compile all 2 reports')
      await button.trigger('click')
      await flushPromises()
      expect(compiled).toBe(true)
      wrapper.unmount()
    })

    it('does not offer to compile a single report', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.find('[data-testid="compile-thread"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('gives the segmented halves one height', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)
      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      const further = wrapper.get('[data-testid="follow-up-action-further"]')
      for (const action of [clarify, further]) {
        expect(action.classes()).toContain('h-full')
        expect(action.classes()).toContain('w-full')
        expect(action.classes()).not.toContain('py-1')
      }
      const group = clarify.element.parentElement!.parentElement!
      expect(group.className).toContain('grid-cols-2')
      expect(group.className).toContain('h-7')
      wrapper.unmount()
    })

    it('fills only the selected half', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      const further = wrapper.get('[data-testid="follow-up-action-further"]')
      expect(clarify.classes()).toContain('bg-primary')
      expect(further.classes()).not.toContain('bg-primary')
      expect(further.classes()).toContain('text-muted-foreground')

      await further.trigger('click')
      expect(further.classes()).toContain('bg-primary')
      expect(clarify.classes()).not.toContain('bg-primary')
      wrapper.unmount()
    })

    it('explains each action in a tooltip', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)

      const open = async (id: string) => {
        await wrapper.get(`[data-testid="${id}-trigger"]`).trigger('pointermove')
        await new Promise((resolve) => setTimeout(resolve, 60))
        await flushPromises()
      }

      await open('follow-up-action-clarify')
      const clarifyTip = document.body.querySelector('[data-testid="follow-up-action-clarify-tip"]')?.textContent ?? ''
      expect(clarifyTip).toContain('Answers from the report')

      await open('follow-up-action-further')
      const furtherTip = document.body.querySelector('[data-testid="follow-up-action-further-tip"]')?.textContent ?? ''
      expect(furtherTip).toContain('no plan review')

      await open('compile-thread')
      const compileTip = document.body.querySelector('[data-testid="compile-thread-tip"]')?.textContent ?? ''
      expect(compileTip).toContain('one shared source list')
      wrapper.unmount()
    })

    it('explains a disabled clarification in its tooltip', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      const left = wrapper.get('[data-testid="follow-up-compare-left"]')
      const right = wrapper.get('[data-testid="follow-up-compare-right"]')
      await left.setValue('42')
      await left.trigger('change')
      await right.setValue('99')
      await right.trigger('change')
      await flushPromises()

      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      expect((clarify.element as HTMLButtonElement).disabled).toBe(true)
      expect(clarify.classes()).toContain('disabled:pointer-events-none')

      await wrapper.get('[data-testid="follow-up-action-clarify-trigger"]').trigger('pointermove')
      await new Promise((resolve) => setTimeout(resolve, 60))
      await flushPromises()
      const tip = document.body.querySelector('[data-testid="follow-up-action-clarify-tip"]')?.textContent ?? ''
      expect(tip).toContain('Clear the pickers')
      wrapper.unmount()
    })

    it('stops offering to compile once the thread is compiled', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm1', role: 'user', content: 'First?', created_at: '2026-01-01T00:01:00Z' },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                citations: [{ n: 1, document_id: 42, title: 'A Cited Book', quote: 'q' }],
                payload: { job_id: 'job-1', exports: {} },
                created_at: '2026-01-01T00:02:00Z',
              },
              { id: 'm3', role: 'user', content: 'And then?', created_at: '2026-01-01T00:03:00Z' },
              {
                id: 'm4', role: 'assistant', content: 'It widened [2].', kind: 'research_report',
                citations: [{ n: 2, document_id: 99, title: 'Another Work', quote: 'q' }],
                payload: { job_id: 'job-2', exports: {} },
                created_at: '2026-01-01T00:04:00Z',
              },
              {
                id: 'm5', role: 'assistant', content: 'compiled', kind: 'research_report',
                payload: { job_id: 'job-2', compiled: true, exports: {} },
                created_at: '2026-01-01T00:05:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.findAll('[data-testid="research-report"]').length).toBe(3)
      })
      expect(wrapper.find('[data-testid="compile-thread"]').exists()).toBe(false)
      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.text()).toContain('First?')
      expect(question.text()).not.toContain('And then?')
      wrapper.unmount()
    })

    it('keeps the original question in the header after a follow-up', async () => {
      stubStorage()
      const original =
        'Where does this corpus locate the mechanism of change — in capital and rivalry between powers, in debt, exchange and monetary dependence or in simple force by a state? Where do the works disagree, and on what evidence?'
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm1', role: 'user', content: original, created_at: '2026-01-01T00:01:00Z' },
              {
                id: 'm2', role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
                citations: [{ n: 1, document_id: 42, title: 'A Cited Book', quote: 'q' }],
                payload: { job_id: 'job-1', exports: {}, method: 'literature-review' },
                created_at: '2026-01-01T00:02:00Z',
              },
              {
                id: 'm3', role: 'user', content: 'Compare the two mechanisms in more depth.',
                created_at: '2026-01-01T00:03:00Z',
              },
              {
                id: 'm4', role: 'assistant', content: 'They differ [2].', kind: 'research_report',
                citations: [{ n: 2, document_id: 99, title: 'Another Work', quote: 'q' }],
                payload: { job_id: 'job-2', exports: {}, method: 'compare-sources' },
                created_at: '2026-01-01T00:04:00Z',
              },
            ],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.findAll('[data-testid="research-report"]').length).toBe(2)
      })

      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.text()).toContain(original)
      expect(question.text()).not.toContain('Compare the two mechanisms')
      expect(wrapper.text()).toContain('Compare the two mechanisms in more depth.')
      wrapper.unmount()
    })

    it('does not spring the transcript when the pinned question changes height', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const transcript = wrapper.findAllComponents({ name: 'StickToBottom' })[0]
      expect(transcript?.props('resize')).toBe('instant')
      wrapper.unmount()
    })

    it('collapses the pinned research question', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const toggle = wrapper.get('[data-testid="research-question-toggle"]')
      expect(toggle.attributes('aria-expanded')).toBe('true')
      await toggle.trigger('click')
      expect(toggle.attributes('aria-expanded')).toBe('false')
      await toggle.trigger('click')
      expect(toggle.attributes('aria-expanded')).toBe('true')
      wrapper.unmount()
    })

    it('offers an only-focus-on-these-works switch', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      const toggle = wrapper.get('[data-testid="follow-up-focus-only"]')
      expect(toggle.attributes('role')).toBe('switch')
      expect(toggle.attributes('aria-checked')).toBe('false')
      await toggle.trigger('click')
      await flushPromises()
      expect(toggle.attributes('aria-checked')).toBe('true')
      wrapper.unmount()
    })

    it('marks the newest turn\'s first message, so the transcript can open at its start', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)

      const heads = wrapper.findAll('[data-turn-head]')
      expect(heads, 'one head: the newest turn, not every turn').toHaveLength(1)
      expect(
        heads[0]!.text(),
        'the first question is drawn above the scroller, so the newest turn is the second',
      ).toContain('question 2')
      expect(wrapper.get('[data-testid="research-question"]').text()).toContain('question 1')
      wrapper.unmount()
    })

    it('marks the answer under the pinned question when a thread holds only one turn', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const heads = wrapper.findAll('[data-turn-head]')
      expect(heads).toHaveLength(1)
      expect(heads[0]!.element.contains(wrapper.get('[data-testid="research-report"]').element)).toBe(true)
      wrapper.unmount()
    })

    it('fades the transcript at whichever edge still has text beyond it', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      expect(wrapper.find('[data-testid="transcript-fade-top"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="transcript-fade-bottom"]').exists()).toBe(false)

      const scroller = wrapper.get('[role="log"] div[style*="overflow"]').element as HTMLElement
      Object.defineProperty(scroller, 'scrollHeight', { value: 4000, configurable: true })
      Object.defineProperty(scroller, 'clientHeight', { value: 1000, configurable: true })
      Object.defineProperty(scroller, 'scrollTop', { value: 1500, configurable: true })
      scroller.dispatchEvent(new Event('scroll'))
      await flushPromises()

      expect(wrapper.find('[data-testid="transcript-fade-top"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="transcript-fade-bottom"]').exists()).toBe(true)

      const question = wrapper.get('[data-testid="research-question"]')
      const fade = wrapper.get('[data-testid="transcript-fade-top"]')
      expect(question.element.contains(fade.element)).toBe(false)
      wrapper.unmount()
    })

    it('labels the scope switch and toggles it from the label', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      const toggle = wrapper.get('[data-testid="follow-up-focus-only"]')
      const label = wrapper.get('label[for="follow-up-focus-only"]')
      expect(label.text()).toContain('Only focus on these works')
      expect(toggle.attributes('aria-label')).toBe('Only focus on these works')

      await label.trigger('click')
      await flushPromises()
      expect(toggle.attributes('aria-checked')).toBe('true')
      wrapper.unmount()
    })

    it('sends the scope switch with research further', async () => {
      let posted: Record<string, unknown> | undefined
      const wrapper = await mountReportThread(async (target, init) => {
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = JSON.parse(String(init?.body)) as Record<string, unknown>
          return new Response(JSON.stringify({
            id: 'job-2', question: 'And then?', state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) return sse([])
        return listResponse()
      })

      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      const toggle = () => wrapper.get('[data-testid="follow-up-focus-only"]')
      await toggle().trigger('click')
      await flushPromises()
      expect(toggle().attributes('aria-checked')).toBe('true')

      await wrapper.find('[data-testid="follow-up-action-further"]')?.trigger('click')
      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('And then?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBeDefined()
      expect(posted!.focus_only).toBe(true)
      wrapper.unmount()
    })

    it('switches to research further when the reader adds a work', async () => {
      const wrapper = await mountReportThread(async (target) => {
        if (target.startsWith('/v1/research/sources')) {
          return new Response(JSON.stringify({
            sources: [{ id: 7, title: 'A Pinned Work', in_corpus: true }],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })

      const clarify = wrapper.find('[data-testid="follow-up-action-clarify"]')
      expect(clarify?.attributes('aria-checked')).toBe('true')

      const picker = wrapper.get('input[placeholder="Add a work to read"]')
      await picker.setValue('Pinned')
      await vi.waitFor(() => {
        expect(wrapper.findAll('button').some((b) => b.text().includes('A Pinned Work'))).toBe(true)
      })
      const add = wrapper.findAll('button').find((b) => b.text().includes('A Pinned Work'))
      await add?.trigger('click')

      const further = wrapper.find('[data-testid="follow-up-action-further"]')
      expect(further?.attributes('aria-checked')).toBe('true')
      wrapper.unmount()
    })

    it('keeps the panel on the report after a failed follow-up', async () => {
      const wrapper = await mountReportThread(async (target) => {
        if (target.includes('/clarify')) {
          return new Response(JSON.stringify({ error: 'answer_failed', message: 'answer failed' }), {
            status: 500, headers: { 'Content-Type': 'application/json' },
          })
        }
        return listResponse()
      })

      const area = wrapper.get('textarea[placeholder*="follow-up"]')
      await area.setValue('What does rupture mean here?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(wrapper.find('[data-testid="follow-up-action-clarify"]').exists()).toBe(true)
      expect((wrapper.get('textarea[placeholder*="follow-up"]').element as HTMLTextAreaElement).value).toContain(
        'rupture',
      )
      wrapper.unmount()
    })

    it('gives the question back when the clarification stream reports an error', async () => {
      const wrapper = await mountReportThread(async (target) => {
        if (target.includes('/clarify')) {
          return sse([{ event: 'error', data: '{"code":"report_not_found","message":"this job has no report yet"}' }])
        }
        return listResponse()
      })

      const question = 'What does rupture mean here?'
      await wrapper.get('textarea[placeholder*="follow-up"]').setValue(question)
      await wrapper.get('form').trigger('submit')

      await vi.waitFor(() => {
        const toast = document.body.querySelector('[data-testid="toast-message"]')
        expect(toast?.textContent ?? '').toContain('report is no longer in the thread')
      })
      await vi.waitFor(() => {
        expect((wrapper.get('textarea[placeholder*="follow-up"]').element as HTMLTextAreaElement).value).toBe(question)
      })
      expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      expect(wrapper.findAll('[data-testid="pending-answer"]')).toHaveLength(0)
      wrapper.unmount()
    })

    it('shows the question and a waiting answer while the clarification streams', async () => {
      let release: (() => void) | undefined
      const held = new Promise<void>((resolve) => {
        release = resolve
      })
      const wrapper = await mountReportThread(async (target) => {
        if (target.includes('/clarify')) {
          await held
          return sse([
            { event: 'meta', data: '{"conversation_id":"c1","message_id":"m9"}' },
            { event: 'token', data: '{"text":"It means the break."}' },
            { event: 'done', data: '{}' },
          ])
        }
        return listResponse()
      })

      const question = 'What does rupture mean here?'
      await wrapper.get('textarea[placeholder*="follow-up"]').setValue(question)
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(wrapper.text()).toContain(question)
      expect(wrapper.find('[data-testid="pending-answer"]').exists()).toBe(true)

      release?.()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="pending-answer"]').exists()).toBe(false)
      })
      wrapper.unmount()
    })

    it('does not offer a new question inside the continue panel', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.findAll('button').some((b) => b.text() === 'Start a new question')).toBe(false)
      expect(wrapper.get('[data-testid="follow-up-panel"]').text()).not.toContain('Start a new question')
      wrapper.unmount()
    })

    it('starts a new question from the sidebar without losing the report thread', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const newChat = wrapper.findAll('button').find((b) => b.text() === 'New chat')
      expect(newChat).toBeTruthy()
      await newChat?.trigger('click')
      await flushPromises()
      expect(router.currentRoute.value.query.conversation_id).toBeUndefined()
      expect(wrapper.text()).toContain('Start a new research session')
      wrapper.unmount()
    })

    it('asks the server about a plan whose thread records no outcome', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) {
          return runtimeResponse()
        }
        if (target.startsWith('/v1/facets')) {
          return facetsResponse()
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'failed',
            method: 'literature-review', conversation_id: 'c1',
            error: 'report json: unexpected end of JSON input',
            error_message: 'The report could not be written: the model reply was cut short.',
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
        expect(wrapper.find('[data-testid="research-plan-failed"]').exists()).toBe(true)
      })
      const start = wrapper.findAll('button').find((b) => b.text() === 'Start research')
      expect(start).toBeUndefined()
      wrapper.unmount()
    })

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
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(question)
      await wrapper.get('form').trigger('submit')

      await vi.waitFor(() => {
        const toast = document.body.querySelector('[data-testid="toast-message"]')
        expect(toast?.textContent ?? '').toContain('usage limit')
        expect(toast?.textContent ?? '').not.toContain('daily research limit')
      })
      expect(document.body.querySelector('[data-testid="toast-detail"]')).toBeNull()
      await vi.waitFor(() => {
        expect((wrapper.get('[data-testid="new-research-session"] textarea').element as HTMLTextAreaElement).value).toBe(question)
      })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-status"]').exists()).toBe(false)
      })
      expect(wrapper.get('[data-testid="new-research-session"] textarea').attributes('disabled')).toBeUndefined()
      wrapper.unmount()
    })
  })
})
