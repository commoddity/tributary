// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from './api'
import { compileExportURL, downloadExport, exportURL, filenameFrom } from './export'

const realCreate = URL.createObjectURL
const realRevoke = URL.revokeObjectURL

beforeEach(() => {
  setToken('test-token')
  URL.createObjectURL = vi.fn(() => 'blob:report')
  URL.revokeObjectURL = vi.fn()
})

afterEach(() => {
  setToken('')
  URL.createObjectURL = realCreate
  URL.revokeObjectURL = realRevoke
  vi.restoreAllMocks()
})

describe('filenameFrom', () => {
  it('reads the quoted filename the server sends', () => {
    expect(filenameFrom('attachment; filename="report-abc.md"')).toBe('report-abc.md')
  })

  it('prefers the RFC 6266 extended form', () => {
    expect(filenameFrom(`attachment; filename="fallback.md"; filename*=UTF-8''report%20one.md`)).toBe(
      'report one.md',
    )
  })

  it('returns null when the header is absent', () => {
    expect(filenameFrom(null)).toBeNull()
  })
})

describe('compileExportURL', () => {
  it('points at the thread document rather than one turn', () => {
    expect(compileExportURL('job-1', 'markdown')).toBe('/v1/research/job-1/compile.md')
    expect(compileExportURL('job-1', 'html')).toBe('/v1/research/job-1/compile.html')
    expect(compileExportURL('job-1', 'epub')).toBe('/v1/research/job-1/compile.epub')
  })
})

describe('exportURL', () => {
  it('uses the server extension for each format', () => {
    expect(exportURL('job-1', 'markdown')).toBe('/v1/research/job-1/export.md')
    expect(exportURL('job-1', 'html')).toBe('/v1/research/job-1/export.html')
    expect(exportURL('job-1', 'epub')).toBe('/v1/research/job-1/export.epub')
  })
})

describe('downloadExport', () => {
  it('fetches with the bearer header an anchor cannot send', async () => {
    const fetchMock = vi.fn(async () => new Response(new Blob(['# report']), { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)

    await downloadExport('/v1/research/job-1/export.md', 'markdown')

    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/v1/research/job-1/export.md')
    expect((init.headers as Record<string, string>).Authorization).toBeDefined()
  })

  it('names the saved file from Content-Disposition', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(new Blob(['# report']), {
            status: 200,
            headers: { 'Content-Disposition': 'attachment; filename="report-abc.md"' },
          }),
      ),
    )
    const clicked: string[] = []
    const createElement = document.createElement.bind(document)
    vi.spyOn(document, 'createElement').mockImplementation((tag: string) => {
      const element = createElement(tag)
      if (tag === 'a') {
        Object.defineProperty(element, 'click', {
          value: () => clicked.push((element as HTMLAnchorElement).download),
        })
      }
      return element
    })

    await downloadExport('/v1/research/job-1/export.md', 'markdown')
    expect(clicked).toEqual(['report-abc.md'])
  })

  it('surfaces the API message instead of failing silently', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(JSON.stringify({ error: 'unauthorized', message: 'missing or invalid token' }), {
            status: 401,
            headers: { 'Content-Type': 'application/json' },
          }),
      ),
    )
    await expect(downloadExport('/v1/research/job-1/export.md', 'markdown')).rejects.toThrow(
      'missing or invalid token',
    )
  })

  it('refuses a 200 that is really an error body', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({ error: 'internal' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })),
    )
    await expect(downloadExport('/v1/research/job-1/export.md', 'markdown')).rejects.toThrow(
      'error instead of the file',
    )
  })

  it('turns a dropped connection into a sentence the reader can act on', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('Failed to fetch')
      }),
    )
    await expect(downloadExport('/v1/research/job-1/export.html', 'html')).rejects.toThrow(
      'Could not reach the server',
    )
  })

  it('opens the print tab without treating a successful open as blocked', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(new Blob(['<html></html>']), { status: 200 })),
    )
    const opened: { url: string; features: string | undefined; opener: unknown }[] = []
    const windowStub = {
      open: (url: string, _target: string, features?: string) => {
        const created = { url, features, opener: {} as unknown }
        opened.push(created)
        return created
      },
    }
    vi.stubGlobal('window', { ...windowStub, ...globalThis.window })
    vi.stubGlobal('open', windowStub.open)

    await downloadExport('/v1/research/job-1/export.html', 'html')

    expect(opened).toHaveLength(1)
    expect(opened[0]!.features ?? '').not.toContain('noopener')
    expect(opened[0]!.opener).toBeNull()
  })
})
