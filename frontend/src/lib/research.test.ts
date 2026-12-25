import { describe, expect, it, vi } from 'vitest'

import { moveSubQuestion, planningStatus } from './research'

const rows = [
  { id: 'q1' },
  { id: 'q2' },
  { id: 'q3' },
]

describe('planningStatus', () => {
  it('returns the question-specific flavour lines the server sends', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({
        ok: true,
        json: async () => ({ flavour: ['Tracing the port strike', 'Weighing the shutdown'], flavour_key: 'planning' }),
      })),
    )
    const lines = await planningStatus('Why did the port strike spread?')
    expect(lines).toEqual(['Tracing the port strike', 'Weighing the shutdown'])
    vi.unstubAllGlobals()
  })

  it('sends the planning context when supplied', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: true,
      json: async () => ({ flavour: ['Weighing the port strike'], flavour_key: 'planning' }),
    }))
    vi.stubGlobal('fetch', fetchMock)
    await planningStatus('Why did the port strike spread?', {
      method: 'build-a-timeline',
      focusWorks: ['The Ports of the Red Sea'],
      focusOnly: true,
      scope: {
        kinds: ['book'],
        newsMode: 'exclude',
        rangeStated: true,
        publishedAfter: '2010-01-01T00:00:00Z',
        publishedBefore: '2020-01-01T00:00:00Z',
      },
    })
    const call = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    const body = JSON.parse(String(call[1].body)) as Record<string, unknown>
    expect(body.question).toBe('Why did the port strike spread?')
    expect(body.method).toBe('build-a-timeline')
    expect(body.focus_works).toEqual(['The Ports of the Red Sea'])
    expect(body.focus_only).toBe(true)
    expect(body.kinds).toEqual(['book'])
    expect(body.news_mode).toBe('exclude')
    expect(body.published_after).toBe('2010-01-01T00:00:00Z')
    expect(body.published_before).toBe('2020-01-01T00:00:00Z')
    expect(body.range_stated).toBe(true)
    vi.unstubAllGlobals()
  })

  it('returns no lines when the request fails', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: false })))
    const lines = await planningStatus('Why did the port strike spread?')
    expect(lines).toEqual([])
    vi.unstubAllGlobals()
  })

  it('drops the Initializing placeholder so the planning bank can show', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({
        ok: true,
        json: async () => ({ flavour: ['Initializing...'], flavour_key: 'planning' }),
      })),
    )
    const lines = await planningStatus('Why did the port strike spread?')
    expect(lines).toEqual([])
    vi.unstubAllGlobals()
  })
})

describe('moveSubQuestion', () => {
  it('moves a row up and leaves the original alone', () => {
    const moved = moveSubQuestion(rows, 2, 0)
    expect(moved.map((r) => r.id)).toEqual(['q3', 'q1', 'q2'])
    expect(rows.map((r) => r.id)).toEqual(['q1', 'q2', 'q3'])
  })

  it('ignores an out-of-range move', () => {
    expect(moveSubQuestion(rows, 0, 9).map((r) => r.id)).toEqual(['q1', 'q2', 'q3'])
  })
})
