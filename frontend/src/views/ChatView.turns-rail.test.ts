// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useBrowseState } from '@/composables/useBrowseState'
import { useSourcePane } from '@/composables/useSourcePane'
import { setToken } from '@/lib/api'
import { METHOD_ORDER, methodShowsPlan } from '@/lib/method-label'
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

function json(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
}

const plan = {
  job_id: 'job-1',
  question: 'One argument or two mechanisms?',
  state: 'awaiting_review',
  version: 'v1',
  method: 'literature-review',
  sub_questions: [{ id: 'sq1', text: 'How was the colonial economy structured?', rationale: 'Finds the passage.' }],
  concepts: [{ term: 'colonial extraction', kind: 'concept' }],
  relations: [],
}

const followPlan = {
  ...plan,
  job_id: 'job-2',
  question: 'What did independence change?',
}

function conversation(messages: unknown[]) {
  return json({
    id: 'c1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-02T00:00:00Z',
    messages,
  })
}

function stubThread(messages: unknown[], jobId: string, state: string, method = 'literature-review') {
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    const target = String(url)
    if (target.startsWith('/v1/runtime')) return json({ chat: { mode: 'live', ready: true } })
    if (target.startsWith('/v1/facets')) {
      return json({
        topics: [],
        sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }],
        kinds: [{ kind: 'book', count: 1 }],
        dates: [],
        counts: { documents: 1, journalism: 0 },
      })
    }
    if (target === `/v1/research/${jobId}`) {
      return json({
        id: jobId,
        question: plan.question,
        state,
        method,
        conversation_id: 'c1',
        plan: {},
      })
    }
    if (target.includes(`/v1/research/${jobId}/events`)) {
      return new Response('', { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
    }
    if (target.includes('/v1/conversations/c1')) return conversation(messages)
    return json({ conversations: [{ id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z' }] })
  }))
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

describe('ChatView turn rail', () => {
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

  it('hides the rail while the first turn is still on its plan', async () => {
    stubStorage()
    stubThread([
      { id: 'm0', role: 'user', content: plan.question, created_at: '2026-01-01T00:00:00Z' },
      { id: 'm1', role: 'assistant', content: '', kind: 'research_plan', payload: plan, created_at: '2026-01-01T00:00:01Z' },
    ], 'job-1', 'awaiting_review')

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.find('[data-testid="research-plan-modify-toggle"]').exists()).toBe(true)
    })
    expect(wrapper.find('[data-testid="turns-navigator"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('fades the rail in after a single finished turn, which has a plan and a report', async () => {
    stubStorage()
    stubThread([
      { id: 'm0', role: 'user', content: plan.question, created_at: '2026-01-01T00:00:00Z' },
      { id: 'm1', role: 'assistant', content: '', kind: 'research_plan', payload: plan, created_at: '2026-01-01T00:00:01Z' },
      {
        id: 'm2',
        role: 'assistant',
        content: 'It narrowed [1].',
        kind: 'research_report',
        payload: { job_id: 'job-1', question: plan.question, exports: {} },
        created_at: '2026-01-01T00:05:00Z',
      },
    ], 'job-1', 'done')

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
    })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.findAll('[data-testid="turns-navigator-line"]')).toHaveLength(2)
    await flushPromises()
    expect(wrapper.get('[data-testid="turns-navigator"]').classes()).toContain('opacity-100')
    wrapper.unmount()
  })

  it.each(METHOD_ORDER)('lists the plan line on a finished %s turn only when the method has a plan', async (method) => {
    stubStorage()
    stubThread([
      { id: 'm0', role: 'user', content: 'What does the corpus say?', created_at: '2026-01-01T00:00:00Z' },
      {
        id: 'm1',
        role: 'assistant',
        content: '',
        kind: 'research_plan',
        payload: { ...plan, question: 'What does the corpus say?', method },
        created_at: '2026-01-01T00:00:01Z',
      },
      {
        id: 'm2',
        role: 'assistant',
        content: 'An answer [1].',
        kind: 'research_report',
        payload: {
          job_id: 'job-1',
          question: 'What does the corpus say?',
          method,
          exports: {},
        },
        created_at: '2026-01-01T00:05:00Z',
      },
    ], 'job-1', 'done', method)

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
    })
    const labels = wrapper.findAll('[data-testid="turns-navigator-line"]').map((line) => line.attributes('data-label'))
    if (methodShowsPlan(method)) {
      expect(labels).toEqual(['Research plan', 'Research report'])
    } else {
      expect(labels).toEqual(['Research report'])
      expect(wrapper.text()).not.toContain('Research plan')
    }
    wrapper.unmount()
  })

  it('keeps the rail visible while a later turn is still running, and counts that turn', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      if (target.startsWith('/v1/runtime')) return json({ chat: { mode: 'live', ready: true } })
      if (target.startsWith('/v1/facets')) {
        return json({
          topics: [],
          sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }],
          kinds: [{ kind: 'book', count: 1 }],
          dates: [],
          counts: { documents: 1, journalism: 0 },
        })
      }
      if (target === '/v1/research' && (init?.method ?? 'GET') === 'POST') {
        return new Response(JSON.stringify({
          id: 'job-2',
          question: followPlan.question,
          state: 'planning',
          method: 'literature-review',
          conversation_id: 'c1',
          plan: {},
        }), { status: 201, headers: { 'Content-Type': 'application/json' } })
      }
      if (target === '/v1/research/job-2') {
        return json({
          id: 'job-2',
          question: followPlan.question,
          state: 'planning',
          method: 'literature-review',
          conversation_id: 'c1',
          plan: {},
        })
      }
      if (target.includes('/v1/research/job-2/events')) {
        return new Response(new ReadableStream({ start() {} }), {
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
        })
      }
      if (target.includes('/v1/conversations/c1')) {
        return conversation([
          { id: 'm0', role: 'user', content: plan.question, created_at: '2026-01-01T00:00:00Z' },
          { id: 'm1', role: 'assistant', content: '', kind: 'research_plan', payload: plan, created_at: '2026-01-01T00:00:01Z' },
          {
            id: 'm2',
            role: 'assistant',
            content: 'It narrowed [1].',
            kind: 'research_report',
            payload: { job_id: 'job-1', question: plan.question, method: 'literature-review', exports: {} },
            created_at: '2026-01-01T00:05:00Z',
          },
        ])
      }
      return json({ conversations: [{ id: 'c1', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z' }] })
    }))

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.find('[data-testid="research-report"]').exists()).toBe(true)
    })
    await wrapper.get('[data-testid="composer-dock"] textarea').setValue(followPlan.question)
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => {
      expect(wrapper.get('[data-testid="research-flow-area"]').attributes('data-job-id')).toBe('job-2')
    })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.findAll('[data-testid="turns-navigator-line"]').length).toBeGreaterThanOrEqual(4)
    wrapper.unmount()
  })

  it('anchors a follow-up that wrote no plan so its plan line can scroll there', async () => {
    stubStorage()
    stubThread([
      { id: 'm0', role: 'user', content: plan.question, created_at: '2026-01-01T00:00:00Z' },
      { id: 'm1', role: 'assistant', content: '', kind: 'research_plan', payload: plan, created_at: '2026-01-01T00:00:01Z' },
      {
        id: 'm2',
        role: 'assistant',
        content: 'It narrowed [1].',
        kind: 'research_report',
        payload: { job_id: 'job-1', question: plan.question, exports: {} },
        created_at: '2026-01-01T00:05:00Z',
      },
      { id: 'm3', role: 'user', content: followPlan.question, created_at: '2026-01-01T00:06:00Z' },
      {
        id: 'm4',
        role: 'assistant',
        content: 'Independence rewired it [1].',
        kind: 'research_report',
        payload: { job_id: 'job-2', question: followPlan.question, exports: {} },
        created_at: '2026-01-01T00:10:00Z',
      },
    ], 'job-2', 'done')

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.findAll('[data-testid="research-report"]').length).toBe(2)
    })
    expect(wrapper.find('#phase-job-2-plan').exists()).toBe(false)
    expect(wrapper.find('#phase-job-2-start').exists()).toBe(true)
    expect(wrapper.get('#phase-job-2-start').text()).toContain(followPlan.question)
    wrapper.unmount()
  })

  it('fades the rail in once a later turn finishes its report', async () => {
    stubStorage()
    stubThread([
      { id: 'm0', role: 'user', content: plan.question, created_at: '2026-01-01T00:00:00Z' },
      { id: 'm1', role: 'assistant', content: '', kind: 'research_plan', payload: plan, created_at: '2026-01-01T00:00:01Z' },
      {
        id: 'm2',
        role: 'assistant',
        content: 'It narrowed [1].',
        kind: 'research_report',
        payload: { job_id: 'job-1', question: plan.question, exports: {} },
        created_at: '2026-01-01T00:05:00Z',
      },
      { id: 'm3', role: 'user', content: followPlan.question, created_at: '2026-01-01T00:06:00Z' },
      { id: 'm4', role: 'assistant', content: '', kind: 'research_plan', payload: followPlan, created_at: '2026-01-01T00:06:01Z' },
      {
        id: 'm5',
        role: 'assistant',
        content: 'Independence rewired it [1].',
        kind: 'research_report',
        payload: { job_id: 'job-2', question: followPlan.question, exports: {} },
        created_at: '2026-01-01T00:10:00Z',
      },
    ], 'job-2', 'done')

    const wrapper = await mountChat()
    await router.push({ path: '/', query: { conversation_id: 'c1' } })
    await vi.waitFor(() => {
      expect(wrapper.findAll('[data-testid="research-report"]').length).toBe(2)
    })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.classes()).toContain('transition-[left,opacity]')
    expect(rail.classes()).toContain('duration-500')
    await flushPromises()
    expect(wrapper.get('[data-testid="turns-navigator"]').classes()).toContain('opacity-100')
    wrapper.unmount()
  })
})
