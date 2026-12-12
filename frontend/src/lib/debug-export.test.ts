// @vitest-environment jsdom

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from './api'
import { debugBundleURL, downloadDebugBundle } from './debug-export'

const realCreate = URL.createObjectURL
const realRevoke = URL.revokeObjectURL

beforeEach(() => {
  setToken('test-token')
  URL.createObjectURL = vi.fn(() => 'blob:debug')
  URL.revokeObjectURL = vi.fn()
})

afterEach(() => {
  setToken('')
  URL.createObjectURL = realCreate
  URL.revokeObjectURL = realRevoke
  vi.restoreAllMocks()
  document.body.innerHTML = ''
})

describe('debugBundleURL', () => {
  it('names the conversation route', () => {
    expect(debugBundleURL('abc-1')).toBe('/v1/conversations/abc-1/debug.json')
  })
})

describe('downloadDebugBundle', () => {
  it('sends the bearer header an anchor cannot', async () => {
    const fetchMock = vi.fn(
      async () =>
        new Response(JSON.stringify({ meta: {} }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
    )
    vi.stubGlobal('fetch', fetchMock)
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await downloadDebugBundle('abc-1')

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/v1/conversations/abc-1/debug.json')
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer test-token')
  })

  it('names the saved file from Content-Disposition', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response('{}', {
            status: 200,
            headers: {
              'Content-Type': 'application/json',
              'Content-Disposition': 'attachment; filename="debug-abc-1.json"',
            },
          }),
      ),
    )
    let saved = ''
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      saved = this.download
    })

    await downloadDebugBundle('abc-1')

    expect(saved).toBe('debug-abc-1.json')
  })

  it('refuses a body that is not the bundle', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('<html>an error page</html>', { status: 200 })),
    )

    await expect(downloadDebugBundle('abc-1')).rejects.toThrow(/error instead of the file/)
  })

  it('says the server could not be reached, not "Failed to fetch"', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('Failed to fetch')
      }),
    )

    await expect(downloadDebugBundle('abc-1')).rejects.toThrow(/Could not reach the server/)
  })

  it('carries the server code when the route refuses', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(JSON.stringify({ error: 'not_found', message: 'debug export is not enabled' }), {
            status: 404,
            headers: { 'Content-Type': 'application/json' },
          }),
      ),
    )

    await expect(downloadDebugBundle('abc-1')).rejects.toMatchObject({ code: 'not_found' })
  })
})
