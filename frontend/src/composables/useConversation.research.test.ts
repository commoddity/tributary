// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import { useConversation } from '@/composables/useConversation'

vi.mock('vue-router', () => ({
  useRoute: () => ({ query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))

const planTurn = {
  id: 'm-plan',
  role: 'assistant',
  content: 'Here is the plan.',
  created_at: '2026-12-05T12:00:00Z',
  kind: 'research_plan',
  payload: {
    job_id: 'job-1',
    state: 'awaiting_review',
    method: 'literature-review',
    sub_questions: [{ id: 'sq1', text: 'Which chapters?', queries: ['chapters'] }],
    concepts: [{ term: 'underdevelopment', kind: 'concept' }],
    relations: [],
  },
  citations: [],
}

const reportTurn = {
  id: 'm-report',
  role: 'assistant',
  content: 'The term narrowed [1].',
  created_at: '2026-12-05T12:05:00Z',
  kind: 'research_report',
  payload: {
    job_id: 'job-1',
    summary: 'It narrowed.',
    exports: { markdown: '/v1/research/job-1/export.md' },
    sections: [],
    contradictions: [],
    open_questions: [],
  },
  citations: [{ n: 1, quote: 'The term narrowed.', title: 'River Notes' }],
}

function mockFetch(routes: Record<string, unknown>) {
  return vi.fn(async (url: string, init?: RequestInit) => {
    const key = `${init?.method ?? 'GET'} ${url.split('?')[0]}`
    const body = routes[key]
    if (body === undefined) {
      return new Response(JSON.stringify({ error: 'not_found', message: 'missing' }), { status: 404 })
    }
    return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
}

describe('useConversation research turns', () => {
  it('keeps the kind and payload of a research turn when a conversation loads', async () => {
    vi.stubGlobal(
      'fetch',
      mockFetch({
        'GET /v1/conversations/conv-1': {
          id: 'conv-1',
          created_at: '2026-12-05T12:00:00Z',
          updated_at: '2026-12-05T12:05:00Z',
          messages: [planTurn, reportTurn],
        },
      }),
    )
    const chat = useConversation()
    await chat.loadConversation('conv-1')
    await flushPromises()
    const kinds = chat.messages.value.map((m) => m.kind)
    expect(kinds).toEqual(['research_plan', 'research_report'])
    expect(chat.messages.value[0]?.payload?.job_id).toBe('job-1')
    expect(chat.messages.value[1]?.citations).toHaveLength(1)
    vi.unstubAllGlobals()
  })
})
