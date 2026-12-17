// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import CorpusStatsModal from './CorpusStatsModal.vue'

const stats = {
  documents: 12,
  chunks: 48,
  embedded_chunks: 44,
  pending_embedding: 1,
  database_size_bytes: 2 * 1024 * 1024,
  kinds: [
    { kind: 'book', count: 3 },
    { kind: 'article', count: 9 },
  ],
  active_embedding: {
    model_id: 'Qwen/Qwen3-Embedding-8B',
    dimensions: 1024,
    endpoint_label: 'deepinfra-qwen3-8b',
  },
}

async function mountModal(open = true) {
  const wrapper = mount(CorpusStatsModal, { props: { open }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

function modal(): HTMLElement | null {
  return document.body.querySelector('[data-testid="corpus-stats-modal"]')
}

afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('CorpusStatsModal', () => {
  it('fetches stats when opened and renders every metric', async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(stats), { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = await mountModal()
    expect(fetchMock).toHaveBeenCalledWith('/v1/corpus/stats', expect.objectContaining({ headers: expect.any(Object) }))
    expect(modal()?.textContent).toContain('12')
    expect(modal()?.textContent).toContain('48')
    expect(modal()?.textContent).toContain('44')
    expect(modal()?.textContent).toContain('2.0 MB')
    expect(modal()?.textContent).toContain('Books')
    expect(modal()?.textContent).toContain('Articles')
    expect(modal()?.textContent).toContain('Qwen/Qwen3-Embedding-8B')
    wrapper.unmount()
  })

  it('stays closed and does not fetch when open is false', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = await mountModal(false)
    expect(modal()).toBeNull()
    expect(fetchMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows an error when the endpoint fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({ error: 'not_configured', message: 'search is not configured' }), { status: 503 })),
    )
    const wrapper = await mountModal()
    expect(document.body.querySelector('[data-testid="corpus-stats-error"]')?.textContent).toContain('search is not configured')
    wrapper.unmount()
  })
})
