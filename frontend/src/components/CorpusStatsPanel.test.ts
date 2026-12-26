// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import CorpusStatsPanel from './CorpusStatsPanel.vue'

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

async function mountPanel() {
  const wrapper = mount(CorpusStatsPanel, { attachTo: document.body })
  await flushPromises()
  return wrapper
}

function panel(): HTMLElement | null {
  return document.body.querySelector('[data-testid="corpus-stats-panel"]')
}

afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('CorpusStatsPanel', () => {
  it('fetches stats on mount and renders every metric', async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(stats), { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = await mountPanel()
    expect(fetchMock).toHaveBeenCalledWith('/v1/corpus/stats', expect.objectContaining({ headers: expect.any(Object) }))
    expect(panel()?.textContent).toContain('12')
    expect(panel()?.textContent).toContain('48')
    expect(panel()?.textContent).toContain('44')
    expect(panel()?.textContent).toContain('2.0 MB')
    expect(panel()?.textContent).toContain('Books')
    expect(panel()?.textContent).toContain('Articles')
    expect(panel()?.textContent).toContain('Qwen/Qwen3-Embedding-8B')
    wrapper.unmount()
  })

  it('shows an error when the endpoint fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({ error: 'not_configured', message: 'search is not configured' }), { status: 503 })),
    )
    const wrapper = await mountPanel()
    expect(document.body.querySelector('[data-testid="corpus-stats-error"]')?.textContent).toContain('search is not configured')
    wrapper.unmount()
  })
})
