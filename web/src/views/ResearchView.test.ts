// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import ResearchView from './ResearchView.vue'

const summary = {
  id: 'job-1',
  question: 'How does Rodney explain colonial extraction?',
  state: 'harvesting',
  method: 'literature-review',
  updated_at: '2026-12-05T12:00:00Z',
  conversation_id: 'conv-1',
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

const push = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push }),
}))

describe('ResearchView', () => {
  it('lists past jobs with a readable state, not the raw one', async () => {
    vi.stubGlobal('fetch', mockFetch({ 'GET /v1/research': { jobs: [summary] } }))
    const wrapper = mount(ResearchView)
    await flushPromises()
    expect(wrapper.text()).toContain('How does Rodney explain colonial extraction?')
    expect(wrapper.text()).toContain('Reading the corpus')
    expect(wrapper.text()).not.toContain('harvesting')
    vi.unstubAllGlobals()
  })

  it('opens the conversation a job belongs to', async () => {
    vi.stubGlobal('fetch', mockFetch({ 'GET /v1/research': { jobs: [summary] } }))
    const wrapper = mount(ResearchView)
    await flushPromises()
    await wrapper.get('button').trigger('click')
    expect(push).toHaveBeenCalledWith({ path: '/', query: { conversation_id: 'conv-1' } })
    vi.unstubAllGlobals()
  })

  it('says how to start research when there is none', async () => {
    vi.stubGlobal('fetch', mockFetch({ 'GET /v1/research': { jobs: [] } }))
    const wrapper = mount(ResearchView)
    await flushPromises()
    expect(wrapper.text()).toContain('switch the composer to Research')
    vi.unstubAllGlobals()
  })
})
