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

  it('sends a suggestion and lists conversations', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (String(url).startsWith('/v1/runtime')) {
        return runtimeResponse()
      }
      if (String(url) === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        bodies.push(JSON.parse(String(init?.body)))
        return new Response(JSON.stringify({
          id: 'job-1', question: 'What subjects are in the corpus?', state: 'planning',
          method: 'literature-review', conversation_id: 'c1', plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (String(url).includes('/v1/research/job-1/events')) {
        return sse([])
      }
      return listResponse()
    }))
    const wrapper = await mountChat()
    expect(wrapper.text()).toContain('New chat')
    expect(wrapper.text()).toContain('Start a new research session')
    const suggestion = wrapper.findAll('button').find((b) => b.text() === 'What subjects are in the corpus?')
    expect(suggestion).toBeTruthy()
    await suggestion?.trigger('click')
    await flushPromises()
    // A suggestion is a research question: it asks the server to plan one.
    expect(bodies[0]).toMatchObject({ question: 'What subjects are in the corpus?' })
    wrapper.unmount()
  })

  /**
   * The start screen's own submit button: labelled, right-aligned, with the enter mark.
   *
   * It is a real submit inside the same composer, so pressing Enter and clicking it are one
   * path. The arrow is the same one the dock's submit shows, which is what makes the two
   * recognisable as the same action.
   */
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
    // Less round than the pill it replaced.
    expect(start.classes()).toContain('rounded-md')
    expect(start.classes()).not.toContain('rounded-full')
    expect(start.find('svg').exists()).toBe(true)
    // The button sits directly in the stripe that closes the box: full width, a shade
    // off the field, with a top border separating typing from acting.
    const stripe = start.element.parentElement!
    expect(stripe.className).toContain('justify-end')
    expect(stripe.className).toContain('border-t')
    expect(stripe.className).toContain('bg-muted')
    // The grip belongs to the field above, not to the action row.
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
    // A sentence, not the server's fragment. "list down" is what the API wrote and
    // is exactly the kind of text a reader should not be shown.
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
    // Same reason: the 404 carries a code the client can turn into advice.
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

    /**
     * A thread where the job's plan was approved and the engine then gave up. The
     * progress turn carrying `failed` is the only durable record of that: without
     * it a reloaded page offered Start on a job that was already over.
     */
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
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(planPayload.question)
      await wrapper.get('form').trigger('submit')

      // The question is in the thread after the reload. It reached the server
      // as the user's turn rather than being a bubble the reload wiped.
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('How was the colonial economy structured?')
      })
      expect(wrapper.text()).toContain(planPayload.question)
      expect(wrapper.text()).not.toContain('Searches')
      // The question is a header outside the scroll box, not a turn in the transcript:
      // it is on screen from the first pixel of the report rather than only once the
      // reader scrolls to the message that asked it.
      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.html()).toContain('text-balance')
      expect(question.text()).toContain('Research question')
      const transcript = wrapper.get('[role="log"]')
      expect(transcript.element.contains(question.element)).toBe(false)
      expect(wrapper.get('[data-testid="research-status"]').text()).toContain('The plan is ready to read.')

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
            method: 'literature-review', conversation_id: 'c1', plan: {}, plan_revision: 2,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        // The staged-diff path reads the job first: the turn payload omits each
        // sub-question's queries, so the write is based on the stored plan.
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
      // The Modify plan section is always open: type an instruction, then press
      // the button that writes it. Nothing is sent before that.
      await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter.')
      await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
      await vi.waitFor(() => {
        expect(instructions).toEqual(['Ask about the chapter.'])
      })
      wrapper.unmount()
    })

    // The bug a reader hit: the newest job showed only its plan, and pressing
    // Start said "the job is not in a state that allows this". The job had failed
    // after approval, and nothing in the thread said so.
    it('does not offer Start on a job that has already stopped', async () => {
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
          return failedThread()
        }
        return listResponse()
      }))

      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      })

      // The card says the job stopped, rather than leaving the dock to offer an
      // action the server will refuse.
      expect(wrapper.find('[data-testid="research-plan-failed"]').exists()).toBe(true)
      const start = wrapper.findAll('button').find((b) => b.text() === 'Start research')
      expect(start).toBeUndefined()
      wrapper.unmount()
    })

    // The reported bug: sending a follow-up on a COMPLETED report answered
    // "only a plan awaiting review can be changed". The plan turn's payload says
    // `awaiting_review` forever, and the reply path matched on it, so a finished
    // plan was offered for editing. Now the reply is a clarification by default.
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
          // A plan plus the report that finished it: the payload still claims
          // awaiting_review, which is exactly the trap.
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

      // Clarification is the default after a report, and the panel says so.
      const clarifyAction = wrapper.find('[data-testid="follow-up-action-clarify"]')
      expect(clarifyAction?.attributes('aria-checked')).toBe('true')

      const area = wrapper.get('textarea[placeholder*="follow-up"]')
      await area.setValue('What does rupture mean here?')
      await wrapper.get('form').trigger('submit')

      // It must be a clarification, not an edit of the finished plan.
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

    // The reported bug: a reloaded thread whose job was still running never
    // reattached to the event stream, so the report the engine wrote minutes later
    // never appeared. The card showed the live state and the transcript stayed
    // frozen on the plan.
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
          // The job finishes while the page is watching.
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

      // The reattach: the page opens the stream without the reader doing anything.
      await vi.waitFor(() => {
        expect(
          (globalThis.fetch as unknown as { mock: { calls: unknown[][] } }).mock.calls.some(
            (call) => String(call[0]).includes('/v1/research/job-1/events'),
          ),
        ).toBe(true)
      })
      // And the report the engine wrote is picked up.
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      wrapper.unmount()
    })

    // The reported complaint: after a full plan and report, the composer still said
    // "What would you like to know?", so a finished investigation and a blank page
    // looked the same at the only place the reader acts.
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
      // And not the blank-page hint, which is the whole point.
      expect(wrapper.find('[data-testid="new-research-session"] textarea').exists()).toBe(false)
      wrapper.unmount()
    })

    /**
     * reportThread is a finished report carrying four open questions and the method a
     * follow-up inherits, so the panel has something to aim at.
     *
     * `reports` repeats the report turn, which is what makes a thread one that offers a
     * compile. `reportPayload` adds fields to the newest report's payload, for the
     * continuation link.
     */
    function reportThread(reports = 1, reportPayload: Record<string, unknown> = {}) {
      const messages: unknown[] = []
      for (let i = 0; i < reports; i++) {
        messages.push({
          id: `m1-${i}`, role: 'user', content: `question ${i + 1}`,
          created_at: '2026-01-01T00:04:00Z',
        })
        messages.push({
          id: `m2-${i}`, role: 'assistant', content: 'It narrowed [1].', kind: 'research_report',
          // Two cited works, because the compare section offers what the report cited
          // and a comparison needs two: the first appears twice to prove the picker
          // deduplicates by document.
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

    // A clarification answers one gap in one model call, so four aims would be a
    // research question wearing a follow-up's clothes. Research further takes them all.
    it('caps what a clarification may take and lets research further take every gap', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      // The panel is collapsed by default: it sits under a long report, so the reader's
      // first act is to read. Opening it is one click on the header.
      const toggle = wrapper.get('[data-testid="follow-up-panel-toggle"]')
      expect(toggle.attributes('aria-expanded')).toBe('false')
      await toggle.trigger('click')
      await flushPromises()
      expect(toggle.attributes('aria-expanded')).toBe('true')

      // The gaps are offered as "+ goal" chips, the same shape as adding a work, not
      // checkboxes.
      const adds = () => wrapper.findAll('[data-testid="follow-up-gap-add"]')
      expect(adds()).toHaveLength(4)

      // Three can be added, and the fourth chip stays visible but disabled, so the
      // reader can see what is left and why it cannot be taken.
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

      // Selecting Research further lifts the cap, because the remaining aim is allowed.
      const further = wrapper.find('[data-testid="follow-up-action-further"]')
      await further?.trigger('click')
      await flushPromises()
      expect((adds()[0]!.element as HTMLButtonElement).disabled).toBe(false)
      await adds()[0]!.trigger('click')
      await flushPromises()
      expect(wrapper.findAll('[data-testid="follow-up-aim"]')).toHaveLength(4)
      wrapper.unmount()
    })

    // A comparison is a parameter of the next turn, not an action of its own: setting
    // both dropdowns makes the next research turn compare those two works.
    it('sends a comparison as a parameter of the next turn', async () => {
      // The body matters as much as the button: a comparison that did not send
      // focus_only would search the whole corpus and cite works the reader never picked.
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

      // Two dropdowns, each offering the cited works: a report can cite twenty-five and
      // a comparison only takes two.
      const left = () => wrapper.get('[data-testid="follow-up-compare-left"]')
      const right = () => wrapper.get('[data-testid="follow-up-compare-right"]')
      expect(left().findAll('option').map((o) => o.text())).toEqual([
        'Choose a work…',
        '[1] A Cited Book',
        '[3] A Cited Article',
      ])
      // Nothing is pressed to compare: the pickers are the parameter, so no compare
      // button exists at all.
      expect(wrapper.find('[data-testid="follow-up-compare-run"]').exists()).toBe(false)

      await left().setValue('42')
      await left().trigger('change')
      await flushPromises()
      // The work picked on one side is not offered on the other, so a reader cannot set
      // a work beside itself.
      expect(right().findAll('option').map((o) => o.text())).toEqual([
        'Choose a work…',
        '[3] A Cited Article',
      ])
      // One side only: no hint yet, and the turn cannot be sent.
      expect(wrapper.find('[data-testid="follow-up-compare-hint"]').exists()).toBe(false)

      await right().setValue('99')
      await right().trigger('change')
      await flushPromises()
      // Both set: one line saying what the turn will compare.
      expect(wrapper.get('[data-testid="follow-up-compare-hint"]').text()).toContain('A Cited Book with A Cited Article')
      // Choosing a pair is a research turn, never a clarification: the clarification
      // would answer from the report and discard the pair, so it is disabled.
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
      // The reader's own question wins; the pair scopes the search, it does not replace
      // what was asked.
      expect(posted!.question).toBe('Which one explains the collapse?')
      wrapper.unmount()
    })

    // Only one side set is not a comparison, so the turn is refused rather than sent
    // with the pick silently dropped.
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

    // A reader who changes their mind can clear the pair, and the turn is no longer a
    // comparison.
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

      // The clear control only exists once something is picked.
      await wrapper.get('[data-testid="follow-up-compare-clear"]').trigger('click')
      await flushPromises()
      expect((left.element as HTMLSelectElement).value).toBe('')
      expect((right.element as HTMLSelectElement).value).toBe('')
      expect(wrapper.find('[data-testid="follow-up-compare-hint"]').exists()).toBe(false)
      // A cleared pair restores the inherited method rather than forcing a comparison.
      expect(wrapper.find('[data-testid="follow-up-action-further"]')?.attributes('aria-checked')).toBe('true')

      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('And then?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBeDefined()
      expect(posted!.method).toBe('literature-review')
      // A cleared pair sends neither the scope flag nor any focus works: the turn is a
      // plain research further, not a comparison with an empty one.
      expect(posted!.focus_only).toBeUndefined()
      expect(posted!.focus_works).toBeUndefined()
      wrapper.unmount()
    })

    // Choosing on the second dropdown filters the first in the same way, so the rule is
    // symmetric rather than only guarding the side that was filled first.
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

    // The chips are on the stored turn, not only the optimistic one, so a reload shows
    // the same thing.
    // A stored follow-up's works are not listed inline: the question's own prose names
    // them, and the count button opens the one source list.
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
      // The works are not listed inline: the button is the only entry to the list.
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

    // The pinned question carries the only source button: the one in the composer card
    // was removed so the continue panel could take that row.
    it('opens the source dialog from the pinned question', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const triggers = wrapper.findAll('[data-testid="view-sources-button"]')
      expect(triggers).toHaveLength(1)
      // It lives in the pinned card, not in the composer.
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

    // The continue panel takes the row the plan editor uses, above the prompt, so the
    // composer card has the same shape in both modes.
    it('puts the continue panel above the prompt where the plan editor sits', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const panel = wrapper.get('[data-testid="follow-up-panel"]')
      const form = wrapper.get('form')
      // The panel is outside the form: it is the decision made before typing, not part
      // of the prompt's own card.
      expect(form.element.contains(panel.element)).toBe(false)
      expect(
        panel.element.compareDocumentPosition(form.element) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy()
      wrapper.unmount()
    })

    // A continuation must announce itself. Two reports in one thread otherwise open the
    // same way, and a reader who scrolls back cannot tell which question each answers.
    it('marks a continued report and says what it continues', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {
        continues: 'This report continues an earlier one on: Where does the mechanism sit?',
      })
      const banner = wrapper.get('[data-testid="research-report-continues"]')
      expect(banner.text()).toContain('continues an earlier one')
      expect(banner.text()).toContain('Where does the mechanism sit?')
      wrapper.unmount()
    })

    // A first report says nothing about continuing, or every report would claim to.
    it('does not mark a first report as a continuation', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
      wrapper.unmount()
    })

    // A thread with several reports offers one document, and the action is absent with
    // one report because compiling it would only add a copy.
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

    /**
     * The two halves are one control, so they must be one height.
     *
     * They are a segmented pair inside a fixed-height container: each half fills it, so
     * neither can drift. The standalone compile button is a separate pill and sets its
     * own `h-7`, which is why height is not in the shared constant.
     */
    it('gives the segmented halves one height', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)
      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      const further = wrapper.get('[data-testid="follow-up-action-further"]')
      for (const action of [clarify, further]) {
        // h-full inside the grid: the container owns the height, so the halves cannot
        // disagree about it however their text changes.
        expect(action.classes()).toContain('h-full')
        expect(action.classes()).toContain('w-full')
        expect(action.classes()).not.toContain('py-1')
      }
      // The container is the thing with the height, and it is a 2-column grid so the
      // halves are the same width as well as the same height.
      const group = clarify.element.parentElement!.parentElement!
      expect(group.className).toContain('grid-cols-2')
      expect(group.className).toContain('h-7')
      wrapper.unmount()
    })

    /**
     * The selected half is filled and the other is not.
     *
     * Both were filled white once, and the only difference was a 2px ring: clicking one
     * changed almost nothing on screen, which read as a dead control. A segmented switch
     * needs an unselected side that looks unselected.
     */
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

    // Each action says what it does, and the clarification says why it cannot be used
    // when a comparison is set.
    it('explains each action in a tooltip', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)

      const open = async (id: string) => {
        await wrapper.get(`[data-testid="${id}-trigger"]`).trigger('pointermove')
        // The tooltip opens on a provider timer, not synchronously: flushing promises
        // alone leaves it closed.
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

    // A disabled button swallows pointer events, so the tooltip that explains why it is
    // unavailable has to hang off a wrapper that still receives them.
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
      // It must not eat the hover that opens the tooltip explaining the state.
      expect(clarify.classes()).toContain('disabled:pointer-events-none')

      await wrapper.get('[data-testid="follow-up-action-clarify-trigger"]').trigger('pointermove')
      await new Promise((resolve) => setTimeout(resolve, 60))
      await flushPromises()
      const tip = document.body.querySelector('[data-testid="follow-up-action-clarify-tip"]')?.textContent ?? ''
      expect(tip).toContain('Clear the pickers')
      wrapper.unmount()
    })

    // Once the newest report is a compile of the thread, compiling again would append a
    // copy of the same document, so the action goes away.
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
      // A thread is one question with follow-ups under it, so the header keeps the original
      // question even when the newest turn asked something narrower.
      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.text()).toContain('First?')
      expect(question.text()).not.toContain('And then?')
      wrapper.unmount()
    })

    /**
     * The header names the question the thread exists to answer, not the latest prompt.
     *
     * It used to follow the newest research turn, so a follow-up replaced the question the
     * whole investigation belongs to: reading a continuation report, the header named the
     * continuation and the original question was nowhere on screen.
     */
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
              // A continuation asks something else entirely.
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
      // The follow-up is still in the thread where it was asked, so the record is intact.
      expect(wrapper.text()).toContain('Compare the two mechanisms in more depth.')
      wrapper.unmount()
    })

    // Collapsing the pinned question changes the transcript's height. Stick-to-bottom
    // springs to the new bottom on every resize by default, so the text was pushed down
    // and then bounced back up over the transition. An instant resize settles it at once
    // instead of animating it.
    it('does not spring the transcript when the pinned question changes height', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      // The prop is what reaches the engine; it is not a DOM attribute, so it is read
      // from the component rather than the element.
      const transcript = wrapper.findAllComponents({ name: 'StickToBottom' })[0]
      expect(transcript?.props('resize')).toBe('instant')
      wrapper.unmount()
    })

    // lines of the reader's own question in front of the report.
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

    // A switch, not a checkbox: the setting is live, and there is no save beside it.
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

    /**
     * The transcript softens into the page at both edges.
     *
     * The top fade disappeared when the question became a header outside the scroll box,
     * which left a hard cut-off line at the header's edge. It is back, inside the scroll
     * viewport, and both fades hide at the edge they belong to: a fade there would dim the
     * lines the reader just scrolled to.
     */
    it('fades the transcript at whichever edge still has text beyond it', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      // Parked at both ends: nothing is cut off, so neither fade is drawn.
      expect(wrapper.find('[data-testid="transcript-fade-top"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="transcript-fade-bottom"]').exists()).toBe(false)

      // jsdom has no layout, so the scroll metrics are supplied by hand and the reader's
      // scroll is simulated with the event TranscriptEdges listens for. The listener sits
      // on the inner `overflow: auto` box, not on the role="log" wrapper around it.
      const scroller = wrapper.get('[role="log"] div[style*="overflow"]').element as HTMLElement
      Object.defineProperty(scroller, 'scrollHeight', { value: 4000, configurable: true })
      Object.defineProperty(scroller, 'clientHeight', { value: 1000, configurable: true })
      Object.defineProperty(scroller, 'scrollTop', { value: 1500, configurable: true })
      scroller.dispatchEvent(new Event('scroll'))
      await flushPromises()

      // Mid-scroll: text continues in both directions, so both fades are drawn.
      expect(wrapper.find('[data-testid="transcript-fade-top"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="transcript-fade-bottom"]').exists()).toBe(true)

      // The top fade is inside the transcript's box, not over the question header.
      const question = wrapper.get('[data-testid="research-question"]')
      const fade = wrapper.get('[data-testid="transcript-fade-top"]')
      expect(question.element.contains(fade.element)).toBe(false)
      wrapper.unmount()
    })

    // The switch's text is a real label, so it names the control for a screen reader and
    // clicking the words toggles the switch the way a reader expects.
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

    // The switch's value has to reach the request: a switch that only changed its own
    // appearance would leave the scope silently off.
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

    // A clarification reads only the report's works, so a pinned work has to change the
    // action rather than be silently ignored.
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

    // A failed follow-up must not strand the reader: the report is still the thing
    // they were reading, so the panel stays and the failure shows above it.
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

      // The panel is still there, still aimed at the same report, and the question is
      // back in the composer rather than lost.
      expect(wrapper.find('[data-testid="follow-up-action-clarify"]').exists()).toBe(true)
      expect((wrapper.get('textarea[placeholder*="follow-up"]').element as HTMLTextAreaElement).value).toContain(
        'rupture',
      )
      wrapper.unmount()
    })

    // The route sends 200 and then reports the refusal as an event, so nothing throws.
    // The reader got a cleared composer, no toast and no answer: the exact shape of
    // "I pressed enter and nothing happened".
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

      // A sentence, in the toast, naming what went wrong rather than swallowing it.
      await vi.waitFor(() => {
        const toast = document.body.querySelector('[data-testid="toast-message"]')
        expect(toast?.textContent ?? '').toContain('report is no longer in the thread')
      })
      // And the words are back, so retrying is one keypress.
      await vi.waitFor(() => {
        expect((wrapper.get('textarea[placeholder*="follow-up"]').element as HTMLTextAreaElement).value).toBe(question)
      })
      // No half-answer left behind: the server wrote neither turn.
      expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      expect(wrapper.findAll('[data-testid="pending-answer"]')).toHaveLength(0)
      wrapper.unmount()
    })

    // A clarification is a model call, so the question and a placeholder have to appear
    // the moment it is sent. Without them the thread sat unchanged while the answer was
    // drafted, which reads as a dead button.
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

      // Both turns are on screen before the first token arrives.
      expect(wrapper.text()).toContain(question)
      expect(wrapper.find('[data-testid="pending-answer"]').exists()).toBe(true)

      // The reload after the stream replaces the placeholders with the server's own
      // turns, so a leftover placeholder is the failure this checks for.
      release?.()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="pending-answer"]').exists()).toBe(false)
      })
      wrapper.unmount()
    })

    // The continue panel holds what the next turn inherits and aims at. Starting a fresh
    // thread is not that, and the sidebar's New chat already does it — a second copy
    // inside a panel about *continuing* this thread read as a contradiction.
    it('does not offer a new question inside the continue panel', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.findAll('button').some((b) => b.text() === 'Start a new question')).toBe(false)
      expect(wrapper.get('[data-testid="follow-up-panel"]').text()).not.toContain('Start a new question')
      wrapper.unmount()
    })

    // The reader whose next thought is not a follow-up still has a way out that does not
    // throw the report away.
    it('starts a new question from the sidebar without losing the report thread', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const newChat = wrapper.findAll('button').find((b) => b.text() === 'New chat')
      expect(newChat).toBeTruthy()
      await newChat?.trigger('click')
      await flushPromises()
      // A fresh thread: no conversation in the URL, and the empty state is back.
      expect(router.currentRoute.value.query.conversation_id).toBeUndefined()
      expect(wrapper.text()).toContain('Start a new research session')
      wrapper.unmount()
    })

    // The reported job predates the failure record, so its thread holds a plan and
    // nothing else. The page has to ask the server rather than trust the payload,
    // which says awaiting_review forever.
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
          // Only the question and the plan: no report, no failure turn.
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
      const area = wrapper.get('[data-testid="new-research-session"] textarea')
      await area.setValue(question)
      await wrapper.get('form').trigger('submit')

      // The reason is on screen, as a toast and as a sentence. The old banner
      // printed the server's lowercase fragment, which is what this replaces.
      await vi.waitFor(() => {
        const toast = document.body.querySelector('[data-testid="toast-message"]')
        expect(toast?.textContent ?? '').toContain('usage limit')
        expect(toast?.textContent ?? '').not.toContain('daily research limit')
      })
      // The engine's wording is available, but only behind the disclosure.
      expect(document.body.querySelector('[data-testid="toast-detail"]')).toBeNull()
      // The reader's words are back in the composer, so retrying is one keypress.
      await vi.waitFor(() => {
        expect((wrapper.get('[data-testid="new-research-session"] textarea').element as HTMLTextAreaElement).value).toBe(question)
      })
      // And the page is not stuck narrating a job that was never created. The
      // optimistic `planning` state used to persist, so the status line spun
      // forever and the composer stayed locked.
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-status"]').exists()).toBe(false)
      })
      expect(wrapper.get('[data-testid="new-research-session"] textarea').attributes('disabled')).toBeUndefined()
      wrapper.unmount()
    })
  })
})
