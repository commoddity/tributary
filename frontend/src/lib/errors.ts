import { APIError } from './api'

export type ErrorNotice = {
  /** The sentence a reader reads. */
  message: string
  /** The redacted technical cause, when it adds something. */
  detail?: string
}

export function noticeFor(err: unknown, fallback = ''): ErrorNotice {
  if (!(err instanceof APIError)) {
    return {
      message: fallback === ''
        ? 'Something went wrong, and the cause is not clear. Trying again is the first thing to do.'
        : fallback,
      detail: err instanceof Error ? redact(err.message) : undefined,
    }
  }
  const detail = redact(err.message)
  switch (err.code) {
    case 'wrong_state':
      return {
        message: 'This research job has already moved on, so that action no longer applies. Reload the thread to see where it got to.',
        detail,
      }
    case 'stale_plan':
      return {
        message: 'The plan changed somewhere else before this was saved. Reload the thread and make the change again.',
        detail,
      }
    case 'plan_invalid':
    case 'invalid_plan':
      return {
        message: 'That change would make the plan invalid, so it was not applied. Try a smaller change.',
        detail,
      }
    case 'unknown_method':
      return {
        message: 'That research method is not loaded on this instance. Pick one from the list.',
        detail,
      }
    case 'limit_reached':
      return {
        message: 'This instance has reached a usage limit. It resets at midnight UTC, or an administrator can raise it.',
        detail,
      }
    case 'unauthorized':
      return {
        message: 'Your session has expired. Sign in again to continue.',
        detail,
      }
    case 'not_found':
      return {
        message: 'That item is no longer there. Reload the thread.',
        detail,
      }
    case 'conversation_not_found':
      return {
        message: 'That conversation no longer exists. Start a new one.',
        detail,
      }
    case 'report_not_found':
      return {
        message: 'That report is no longer in the thread. Reload it and try again.',
        detail,
      }
    case 'empty_question':
      return {
        message: 'The question is empty. Type one and send it again.',
        detail,
      }
    case 'question_too_long':
      return {
        message: 'That question is too long to send. Shorten it and try again.',
        detail,
      }
    case 'usage_unavailable':
      return {
        message: 'Usage could not be checked just now, so the request was not started. Try again in a moment.',
        detail,
      }
    case 'too_large':
      return {
        message: 'That file or request is too large for this instance.',
        detail,
      }
    case 'not_configured':
      return {
        message: 'Research is not set up on this instance yet. An administrator needs to finish configuring it.',
        detail,
      }
    case 'key_missing':
      return {
        message: 'Your account has no DeepSeek API key yet. Ask an administrator to add one in the admin panel, then try again.',
        detail,
      }
    case 'model_refused':
      return {
        message:
          'The model declined to answer that question from this report. Ask it a narrower way, or about one part of the report.',
        detail,
      }
    case 'invalid_question':
      return {
        message: 'The question is empty, or too long to send. Shorten it and try again.',
        detail,
      }
    case 'invalid_body':
      return {
        message: 'That request did not reach the server in a shape it could read. Reload the page and try again.',
        detail,
      }
    case 'relations_underived':
      return {
        message:
          'The connections between the plan ideas could not be redrawn, so nothing was saved. Your changes are still staged: reopen the panel and press Save modified plan to try again.',
        detail,
      }
    case 'invalid_filter':
      return {
        message: 'One of those filters is not one this instance recognises. Clear the filters and try again.',
        detail,
      }
    case 'invalid_conversation':
      return {
        message: 'That conversation no longer exists. Start a new one.',
        detail,
      }
    case 'invalid_limit':
      return {
        message: 'That value is out of the range this instance accepts.',
        detail,
      }
    case 'debug_export_disabled':
      return {
        message: 'Debug export is switched off on this instance. An administrator turns it on with debug.research_export.',
        detail,
      }
    case 'cancelled':
      return {
        message: 'That research was cancelled before it finished.',
        detail,
      }
    default:
      break
  }
  // A 429 with no readable body is still a limit: a proxy or an older build can
  // strip the code, and telling the reader their request was refused would send
  // them to retry something that cannot succeed until the window resets.
  if (err.status === 429) {
    return {
      message: 'This instance has reached a usage limit. It resets at midnight UTC, or an administrator can raise it.',
      detail,
    }
  }
  if (err.status === 403) {
    return {
      message: 'This account does not include research. Ask an administrator for the researcher role.',
      detail,
    }
  }
  if (err.status >= 500) {
    return {
      message: 'The server could not finish that request. It is usually temporary, so trying again is the first step.',
      detail,
    }
  }
  if (err.status === 404) {
    return {
      message: 'That item is no longer there. Reload the page and try again.',
      detail,
    }
  }
  if (err.status === 400 || err.status === 422) {
    return {
      message: 'The server could not accept that request. Reload the page and try again.',
      detail,
    }
  }
  if (err.status === 401) {
    return {
      message: 'Your session has expired. Sign in again to continue.',
      detail,
    }
  }
  return {
    message: 'That request could not be completed. Reload the page and try again.',
    detail,
  }
}

export function redact(text: string): string {
  let out = text
  for (const marker of ['Authorization:', 'Bearer ', 'api_key=', 'apikey=', 'token=']) {
    out = redactMarker(out, marker)
  }
  return out.trim()
}

const AUTH_SCHEMES = new Set(['basic', 'bearer', 'digest', 'negotiate'])

function redactMarker(text: string, marker: string): string {
  let out = ''
  let rest = text
  for (;;) {
    const at = rest.toLowerCase().indexOf(marker.toLowerCase())
    if (at < 0) {
      out += rest
      return out
    }
    // Everything before the marker is untouched; only the value goes.
    let end = at + marker.length
    out += rest.slice(0, end)
    const skipSpaces = () => {
      while (end < rest.length && (rest[end] === ' ' || rest[end] === '\t')) {
        out += rest[end]
        end++
      }
    }
    skipSpaces()
    if (marker.endsWith(':')) {
      let schemeEnd = end
      while (schemeEnd < rest.length && !isTokenBreak(rest[schemeEnd] ?? '')) schemeEnd++
      if (AUTH_SCHEMES.has(rest.slice(end, schemeEnd).toLowerCase())) {
        out += rest.slice(end, schemeEnd)
        end = schemeEnd
        skipSpaces()
      }
    }
    while (end < rest.length && !isTokenBreak(rest[end] ?? '')) end++
    out += '[redacted]'
    rest = rest.slice(end)
  }
}

function isTokenBreak(char: string): boolean {
  return (
    char === ' ' ||
    char === '\t' ||
    char === '\n' ||
    char === '"' ||
    char === "'" ||
    char === ',' ||
    char === ';'
  )
}
