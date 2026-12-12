import { APIError, authHeaders } from './api'
import { filenameFrom } from './export'

/** debugBundleURL is where the server serves a conversation's debug bundle. */
export function debugBundleURL(conversationId: string): string {
  return `/v1/conversations/${encodeURIComponent(conversationId)}/debug.json`
}

/** downloadDebugBundle saves the whole conversation as one JSON file. */
export async function downloadDebugBundle(conversationId: string): Promise<void> {
  let res: Response
  try {
    res = await fetch(debugBundleURL(conversationId), { headers: authHeaders() })
  } catch {
    throw new APIError(
      0,
      'network',
      'Could not reach the server. It may be restarting, or the tab may have lost its connection; reload and try again.',
    )
  }
  if (!res.ok) {
    throw await readBundleError(res)
  }
  const blob = await res.blob()
  if (!blob.type.toLowerCase().includes('json')) {
    throw new APIError(res.status, 'invalid_export', 'The server returned an error instead of the file.')
  }
  const objectURL = URL.createObjectURL(blob)
  try {
    const link = document.createElement('a')
    link.href = objectURL
    link.download = filenameFrom(res.headers.get('Content-Disposition')) ?? `debug-${conversationId}.json`
    link.rel = 'noopener'
    document.body.appendChild(link)
    link.click()
    link.remove()
  } finally {
    setTimeout(() => URL.revokeObjectURL(objectURL), 30_000)
  }
}

async function readBundleError(res: Response): Promise<APIError> {
  let code = 'debug_export_failed'
  let message = res.statusText
  try {
    const body = (await res.json()) as { error?: string; message?: string }
    if (body.error) {
      code = body.error
    }
    if (body.message) {
      message = body.message
    }
  } catch {
    // A non-JSON body keeps the status text.
  }
  return new APIError(res.status, code, message || 'The debug bundle could not be downloaded.')
}
