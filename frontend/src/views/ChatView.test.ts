// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useBrowseState } from '@/composables/useBrowseState'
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
    const browse = useBrowseState()
    browse.documents.value = []
    browse.total.value = 0
    browse.page.value = 0
    browse.kind.value = ''
    browse.query.value = ''
    browse.resolvedFocus.value = {}
    browse.relevanceActive.value = false
    browse.userClearedRelevance.value = false
    browse.userEditedQuery.value = false
    resetSession()
    vi.unstubAllGlobals()
  })

  it('collapses both side panels when research starts from the new-session composer', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        return new Response(JSON.stringify({
          id: 'job-1', question: 'What happened?', state: 'planning',
          method: 'literature-review', conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))

    const wrapper = await mountChat()
    if (!wrapper.find('[data-testid="source-panel"]').exists()) {
      await wrapper.get('[data-testid="source-toggle"]').trigger('click')
      await flushPromises()
    }
    expect(wrapper.find('[data-testid="sidebar-panel"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="source-panel"]').exists()).toBe(true)

    const textarea = wrapper.get('textarea[name="message"]')
    await textarea.setValue('What happened?')
    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="sidebar-panel"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="source-panel"]').exists()).toBe(false)
    wrapper.unmount()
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
    const picked = wrapper.findAll('[data-testid="suggestion-bubble"]')
      .find((bubble) => bubble.find('span').text() === 'Which account leaves out the years?')
    expect(picked!.attributes('aria-pressed')).toBe('true')
    await flushPromises()
    expect(wrapper.find('[data-testid="start-research"]').classes()).toContain('start-pulse')
    expect(document.body.querySelector('[data-testid="staged-tip"]')).toBeNull()

    await wrapper.get('[data-testid="start-research"]').trigger('click')
    await flushPromises()
    expect(bodies[0]).toMatchObject({ question: 'Which account leaves out the years?', method: 'compare-sources' })
    wrapper.unmount()
  })

  it('enables the other method segments once their pools arrive', async () => {
    stubStorage()
    let suggestionReads = 0
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/research/suggestions')) {
        suggestionReads += 1
        const pools = suggestionReads === 1
          ? { 'literature-review': [{ question: 'What subjects are in the corpus?' }] }
          : {
              'literature-review': [{ question: 'What subjects are in the corpus?' }],
              'compare-sources': [{ question: 'Which account leaves out the years?' }],
              'build-a-timeline': [{ question: 'How did the harbour change after 1960?' }],
              'simple-retrieval': [{ question: 'How did the river valley change after the dam?' }],
            }
        return new Response(JSON.stringify({ pools }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [
            { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' },
            { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter' },
            { name: 'build-a-timeline', description: 'Order by period.', needs_range: true },
            { name: 'simple-retrieval', description: 'Answer directly from the corpus.' },
          ],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.get('[data-testid="example-method-compare-sources"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="example-method-build-a-timeline"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="example-method-simple-retrieval"]').attributes('disabled')).toBeDefined()

    await vi.waitFor(() => {
      expect(wrapper.get('[data-testid="example-method-compare-sources"]').attributes('disabled')).toBeUndefined()
    }, { timeout: 6_000 })
    expect(wrapper.get('[data-testid="example-method-build-a-timeline"]').attributes('disabled')).toBeUndefined()
    expect(wrapper.get('[data-testid="example-method-simple-retrieval"]').attributes('disabled')).toBeUndefined()

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('[data-testid="suggestion-bubble"]').map((bubble) => bubble.find('span').text()))
      .toContain('Which account leaves out the years?')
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

  it('clears a comparison example\'s works when the method switches to literature review', async () => {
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
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="example-method-literature-review"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="scope-panel-method-label"]').text()).toBe('Literature Review')

    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="scope-panel-float"]')).not.toBeNull()
    expect(document.querySelector('[data-testid="scope-works"]')).not.toBeNull()
    expect(document.querySelector('[data-testid="scope-works-chosen"]')).toBeNull()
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
    expect(placeholder()).toBe(
      'Describe the question you would like answered: what do you want to retrieve, look up or find in the corpus...',
    )
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    await pick('compare-sources')
    expect(placeholder()).toBe(
      'Describe the comparison you would like to begin: what do you want to compare, contrast or set beside other sources...',
    )
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    await pick('build-a-timeline')
    expect(placeholder()).toBe(
      'Describe the timeline you would like to begin: what do you want to trace, order or follow over time...',
    )
    wrapper.unmount()
  })

  it('sends the works the reader chose as focus works on a first question', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/documents')) {
        return new Response(JSON.stringify({
          documents: [{ id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 }],
          total: 1,
          page: 1,
          resolved: [],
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

    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="document-card-focus"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="document-card-focus"]') as HTMLElement).click()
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

  it('offsets the setup overlay past the source panel when browsing sources', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/documents')) {
        return new Response(JSON.stringify({
          documents: [{ id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 }],
          total: 1,
          page: 1,
          resolved: [],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="scope-choose-works"]') as HTMLElement).click()
    await flushPromises()

    const section = wrapper.get('section')
    expect((section.element as HTMLElement).style.getPropertyValue('--continue-overlay-right')).not.toBe('')
    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="document-card-focus"]')).not.toBeNull()
    })
    wrapper.unmount()
  })

  it('passes the chosen method, scope and works to the planning status call', async () => {
    stubStorage()
    const statusBodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target === '/v1/research/status' && (init?.method ?? 'GET') === 'POST') {
        statusBodies.push(JSON.parse(String(init?.body)) as Record<string, unknown>)
        return new Response(JSON.stringify({ flavour: ['Weighing the answer'], flavour_key: 'planning' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        return new Response(JSON.stringify({
          id: 'job-1', question: 'q', state: 'planning', method: 'literature-review',
          conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.includes('/v1/research/job-1/events')) return sse([])
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="new-research-session"] textarea').setValue('q')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(statusBodies).toHaveLength(1)
    expect(statusBodies[0]!.question).toBe('q')
    expect(statusBodies[0]!.method).toBe('literature-review')
    expect(statusBodies[0]!.news_mode).toBe('all')
    wrapper.unmount()
  })

  it('shows the planning status lines while the plan is still drafting', async () => {
    stubStorage()
    let releaseResearch: ((value: Response) => void) | undefined
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target === '/v1/research/status' && (init?.method ?? 'GET') === 'POST') {
        return new Response(JSON.stringify({
          flavour: [
            'Weighing whether Belt and Road terms bind recipient governments',
            'Separating official BRI aims from the debts recipients describe',
          ],
          flavour_key: 'planning',
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        return new Promise<Response>((resolve) => {
          releaseResearch = resolve
        })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="new-research-session"] textarea').setValue(
      'What is the Belt and Road Initiative, and how do recipient countries describe its terms?',
    )
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await vi.waitFor(() => {
      expect(wrapper.get('[data-testid="research-flow-flavour"]').text()).toContain(
        'Weighing whether Belt and Road terms bind recipient governments',
      )
    }, { timeout: 4000 })
    expect(wrapper.get('[data-testid="research-flow-flavour"]').text()).not.toContain('Initializing')
    releaseResearch?.(new Response(JSON.stringify({
      id: 'job-1',
      question: 'What is the Belt and Road Initiative, and how do recipient countries describe its terms?',
      state: 'awaiting_review',
      method: 'literature-review',
      conversation_id: 'c1',
      plan: {},
    }), { status: 201, headers: { 'Content-Type': 'application/json' } }))
    wrapper.unmount()
  })

  it('does not leave planning flavour stuck on Initializing when status generation fails', async () => {
    stubStorage()
    let releaseResearch: ((value: Response) => void) | undefined
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target === '/v1/research/status' && (init?.method ?? 'GET') === 'POST') {
        return new Response(JSON.stringify({ flavour: ['Initializing...'], flavour_key: 'planning' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (target.startsWith('/v1/research/methods')) {
        return new Response(JSON.stringify({
          methods: [{ name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' }],
        }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        return new Promise<Response>((resolve) => {
          releaseResearch = resolve
        })
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    await wrapper.get('[data-testid="new-research-session"] textarea').setValue(
      'What is the Belt and Road Initiative, and how do recipient countries describe its terms?',
    )
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await vi.waitFor(() => {
      const flavour = wrapper.get('[data-testid="research-flow-flavour"]').text()
      expect(flavour).not.toContain('Initializing')
      expect(flavour.length).toBeGreaterThan(8)
    }, { timeout: 4000 })
    expect(wrapper.get('[data-testid="research-flow-status"]').text()).not.toContain('choosing the relations')
    expect(wrapper.get('[data-testid="research-flow-status"]').text()).not.toContain('historical moment')
    releaseResearch?.(new Response(JSON.stringify({
      id: 'job-1',
      question: 'What is the Belt and Road Initiative, and how do recipient countries describe its terms?',
      state: 'awaiting_review',
      method: 'literature-review',
      conversation_id: 'c1',
      plan: {},
    }), { status: 201, headers: { 'Content-Type': 'application/json' } }))
    wrapper.unmount()
  })

  it('confines the search when the reader chose only those works', async () => {
    stubStorage()
    const bodies: Record<string, unknown>[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return runtimeResponse()
      if (target.startsWith('/v1/facets')) return facetsResponse()
      if (target.startsWith('/v1/documents')) {
        return new Response(JSON.stringify({
          documents: [{ id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 }],
          total: 1,
          page: 1,
          resolved: [],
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

    await vi.waitFor(() => {
      expect(document.querySelector('[data-testid="document-card-focus"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="document-card-focus"]') as HTMLElement).click()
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
      if (target.startsWith('/v1/documents')) {
        return new Response(JSON.stringify({
          documents: [
            { id: 7, title: 'How Europe Underdeveloped Africa', kind: 'book', year: 1972 },
            { id: 8, title: 'Class Struggles in Tanzania', kind: 'book', year: 1975 },
          ],
          total: 2,
          page: 1,
          resolved: [],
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

    const focusButtons = () =>
      Array.from(document.querySelectorAll('[data-testid="document-card-focus"]')) as HTMLElement[]
    await vi.waitFor(() => {
      expect(focusButtons().length).toBe(2)
    })
    focusButtons()[0]!.click()
    await flushPromises()
    expect(focusButtons()[0]!.textContent).toContain('✓ Included')
    focusButtons()[1]!.click()
    await flushPromises()
    expect(focusButtons().filter((button) => button.textContent?.includes('✓ Included'))).toHaveLength(2)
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
    await wrapper.get('[data-testid="settings-menu-trigger"]').trigger('click')
    await flushPromises()
    const modal = document.body.querySelector('[data-testid="usage-modal"]')
    expect(modal).not.toBeNull()
    expect(modal?.textContent).toContain('Usage and limits')
    expect(modal?.querySelector('[role="tab"]')).toBeNull()
    expect(modal?.querySelector('[data-testid="usage-role"]')?.textContent).toContain('Beta tester')
    expect(modal?.querySelector('[data-testid="theme-toggle"]')?.textContent).toMatch(/Dark mode|Light mode/)
    wrapper.unmount()
  })

  it('keeps the theme selector out of the right capsule', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (String(url).startsWith('/v1/runtime')) return runtimeResponse()
      if (String(url).startsWith('/v1/facets')) return facetsResponse()
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.get('[data-testid="app-chrome-right"]').find('[data-testid="theme-toggle"]').exists()).toBe(false)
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
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('opacity-0')
    await wrapper.get('[data-testid="sidebar-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="brand-wide"]').classes()).toContain('opacity-0')
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('opacity-100')
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('duration-500')
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('ease-in-out')
    await wrapper.get('[data-testid="brand-icon"]').trigger('click')
    expect(wrapper.get('[data-testid="brand-wide"]').classes()).toContain('opacity-100')
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('opacity-0')
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(true)
    await wrapper.get('[data-testid="brand-wide"]').trigger('click')
    expect(wrapper.find('aside[aria-label="Conversations"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="brand-icon"]').classes()).toContain('opacity-100')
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
      expect(wrapper.find('#phase-job-1-plan').exists(), 'the plan phase is anchored').toBe(true)
      expect(wrapper.find('[data-testid="composer-dock"] [data-testid="reading-card"]').exists()).toBe(false)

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
      expect(wrapper.text()).not.toContain('Here is the plan for')
      wrapper.unmount()
    })

    it('shows the chosen method bar in the question panel as soon as the question is submitted', async () => {
      stubStorage()
      let releasePost: (() => void) | undefined
      const postPending = new Promise<void>((resolve) => {
        releasePost = resolve
      })
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.startsWith('/v1/research/suggestions')) {
          return new Response(JSON.stringify({
            pools: {
              'literature-review': [{ question: 'What subjects are in the corpus?' }],
              'compare-sources': [{ question: 'Which account leaves out the years?' }],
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
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          await postPending
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'compare-sources', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return new Response(new ReadableStream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      const researchMode = wrapper.findAll('button').find((b) => b.text() === 'Research')
      await researchMode?.trigger('click')
      await flushPromises()
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(planPayload.question)
      await flushPromises()
      await wrapper.get('[data-testid="start-research"]').trigger('click')
      await flushPromises()

      const label = wrapper.get('[data-testid="research-question-label"]').text()
      expect(label).toBe('Literature Review')
      const toggle = wrapper.get('[data-testid="research-question-toggle"]')
      expect(toggle.attributes('style')).toContain('--method-')
      releasePost?.()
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
        expect(wrapper.get('[data-testid="research-flow-status"]').text()).toContain('Searching for')
      })
      expect(wrapper.find('[data-testid="research-terminal"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="research-flow-working-on"]').text().length).toBeGreaterThan(0)
      wrapper.unmount()
    })

    it('does not collapse sub-questions when a concurrent sub-question reports progress', async () => {
      stubStorage()
      let emit: ((payload: unknown) => void) | undefined
      const deferredPlan = {
        ...planPayload,
        state: 'harvesting',
        sub_questions: [
          { id: 'sq1', text: 'How was the colonial economy structured?', rationale: 'A.' },
          { id: 'sq2', text: 'What did independence change?', rationale: 'B.' },
          { id: 'sq3', text: 'Why did the boom end?', rationale: 'C.' },
        ],
      }
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: deferredPlan,
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          const stream = new ReadableStream({
            start(controller) {
              emit = (payload) => controller.enqueue(new TextEncoder().encode(
                `event: progress\ndata: ${JSON.stringify(payload)}\n\n`,
              ))
            },
          })
          return new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: deferredPlan,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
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
        expect(emit, 'the follow stream must be open before it can narrate').toBeTypeOf('function')
      })
      emit!({
        state: 'harvesting',
        phase: 'reading',
        text: 'Reading 2 passages.',
        sub_question: 'sq3',
        sub_question_index: 3,
        sub_question_text: 'Why did the boom end?',
      })
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-flow-working-on"]').text()).toContain('How was the colonial economy structured?')
      })
      expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
      emit!({
        sub_question: 'sq1',
        sub_question_index: 1,
        sub_question_text: 'How was the colonial economy structured?',
        kept: 2,
        dropped: 1,
        text: 'How was the colonial economy structured?',
      })
      await vi.waitFor(
        () => {
          expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(true)
        },
        { timeout: 4000, interval: 100 },
      )
      expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('mounts the reading card above the writing skeleton as passages arrive', async () => {
      stubStorage()
      let approved = false
      let narrate: ((passages: unknown[]) => void) | undefined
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
        if (target.includes('/v1/research/job-1/events')) {
          const stream = new ReadableStream({
            start(controller) {
              narrate = (passages) => controller.enqueue(new TextEncoder().encode(
                `event: progress\ndata: ${JSON.stringify({ state: 'harvesting', passages })}\n\n`,
              ))
            },
          })
          return new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question,
            state: approved ? 'harvesting' : 'awaiting_review',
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
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-start"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
      await vi.waitFor(() => {
        expect(narrate, 'the follow stream must be open before it can narrate').toBeTypeOf('function')
      })

      narrate!([{ title: 'The Wretched of the Earth', text: 'A passage to read.', authors: ['F. Fanon'] }])
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-flow-stack"]').exists()).toBe(true)
      })
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-flow-reading"]').text()).toContain('A passage to read.')
      })
      expect(wrapper.find('[data-testid="reading-card"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="composer-dock"] [data-testid="research-flow-reading"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('collapses both side panels when research starts from the plan', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/research/job-1/approve') && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return new Response(new ReadableStream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-start"]').exists()).toBe(true)
      })
      expect(wrapper.find('[data-testid="sidebar-panel"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="source-panel"]').exists()).toBe(true)
      await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
      await flushPromises()

      expect(wrapper.find('[data-testid="sidebar-panel"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="source-panel"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('switches to the progress flow before the approve request returns', async () => {
      stubStorage()
      let releaseApprove: (() => void) | undefined
      const approvePending = new Promise<void>((resolve) => {
        releaseApprove = resolve
      })
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.includes('/v1/research/job-1/approve') && (init?.method ?? 'GET') === 'POST') {
          await approvePending
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'harvesting',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return new Response(new ReadableStream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) return researchThread(planPayload)
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-start"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-flow-stack"]').exists()).toBe(true)
      })
      releaseApprove?.()
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('Reading the corpus')
      })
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

    it('opens the matching modify section from the plan card and the strip', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: {
              version: 'v1', method: 'literature-review', concepts: planPayload.concepts, relations: [],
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
        expect(wrapper.find('[data-testid="research-plan-modify-questions"]').exists()).toBe(true)
      })
      expect(wrapper.get('[data-testid="research-plan-modify-strip"]').text()).toContain('or')
      expect(wrapper.get('[data-testid="research-plan-modify-prompt"]').text()).toBe('Modify')

      await wrapper.get('[data-testid="research-plan-modify-questions"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="plan-section-questions"]').attributes('data-state')).toBe('open')
      expect(wrapper.get('[data-testid="plan-section-change"]').attributes('data-state')).toBe('closed')

      await wrapper.get('[data-testid="research-plan-modify-close"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-modify-ideas"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="plan-section-ideas"]').attributes('data-state')).toBe('open')

      await wrapper.get('[data-testid="research-plan-modify-close"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-modify-prompt"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="plan-section-change"]').attributes('data-state')).toBe('open')
      expect(wrapper.get('[data-testid="research-plan-instruction"]').exists()).toBe(true)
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

    it('shows a focus work staged from the card immediately in active focus works and persists it', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: {
              version: 'v1', method: 'literature-review', concepts: [], relations: [],
              sub_questions: planPayload.sub_questions, focus_suggestions: {
                books: [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }],
                articles: [],
              },
            },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread({
            ...planPayload,
            works: [],
            focus_suggestions: {
              books: [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }],
              articles: [],
            },
          })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      const addBook = document.querySelector('[data-testid="research-plan-expected-add"]') as HTMLElement
      addBook.click()
      await flushPromises()

      expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('The Wretched of the Earth')
      expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('will be added')
      expect(localStorage.getItem('tributary.plan_staged.job-1')).toContain('The Wretched of the Earth')
      expect(document.querySelector('[data-testid="research-plan-modify-overlay"]')).toBeNull()
      wrapper.unmount()

      const second = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(second.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      expect(second.get('[data-testid="research-plan-works"]').text()).toContain('The Wretched of the Earth')
      second.unmount()
    })

    it('keeps actor concepts out of the sidebar focus works list', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'Over a decade of war in Yemen', kind: 'article' }],
            total: 1,
            page: 1,
            resolved: [],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: { version: 'v1', method: 'literature-review', concepts: [], relations: [], sub_questions: planPayload.sub_questions },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread({
            ...planPayload,
            concepts: [
              ...(planPayload.concepts ?? []),
              { id: 'a1', term: 'Ansar Allah (Houthi movement)', kind: 'actor' },
              { id: 'w1', term: 'Over a decade of war in Yemen', kind: 'work' },
            ],
            works: [],
            focus_suggestions: { books: [], articles: [], none_reason: 'No suggestions.' },
          })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-card-browse-works"]').trigger('click')
      await flushPromises()
      const added = wrapper.find('[data-testid="browse-added-focus-section"]')
      expect(added.exists()).toBe(true)
      expect(added.text()).toContain('Over a decade of war in Yemen')
      expect(added.text()).not.toContain('Ansar Allah (Houthi movement)')
      wrapper.unmount()
    })

    it('stages the focus-only switch from the plan card and saves it with the plan', async () => {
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
              sub_questions: planPayload.sub_questions, focus_only: false,
              works: [{ title: 'The Wretched of the Earth', in_corpus: true }],
            },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread({
            ...planPayload,
            focus_only: false,
            works: [{ title: 'The Wretched of the Earth', in_corpus: true }],
          })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-focus-only"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-focus-only"]').trigger('click')
      await flushPromises()
      expect(localStorage.getItem('tributary.plan_staged.job-1')).toContain('"focusOnly":true')

      await wrapper.get('[data-testid="research-plan-modify-toggle"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
      await vi.waitFor(() => {
        expect(bodies).toHaveLength(1)
      })
      expect((bodies[0]!.plan as { focus_only?: boolean }).focus_only).toBe(true)
      wrapper.unmount()
    })

    it('groups an article added from the sidebar under Articles', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 9, title: 'Yemen // The Silent War – A Divided Country', kind: 'article' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: { version: 'v1', method: 'literature-review', concepts: [], relations: [], sub_questions: planPayload.sub_questions },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread({
            ...planPayload,
            works: [],
            focus_suggestions: { books: [], articles: [], none_reason: 'No suggestions.' },
          })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-card-browse-works"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-card-browse-works"]').trigger('click')
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()

      expect(wrapper.get('[data-testid="research-plan-works-articles"]').text()).toContain(
        'Yemen // The Silent War – A Divided Country',
      )
      expect(wrapper.find('[data-testid="research-plan-works-books"]').exists()).toBe(false)
      expect(localStorage.getItem('tributary.plan_staged.job-1')).toContain('"article"')
      wrapper.unmount()
    })

    it('stages a work added from the sidebar into the plan card and persists it', async () => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'Economic Development', kind: 'book' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: planPayload.question, state: 'awaiting_review',
            method: 'literature-review', conversation_id: 'c1', plan_revision: 1,
            plan: { version: 'v1', method: 'literature-review', concepts: [], relations: [], sub_questions: planPayload.sub_questions },
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/conversations/c1')) {
          return researchThread({
            ...planPayload,
            works: [],
            focus_suggestions: { books: [], articles: [], none_reason: 'No suggestions.' },
          })
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan-card-browse-works"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="research-plan-card-browse-works"]').trigger('click')
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()

      expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('Economic Development')
      expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('will be added')
      expect(localStorage.getItem('tributary.plan_staged.job-1')).toContain('Economic Development')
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
      expect(wrapper.get('[data-testid="research-plan-fold-trigger"]').attributes('aria-expanded')).toBe('false')
      expect(wrapper.get('[data-testid="research-plan-fold"]').classes()).not.toContain('is-open')

      const clarifyAction = wrapper.find('[data-testid="follow-up-action-further"]')
      expect(clarifyAction?.attributes('aria-checked')).toBe('true')
      await wrapper.get('[data-testid="follow-up-action-clarify"]').trigger('click')
      expect(wrapper.get('[data-testid="follow-up-action-clarify"]').attributes('aria-checked')).toBe('true')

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

  })
})
