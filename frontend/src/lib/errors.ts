/**
 * Turns an API failure into a sentence, and separates the part a reader acts on
 * from the part an operator diagnoses with.
 *
 * The rule the UI follows: a notification is always a sentence — capitalised, ending
 * in a full stop, naming what to do next — and the raw cause lives behind a
 * disclosure. "the job is not in a state that allows this" is the failure this
 * exists to stop: lowercase, no full stop, and written for a machine.
 */
import { APIError } from './api'

export type ErrorNotice = {
  /** The sentence a reader reads. */
  message: string
  /** The redacted technical cause, when it adds something. */
  detail?: string
}

/**
 * noticeFor maps an error to a sentence.
 *
 * It keys on `code` first, because the codes are a fixed set the server documents,
 * and falls back to the status, because a proxy can answer 502 with no body at all.
 *
 * `fallback` is the caller's sentence for a failure that is not an API refusal at
 * all — a dropped connection, a blob that could not be written. The caller knows
 * what it was trying to do and this function does not, so the sentence names the
 * action ("The report could not be downloaded") instead of shrugging at it.
 */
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
    // The API names what is missing rather than saying "not found", so the reader
    // learns whether the thread or the report went. These are separate from the
    // generic `not_found` on purpose: an unrecognised code fell through to
    // "That request was refused", which reads like a permission problem.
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
  // An unrecognised code still has to say something true. The previous sentence here
  // was "That request was refused" for everything, which read as a permission
  // problem: a deleted conversation (404 `conversation_not_found`) told the reader
  // they had been denied rather than that the thread was gone. Keyed on status,
  // which every response has, instead of on a code this build may not know.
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

/**
 * redact removes credentials from a cause before it is displayed.
 *
 * The same rule as the server's RedactTechnical: the detail exists to diagnose with,
 * so it is not stripped to nothing, but a token that reached an error string must not
 * reach the screen.
 */
export function redact(text: string): string {
  let out = text
  for (const marker of ['Authorization:', 'Bearer ', 'api_key=', 'apikey=', 'token=']) {
    out = redactMarker(out, marker)
  }
  return out.trim()
}

const AUTH_SCHEMES = new Set(['basic', 'bearer', 'digest', 'negotiate'])

/**
 * redactMarker replaces the value that follows one marker, and repeats to the end.
 *
 * The value starts after the separator, not at it. A header is written
 * `Authorization: Basic abc`, so treating the space as the terminator leaves
 * `Basic abc` in place — the credential this most needs to remove. The scheme word is
 * kept because it says how to read the redaction; the token after it is what goes.
 * Each pass resumes past the marker rather than rescanning from the start, because
 * rewriting `Bearer x` to `Bearer [redacted]` leaves the marker at the same index and
 * the rescan would never terminate.
 *
 * This mirrors RedactTechnical in internal/research/failure.go; the server is the one
 * that matters for a stored turn, and this covers errors that never reach it.
 */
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

/**
 * isTokenBreak reports whether a character ends a credential.
 *
 * A colon is deliberately not a break. It is tempting, because an error reads
 * `Bearer sk-live-1 report json: ...` and a colon looks like a boundary, but a
 * base64 token can contain one and stopping there would display the remainder.
 */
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
