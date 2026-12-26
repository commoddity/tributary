import { authHeaders, APIError } from './api'

/** ExportKind is one format the server can render. */
export type ExportKind = 'markdown' | 'html' | 'epub'

const contentTypes: Record<ExportKind, string> = {
  markdown: 'text/markdown;charset=utf-8',
  html: 'text/html;charset=utf-8',
  epub: 'application/epub+zip',
}

const fallbackName: Record<ExportKind, string> = {
  markdown: 'report.md',
  html: 'report.html',
  epub: 'report.epub',
}

export async function downloadExport(url: string, kind: ExportKind): Promise<void> {
  let res: Response
  try {
    res = await fetch(url, { headers: authHeaders() })
  } catch {
    // A transport failure has no status and no body: the browser could not reach
    // the server at all. It reaches the reader as "Failed to fetch", which names
    // nothing they can act on, so it is turned into a sentence here.
    throw new APIError(
      0,
      'network',
      'Could not reach the server. It may be restarting, or the tab may have lost its connection; reload and try again.',
    )
  }
  if (!res.ok) {
    throw await readExportError(res)
  }
  const blob = await res.blob()
  // A 200 that is not the format asked for is the failure mode this whole module
  // exists to prevent, so it is checked rather than trusted.
  const type = blob.type.toLowerCase()
  if (type.includes('json')) {
    throw new APIError(res.status, 'invalid_export', 'The server returned an error instead of the file.')
  }
  const objectURL = URL.createObjectURL(blob)
  try {
    if (kind === 'html') {
      const opened = window.open(objectURL, '_blank')
      if (opened === null) {
        throw new APIError(0, 'popup_blocked', 'The browser blocked the print tab. Allow pop-ups for this site.')
      }
      opened.opener = null
      return
    }
    const link = document.createElement('a')
    link.href = objectURL
    link.download = filenameFrom(res.headers.get('Content-Disposition')) ?? fallbackName[kind]
    link.rel = 'noopener'
    document.body.appendChild(link)
    link.click()
    link.remove()
  } finally {
    // Deferred: revoking immediately after click can cancel the download in some
    // browsers, and the print tab needs the URL to resolve at least once.
    setTimeout(() => URL.revokeObjectURL(objectURL), 30_000)
  }
}

/** filenameFrom reads the quoted filename out of a Content-Disposition header. */
export function filenameFrom(header: string | null): string | null {
  if (header === null) {
    return null
  }
  // RFC 6266: filename*=UTF-8''… wins over filename= when both are present.
  const extended = /filename\*=UTF-8''([^;]+)/i.exec(header)
  if (extended?.[1] !== undefined) {
    try {
      return decodeURIComponent(extended[1])
    } catch {
      return null
    }
  }
  const plain = /filename="?([^";]+)"?/i.exec(header)
  return plain?.[1]?.trim() ?? null
}

async function readExportError(res: Response): Promise<APIError> {
  let code = 'export_failed'
  let message = res.status === 401 ? 'Your session expired. Sign in again to download the report.' : res.statusText
  try {
    const body = (await res.json()) as { error?: string; message?: string }
    if (body.error) {
      code = body.error
    }
    if (body.message) {
      message = body.message
    }
  } catch {
    // A non-JSON body (a proxy error page) keeps the status text.
  }
  return new APIError(res.status, code, message || 'The report could not be downloaded.')
}

/** exportURL builds the path the server serves for a job, for callers without a payload. */
export function exportURL(jobId: string, kind: ExportKind): string {
  const ext = kind === 'markdown' ? 'md' : kind
  return `/v1/research/${encodeURIComponent(jobId)}/export.${ext}`
}

/** compileExportURL is the thread's combined document in one format. */
export function compileExportURL(jobId: string, kind: ExportKind): string {
  const ext = kind === 'markdown' ? 'md' : kind
  return `/v1/research/${encodeURIComponent(jobId)}/compile.${ext}`
}

/** contentTypeFor is the expected MIME type, used by tests and diagnostics. */
export function contentTypeFor(kind: ExportKind): string {
  return contentTypes[kind]
}
