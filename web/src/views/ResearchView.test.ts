// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchView from './ResearchView.vue'

const plan = {
  version: 'v1',
  method: 'literature-review',
  sub_questions: [
    { id: 'q1', text: 'One?', queries: ['one'] },
    { id: 'q2', text: 'Two?', queries: ['two'] },
    { id: 'q3', text: 'Three?', queries: ['three'] },
  ],
  concepts: [{ id: 'c1', term: 'value', kind: 'concept' }],
  relations: [],
}

const job = {
  id: '11111111-1111-1111-1111-111111111111',
  question: 'How did the term change?',
  state: 'awaiting_review',
  method: 'literature-review',
  plan,
}

const summary = {
  id: job.id,
  question: job.question,
  state: job.state,
  method: job.method,
  updated_at: '2026-12-05T12:00:00Z',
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

describe('ResearchView', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', mockFetch({}))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('opens a job and shows its state and plan', async () => {
    vi.stubGlobal(
      'fetch',
      mockFetch({
        'GET /v1/research/methods': { methods: [{ name: 'literature-review' }] },
        'GET /v1/research': { jobs: [summary] },
        [`GET /v1/research/${job.id}`]: job,
      }),
    )
    const wrapper = mount(ResearchView)
    await flushPromises()
    expect(wrapper.text()).toContain('How did the term change?')
    const open = wrapper.findAll('button').find((b) => b.text() === 'Open')
    await open?.trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="research-state"]').text()).toContain('awaiting_review')
  })

  it('renders the empty state and refuses an empty question', async () => {
    const wrapper = mount(ResearchView)
    await flushPromises()
    expect(wrapper.text()).toContain('No research jobs yet.')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Enter a research question.')
  })

  it('reorders a sub-question with the move buttons', async () => {
    vi.stubGlobal(
      'fetch',
      mockFetch({
        'GET /v1/research/methods': { methods: [{ name: 'literature-review' }] },
        'GET /v1/research': { jobs: [summary] },
        [`GET /v1/research/${job.id}`]: job,
      }),
    )
    const wrapper = mount(ResearchView)
    await flushPromises()
    await wrapper.findAll('button').find((b) => b.text() === 'Open')?.trigger('click')
    await flushPromises()
    const before = wrapper.findAll('input[id^="sub-"]')
    expect((before[0].element as HTMLInputElement).value).toBe('One?')
    const down = wrapper.findAll('button').filter((b) => b.text() === 'Move down')
    await down[0].trigger('click')
    const after = wrapper.findAll('input[id^="sub-"]')
    expect((after[0].element as HTMLInputElement).value).toBe('Two?')
  })
})
