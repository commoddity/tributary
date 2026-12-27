// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useSourcePane } from '@/composables/useSourcePane'
import { setToken } from '@/lib/api'
import { continueReportConfig } from '@/lib/continue-modal-config'
import { METHOD_ORDER, methodShowsPlan } from '@/lib/method-label'
import { shippedMethod } from '@/lib/methods'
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
  const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

describe('ChatView follow-up', () => {
  afterEach(() => {
    useSourcePane().close()
    resetSession()
    vi.unstubAllGlobals()
  })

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

    it.each(METHOD_ORDER)('offers follow-up actions after a finished %s report from that method\'s plan rule', async (method) => {
      const wrapper = await mountReportThread(async () => listResponse(), { method })
      const submit = wrapper.get('[data-testid="composer-dock"] button[type="submit"]')
      if (methodShowsPlan(method)) {
        expect(wrapper.find('[data-testid="follow-up-action-clarify"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="follow-up-action-further"]').exists()).toBe(true)
        expect(submit.attributes('aria-label')).toBe('Research')
      } else {
        expect(wrapper.find('[data-testid="follow-up-action-clarify"]').exists()).toBe(false)
        expect(wrapper.find('[data-testid="follow-up-action-further"]').exists()).toBe(false)
        expect(wrapper.find('[data-testid="follow-up-panel"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="follow-up-browse-works"]').exists()).toBe(false)
        expect(submit.attributes('aria-label')).toBe('Retrieval')
      }
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('keeps Continue report after a gap-free %s report only when the method has a plan', async (method) => {
      const wrapper = await mountReportThread(async () => listResponse(), {
        method,
        open_questions: [],
        contradictions: [],
      })
      expect(wrapper.find('[data-testid="follow-up-panel"]').exists()).toBe(methodShowsPlan(method))
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('offers focus works on a finished %s continue panel from that method\'s copy', async (method) => {
      const wrapper = await mountReportThread(async () => listResponse(), { method })
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      const config = continueReportConfig(method)
      expect(wrapper.get('[data-testid="follow-up-panel"]').text()).toContain(config.openQuestionsHeading)
      expect(wrapper.find('[data-testid="follow-up-browse-works"]').exists()).toBe(config.showFocusWorks)
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('opens Continue report from a finished %s report with gaps', async (method) => {
      const wrapper = await mountReportThread(async () => listResponse(), { method })
      await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-panel-toggle"]').attributes('aria-expanded')).toBe('true')
      expect(wrapper.get('[data-testid="follow-up-panel"]').text()).toContain('gap one')
      expect(wrapper.find('[data-testid="follow-up-browse-works"]').exists()).toBe(
        continueReportConfig(method).showFocusWorks,
      )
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

    it.each(METHOD_ORDER)('keeps a finished %s run on the shared report and flow surfaces', async (method) => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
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
                payload: {
                  job_id: 'job-1', exports: {}, method,
                  open_questions: ['Which edition?'],
                },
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
      if (methodShowsPlan(method)) {
        expect(wrapper.find('[data-testid="research-flow-collapsed-plan"]').exists()).toBe(true)
      } else {
        expect(wrapper.find('[data-testid="research-flow-collapsed-plan"]').exists()).toBe(false)
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(false)
        expect(wrapper.text()).not.toContain('Research plan')
        expect(wrapper.get('[data-testid="research-flow-collapsed-write"]').text()).toContain('1.')
        expect(wrapper.get('[data-testid="research-flow-collapsed-review"]').text()).toContain('2.')
      }
      expect(wrapper.find('[data-testid="research-report-gaps-pointer"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-report-still-open"]').exists()).toBe(true)
      const flow = wrapper.get('[data-testid="research-flow-area"]').element
      const report = wrapper.get('[data-testid="research-report"]').element
      expect(Boolean(flow.compareDocumentPosition(report) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('keeps a %s follow-up working flow below the previous answer and the new question', async (method) => {
      stubStorage()
      let releaseFollowUp: ((value: Response) => void) | undefined
      let followUpPosted = false
      let followUpDone = false
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          const body = JSON.parse(String(init?.body ?? '{}')) as { follow_up_of?: string }
          if (body.follow_up_of) {
            followUpPosted = true
            return new Promise<Response>((resolve) => {
              releaseFollowUp = resolve
            })
          }
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-2') {
          return new Response(JSON.stringify({
            id: 'job-2', question: 'And the later edition?', state: followUpDone ? 'done' : 'planning',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return sse([{ event: 'done', data: JSON.stringify({ job_id: 'job-1', state: 'done' }) }])
        }
        if (target.includes('/v1/research/job-2/events')) {
          if (!followUpDone) {
            return new Response(new ReadableStream({ start() {} }), {
              status: 200,
              headers: { 'Content-Type': 'text/event-stream' },
            })
          }
          return sse([{ event: 'done', data: JSON.stringify({ job_id: 'job-2', state: 'done' }) }])
        }
        if (target.includes('/v1/conversations/c1')) {
          const messages: unknown[] = [
            { id: 'm1', role: 'user', content: 'What does the corpus say?', created_at: '2026-01-01T00:01:00Z' },
            {
              id: 'm2', role: 'assistant', content: 'An answer [1].', kind: 'research_report',
              citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
              payload: {
                job_id: 'job-1', exports: {}, method,
                open_questions: ['Which edition?'],
              },
              created_at: '2026-01-01T00:02:00Z',
            },
          ]
          if (followUpPosted) {
            messages.push({
              id: 'm3', role: 'user', content: 'And the later edition?',
              created_at: '2026-01-01T00:03:00Z',
            })
          }
          if (followUpDone) {
            messages.push({
              id: 'm4', role: 'assistant', content: 'The later edition agrees [1].', kind: 'research_report',
              citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
              payload: {
                job_id: 'job-2', exports: {}, method,
                open_questions: ['Which printing?'],
              },
              created_at: '2026-01-01T00:04:00Z',
            })
          }
          return new Response(JSON.stringify({
            id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z',
            messages,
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
        expect(wrapper.get('[data-testid="composer-dock"] button[type="submit"]').attributes('aria-label')).toBe(
          methodShowsPlan(method) ? 'Research' : 'Retrieval',
        )
      }, { timeout: 6000 })
      if (wrapper.find('[data-testid="follow-up-save-close"]').exists()) {
        await wrapper.get('[data-testid="follow-up-save-close"]').trigger('click')
        await flushPromises()
      }

      await wrapper.get('[data-testid="composer-dock"] textarea').setValue('And the later edition?')
      await wrapper.get('[data-testid="composer-dock"] form').trigger('submit')
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain('And the later edition?')
        expect(wrapper.find('[data-testid="research-flow-area"]').exists()).toBe(true)
      })

      const previousReport = wrapper.get('[data-testid="research-report"]').element
      const followUpPrompt = wrapper.findAll('.is-user').find((node) => node.text().includes('And the later edition?'))
      expect(followUpPrompt).toBeDefined()
      const runningFlow = wrapper.get('[data-testid="research-flow-area"]').element
      expect(Boolean(previousReport.compareDocumentPosition(runningFlow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      expect(Boolean(followUpPrompt!.element.compareDocumentPosition(runningFlow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)

      releaseFollowUp?.(new Response(JSON.stringify({
        id: 'job-2', question: 'And the later edition?', state: 'planning',
        method, conversation_id: 'c1', plan: {},
      }), { status: 201, headers: { 'Content-Type': 'application/json' } }))
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-flow-area"]').attributes('data-job-id')).toBe('job-2')
      })
      const plannedFlow = wrapper.get('[data-testid="research-flow-area"]').element
      expect(Boolean(previousReport.compareDocumentPosition(plannedFlow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      expect(Boolean(followUpPrompt!.element.compareDocumentPosition(plannedFlow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)

      followUpDone = true
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('keeps a finished %s follow-up flow between the previous answer and the new answer', async (method) => {
      stubStorage()
      let followUpPosted = false
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          const body = JSON.parse(String(init?.body ?? '{}')) as { follow_up_of?: string }
          if (body.follow_up_of) {
            followUpPosted = true
            return new Response(JSON.stringify({
              id: 'job-2', question: 'And the later edition?', state: 'done',
              method, conversation_id: 'c1', plan: {},
            }), { status: 201, headers: { 'Content-Type': 'application/json' } })
          }
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-2') {
          return new Response(JSON.stringify({
            id: 'job-2', question: 'And the later edition?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) {
          return sse([{ event: 'done', data: JSON.stringify({ job_id: 'job-1', state: 'done' }) }])
        }
        if (target.includes('/v1/research/job-2/events')) {
          return sse([{ event: 'done', data: JSON.stringify({ job_id: 'job-2', state: 'done' }) }])
        }
        if (target.includes('/v1/conversations/c1')) {
          const messages: unknown[] = [
            { id: 'm1', role: 'user', content: 'What does the corpus say?', created_at: '2026-01-01T00:01:00Z' },
            {
              id: 'm2', role: 'assistant', content: 'An answer [1].', kind: 'research_report',
              citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
              payload: { job_id: 'job-1', exports: {}, method },
              created_at: '2026-01-01T00:02:00Z',
            },
          ]
          if (followUpPosted) {
            messages.push({
              id: 'm3', role: 'user', content: 'And the later edition?',
              created_at: '2026-01-01T00:03:00Z',
            })
            messages.push({
              id: 'm4', role: 'assistant', content: 'The later edition agrees [1].', kind: 'research_report',
              citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
              payload: { job_id: 'job-2', exports: {}, method },
              created_at: '2026-01-01T00:04:00Z',
            })
          }
          return new Response(JSON.stringify({
            id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z',
            messages,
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
        expect(wrapper.get('[data-testid="composer-dock"] button[type="submit"]').attributes('aria-label')).toBe(
          methodShowsPlan(method) ? 'Research' : 'Retrieval',
        )
      }, { timeout: 6000 })
      if (wrapper.find('[data-testid="follow-up-save-close"]').exists()) {
        await wrapper.get('[data-testid="follow-up-save-close"]').trigger('click')
        await flushPromises()
      }
      await wrapper.get('[data-testid="composer-dock"] textarea').setValue('And the later edition?')
      await wrapper.get('[data-testid="composer-dock"] form').trigger('submit')
      await vi.waitFor(() => {
        expect(wrapper.findAll('[data-testid="research-report"]').length).toBe(2)
      }, { timeout: 6000 })
      const reports = wrapper.findAll('[data-testid="research-report"]')
      const flow = wrapper.get('[data-testid="research-flow-area"]').element
      expect(Boolean(reports[0]!.element.compareDocumentPosition(flow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      expect(Boolean(flow.compareDocumentPosition(reports[1]!.element) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('draws a historical %s plan turn only when the method has a plan', async (method) => {
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target.startsWith('/v1/facets')) return facetsResponse()
        if (target === '/v1/research/job-1') {
          return new Response(JSON.stringify({
            id: 'job-1', question: 'What does the corpus say?', state: 'done',
            method, conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-1/events')) return sse([])
        if (target.includes('/v1/conversations/c1')) {
          return new Response(JSON.stringify({
            id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z',
            messages: [
              { id: 'm0', role: 'user', content: 'What does the corpus say?', created_at: '2026-01-01T00:00:00Z' },
              {
                id: 'm1', role: 'assistant', content: '', kind: 'research_plan',
                payload: {
                  job_id: 'job-1', question: 'What does the corpus say?', method,
                  sub_questions: [], concepts: [], works: [],
                },
                created_at: '2026-01-01T00:00:01Z',
              },
              {
                id: 'm2', role: 'assistant', content: 'An answer [1].', kind: 'research_report',
                citations: [{ n: 1, document_id: 42, title: 'A Work', quote: 'q' }],
                payload: { job_id: 'job-1', exports: {}, method },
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
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })
      if (methodShowsPlan(method)) {
        expect(
          wrapper.find('[data-testid="research-plan"]').exists()
            || wrapper.find('[data-testid="research-flow-collapsed-plan"]').exists(),
        ).toBe(true)
      } else {
        expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(false)
        expect(wrapper.find('[data-testid="research-flow-collapsed-plan"]').exists()).toBe(false)
        expect(wrapper.text()).not.toContain('Research plan')
      }
      wrapper.unmount()
    })

    it.each(METHOD_ORDER)('uses the %s follow-up placeholder after a report', async (method) => {
      const wrapper = await mountReportThread(async () => listResponse(), { method })
      expect(wrapper.get('textarea[placeholder]').attributes('placeholder')).toBe(
        shippedMethod(method)!.followUpPlaceholder,
      )
      wrapper.unmount()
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
      const flow = wrapper.get('[data-testid="research-flow-area"]').element
      const report = wrapper.get('[data-testid="research-report"]').element
      expect(Boolean(flow.compareDocumentPosition(report) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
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
      expect(wrapper.find('[data-testid="research-report-revisions"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-progress"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-report-revision"]').exists()).toBe(false)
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
        expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
      })
      expect(wrapper.find('[data-testid="research-progress"]').exists()).toBe(false)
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
        expect(wrapper.find('[data-testid="research-progress-failed"]').exists()).toBe(true)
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

    it('enables the continue panel by default and locks it in Clarify', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      expect(wrapper.get('[data-testid="follow-up-action-further"]').attributes('aria-checked')).toBe('true')
      const toggle = wrapper.get('[data-testid="follow-up-panel-toggle"]')
      expect(toggle.attributes('aria-disabled')).toBeUndefined()
      await toggle.trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-panel-toggle"]').attributes('aria-expanded')).toBe('true')
      expect(wrapper.findAll('[data-testid="follow-up-panel"] [data-testid="research-report-open-question"]')).toHaveLength(4)

      await wrapper.get('[data-testid="follow-up-action-clarify"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-panel-toggle"]').attributes('aria-disabled')).toBe('true')
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('pointermove')
      await new Promise((resolve) => setTimeout(resolve, 60))
      await flushPromises()
      const tip = document.body.querySelector('[data-testid="follow-up-panel-disabled-tip"]')?.textContent ?? ''
      expect(tip).toContain('Clarify only asks a question about the report')
      expect(tip).toContain('switch to Research more')

      await wrapper.get('[data-testid="follow-up-action-further"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-panel-toggle"]').attributes('aria-disabled')).toBeUndefined()
      wrapper.unmount()
    })

    it('opens Continue report from an open-question card and syncs selected gaps with Clarify', async () => {
      let posted: Record<string, unknown> | undefined
      const wrapper = await mountReportThread(async (target, init) => {
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = JSON.parse(String(init?.body)) as Record<string, unknown>
          return new Response(JSON.stringify({
            id: 'job-2', question: 'Follow-up', state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) return sse([])
        return listResponse()
      }, {
        contradictions: [
          { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Scale' },
          { claim_a: 'It grew.', evidence_a: 1, claim_b: 'It shrank.', evidence_b: 2, note: 'Scope' },
        ],
      })

      await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-panel-toggle"]').attributes('aria-expanded')).toBe('true')

      await wrapper.get('[data-testid="follow-up-panel"] [data-testid="research-report-disagreement"]').trigger('click')
      await flushPromises()

      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      expect((clarify.element as HTMLButtonElement).disabled).toBe(true)

      const aimText = 'Resolve the disagreement over Scale: It rose. (against It fell.)'
      expect(
        wrapper.get('[data-testid="research-report-aims-summary"]').text(),
      ).toContain('1 selected')

      await wrapper.get('[data-testid="follow-up-panel"] [data-testid="research-report-open-question"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="research-report-aims-summary"]').text()).toContain('1 disagreement')
      expect(wrapper.get('[data-testid="research-report-aims-summary"]').text()).toContain('1 open')
      expect(wrapper.find('[data-testid="research-report-gaps-pointer"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="research-report-still-open"]').text()).toContain('Still open')

      await wrapper.get('form').trigger('submit')
      await vi.waitFor(() => expect(posted).toBeDefined())
      expect(String(posted!.question)).toContain('Resolve these disagreements from the earlier report:')
      expect(String(posted!.question)).toContain('Please address these open questions:')
      expect(String(posted!.question)).toContain(aimText)
      expect(String(posted!.question)).toContain('- gap one')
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

    it('opens the same source dialog from the pinned question and the report', async () => {
      const wrapper = await mountReportThread(async () => listResponse())

      const triggers = wrapper.findAll('[data-testid="view-sources-button"]')
      expect(triggers.length).toBeGreaterThan(1)
      const pinned = wrapper.get('[data-testid="research-question"]').find('[data-testid="view-sources-button"]')
      expect(pinned.exists()).toBe(true)

      await pinned.trigger('click')
      await flushPromises()
      let modal = document.body.querySelector('[data-testid="sources-modal"]')
      expect(modal?.textContent).toContain('A Cited Book')
      document.body.querySelector<HTMLButtonElement>('[data-testid="sources-modal-close"]')?.click()
      await flushPromises()
      expect(document.body.querySelector('[data-testid="sources-modal"]')).toBeNull()

      const inReport = wrapper.get('[data-testid="research-report"]').find('[data-testid="view-sources-button"]')
      expect(inReport.exists()).toBe(true)
      await inReport.trigger('click')
      await flushPromises()
      modal = document.body.querySelector('[data-testid="sources-modal"]')
      expect(modal).not.toBeNull()
      expect(modal?.textContent).toContain('A Cited Book')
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
      expect(banner.findAll('li').length).toBeGreaterThan(0)
      expect(banner.text()).toContain('Where does the mechanism sit?')
      wrapper.unmount()
    })

    it('shows a literature-review continue prompt as bullets and opens the working flow below it', async () => {
      const asked = [
        'Resolve these disagreements from the earlier report:',
        '- Resolve the disagreement over Scale: It rose. (against It fell.)',
        '',
        'Please address these open questions:',
        '- gap one',
      ].join('\n')
      let posted = false
      stubStorage()
      vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
        const target = String(url)
        if (target.startsWith('/v1/runtime')) return runtimeResponse()
        if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
          posted = true
          return new Response(JSON.stringify({
            id: 'job-2', question: asked, state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 201, headers: { 'Content-Type': 'application/json' } })
        }
        if (target === '/v1/research/job-2') {
          return new Response(JSON.stringify({
            id: 'job-2', question: asked, state: 'planning',
            method: 'literature-review', conversation_id: 'c1', plan: {},
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        if (target.includes('/v1/research/job-2/events')) {
          return new Response(new ReadableStream({ start() {} }), {
            status: 200,
            headers: { 'Content-Type': 'text/event-stream' },
          })
        }
        if (target.includes('/v1/conversations/c1')) {
          const thread = JSON.parse(await reportThread(1, {
            contradictions: [
              { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Scale' },
            ],
          }).text()) as { messages: unknown[] }
          if (posted) {
            thread.messages.push({
              id: 'm-follow',
              role: 'user',
              content: asked,
              created_at: '2026-01-01T00:06:00Z',
            })
          }
          return new Response(JSON.stringify(thread), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      }))
      const wrapper = await mountChat()
      await router.push({ path: '/', query: { conversation_id: 'c1' } })
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
      })

      await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="follow-up-panel"] [data-testid="research-report-disagreement"]').trigger('click')
      await wrapper.get('[data-testid="follow-up-panel"] [data-testid="research-report-open-question"]').trigger('click')
      await flushPromises()
      await wrapper.get('form').trigger('submit')
      await vi.waitFor(() => {
        expect(wrapper.get('[data-testid="research-flow-area"]').attributes('data-job-id')).toBe('job-2')
      })

      const bubble = wrapper.findAll('.is-user').find((node) => node.find('[data-testid="continue-prompt"]').exists())
      expect(bubble).toBeDefined()
      expect(bubble!.get('[data-testid="continue-prompt"]').text()).toContain(
        'Resolve these disagreements from the earlier report:',
      )
      expect(bubble!.get('[data-testid="continue-prompt"]').text()).toContain(
        'Please address these open questions:',
      )
      expect(bubble!.findAll('[data-testid="continue-prompt"] li').map((item) => item.text())).toEqual([
        'Resolve the disagreement over Scale: It rose. (against It fell.)',
        'gap one',
      ])
      expect(bubble!.find('[data-testid="follow-up-asked"]').exists()).toBe(false)

      const flow = wrapper.get('[data-testid="research-flow-area"]').element
      const prompt = bubble!.element
      expect(Boolean(prompt.compareDocumentPosition(flow) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
      wrapper.unmount()
    })

    it('does not mark a first report as a continuation', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('offers the thread export rail once a report has completed', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)
      const rail = wrapper.get('[data-testid="export-rail"]')
      expect(rail.findAll('button')).toHaveLength(3)
      wrapper.unmount()
    })

    it('keeps no compile button in the composer', async () => {
      const wrapper = await mountReportThread(async () => listResponse(), {}, 2)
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

    it('fills only the selected half and puts Research more first', async () => {
      const wrapper = await mountReportThread(async () => listResponse())
      const clarify = wrapper.get('[data-testid="follow-up-action-clarify"]')
      const further = wrapper.get('[data-testid="follow-up-action-further"]')
      expect(
        further.element.compareDocumentPosition(clarify.element) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy()
      expect(further.classes()).toContain('bg-primary')
      expect(clarify.classes()).not.toContain('bg-primary')
      expect(clarify.classes()).toContain('text-muted-foreground')

      await clarify.trigger('click')
      expect(clarify.classes()).toContain('bg-primary')
      expect(further.classes()).not.toContain('bg-primary')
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

      wrapper.unmount()
    })

    it('keeps the export rail after the thread is compiled', async () => {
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
      expect(wrapper.find('[data-testid="export-rail"]').exists()).toBe(true)
      const question = wrapper.get('[data-testid="research-question"]')
      expect(question.text()).toContain('First?')
      expect(question.text()).not.toContain('And then?')
      wrapper.unmount()
    })

    it('names the round each source was added on in the thread source list', async () => {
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
      await wrapper.get('[data-testid="view-sources-button"]').trigger('click')
      await flushPromises()
      const rounds = [...document.body.querySelectorAll('[data-testid="sources-modal-round"]')]
      expect(rounds.map((round) => round.getAttribute('data-round'))).toEqual(['1', '2'])
      expect(rounds[0]?.textContent).toContain('Round one')
      expect(rounds[0]?.textContent).toContain('A Cited Book')
      expect(rounds[1]?.textContent).toContain('Round two')
      expect(rounds[1]?.textContent).toContain('Another Work')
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

    it('offers an only-focus-on-these-works switch once a work is added', async () => {
      const wrapper = await mountReportThread(async (target) => {
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'A Pinned Work', kind: 'book' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      expect(wrapper.find('[data-testid="follow-up-focus-only"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="follow-up-browse-works"]').text()).toBe('Search for more focus works')
      await wrapper.get('[data-testid="follow-up-browse-works"]').trigger('click')
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="document-card-focus"]').exists()).toBe(true)
      expect(wrapper.get('[data-testid="source-slot"]').element as HTMLElement).toBeTruthy()
      expect(wrapper.get('[data-testid="follow-up-panel-overlay"]').classes()).toContain('lg:right-[var(--continue-overlay-right,0px)]')
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="follow-up-focus-work"]').text()).toContain('A Pinned Work')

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
      const wrapper = await mountReportThread(async (target) => {
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'A Pinned Work', kind: 'book' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="follow-up-browse-works"]').trigger('click')
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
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
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'A Pinned Work', kind: 'book' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })

      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="follow-up-browse-works"]').trigger('click')
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()
      const toggle = () => wrapper.get('[data-testid="follow-up-focus-only"]')
      await toggle().trigger('click')
      await flushPromises()
      expect(toggle().attributes('aria-checked')).toBe('true')

      await wrapper.find('[data-testid="follow-up-action-further"]')?.trigger('click')
      await wrapper.get('[data-testid="follow-up-save-close"]').trigger('click')
      await flushPromises()
      await wrapper.get('textarea[placeholder*="follow-up"]').setValue('And then?')
      await wrapper.get('form').trigger('submit')
      await flushPromises()

      expect(posted).toBeDefined()
      expect(posted!.focus_only).toBe(true)
      wrapper.unmount()
    })

    it('switches to research further when the reader adds a work', async () => {
      const wrapper = await mountReportThread(async (target) => {
        if (target.startsWith('/v1/documents')) {
          return new Response(JSON.stringify({
            documents: [{ id: 7, title: 'A Pinned Work', kind: 'book' }],
            total: 1,
            page: 1,
          }), { status: 200, headers: { 'Content-Type': 'application/json' } })
        }
        return listResponse()
      })

      const further = wrapper.find('[data-testid="follow-up-action-further"]')
      await further?.trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
      await flushPromises()

      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="document-card-focus"]').exists()).toBe(true)
      })
      await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
      await flushPromises()

      expect(wrapper.get('[data-testid="follow-up-panel"]').text()).toContain('A Pinned Work')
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

      await wrapper.get('[data-testid="follow-up-action-clarify"]').trigger('click')
      await flushPromises()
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
      await wrapper.get('[data-testid="follow-up-action-clarify"]').trigger('click')
      await flushPromises()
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
      await wrapper.get('[data-testid="follow-up-action-clarify"]').trigger('click')
      await flushPromises()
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

  it('closes the continue panel from save and close and keeps the staged gaps', async () => {
    const wrapper = await mountReportThread(async () => listResponse())
    await wrapper.get('[data-testid="follow-up-panel-toggle"]').trigger('click')
    await flushPromises()
    const question = wrapper.get('[data-testid="follow-up-panel"] [data-testid="research-report-open-question"]')
    await question.trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="follow-up-save-close"]').text()).toBe('Save and close')
    await wrapper.get('[data-testid="follow-up-save-close"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="follow-up-panel-body"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="follow-up-staged-chip"]').text()).toContain('1 open question selected')
    expect(wrapper.get('[data-testid="follow-up-staged-summary"]').text()).toContain(
      '1 open question selected for the next research turn',
    )
    wrapper.unmount()
  })
})
