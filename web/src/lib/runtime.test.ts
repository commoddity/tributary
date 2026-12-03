// @vitest-environment jsdom

import { describe, expect, it, vi } from 'vitest'

import { AUTH_TOKEN_KEY, getRuntime, setToken } from './api'

describe('getRuntime', () => {
  it('returns chat mode from the API', async () => {
    setToken('dev')
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        chat: { mode: 'fake', ready: true, provider: 'dev', model: 'fake-chat' },
      }),
    })
    vi.stubGlobal('fetch', fetchMock)

    const body = await getRuntime()
    expect(body.chat.mode).toBe('fake')
    expect(fetchMock).toHaveBeenCalledWith(
      '/v1/runtime',
      expect.objectContaining({
        headers: expect.objectContaining({ Authorization: 'Bearer dev' }),
      }),
    )

    vi.unstubAllGlobals()
    sessionStorage.removeItem(AUTH_TOKEN_KEY)
  })
})