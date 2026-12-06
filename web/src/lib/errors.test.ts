import { describe, expect, it } from 'vitest'

import { noticeFor, redact } from './errors'
import { APIError } from './api'

describe('noticeFor', () => {
  it('always answers with a sentence, whatever the input', () => {
    const inputs = [
      new APIError(409, 'wrong_state', 'the job is not in a state that allows this'),
      new APIError(502, '', 'bad gateway'),
      new Error('socket hang up'),
      'a bare string',
      undefined,
    ]
    for (const input of inputs) {
      const { message } = noticeFor(input)
      expect(message, JSON.stringify(input)).toMatch(/^[A-Z]/)
      expect(message.endsWith('.'), message).toBe(true)
    }
  })

  it('uses the caller sentence for a failure that is not an API refusal', () => {
    // A dropped connection has no code and no status; the caller knows what it was
    // doing, so its sentence is better than a generic one.
    const { message, detail } = noticeFor(new TypeError('Failed to fetch'), 'The report could not be downloaded.')
    expect(message).toBe('The report could not be downloaded.')
    expect(message.endsWith('.')).toBe(true)
    expect(detail).toBe('Failed to fetch')
  })

  it('turns wrong_state into advice rather than the engine wording', () => {
    const { message, detail } = noticeFor(
      new APIError(409, 'wrong_state', 'the job is not in a state that allows this'),
    )
    expect(message).not.toContain('not in a state')
    expect(message).toContain('Reload the thread')
    expect(detail).toBe('the job is not in a state that allows this')
  })

  it('has a sentence for every code the API can send', () => {
    // The generic fallback is the failure this feature exists to remove, so every
    // code the research handlers emit gets its own advice.
    const codes = [
      'wrong_state', 'stale_plan', 'plan_invalid', 'invalid_plan', 'unknown_method',
      'limit_reached', 'unauthorized', 'not_found', 'too_large', 'not_configured',
      'invalid_question', 'invalid_body', 'invalid_filter', 'invalid_conversation',
      'invalid_limit', 'cancelled',
    ]
    for (const code of codes) {
      const { message } = noticeFor(new APIError(400, code, 'x'))
      expect(message, code).not.toContain('The technical detail says why')
    }
  })

  it('keys on status when the body carries no code', () => {
    expect(noticeFor(new APIError(503, '', 'upstream unavailable')).message).toContain(
      'usually temporary',
    )
    expect(noticeFor(new APIError(403, '', 'forbidden')).message).toContain('researcher role')
  })

  it('keeps a redacted cause in the detail and never a credential', () => {
    const { detail } = noticeFor(
      new APIError(500, '', 'model call failed: Authorization: Bearer sk-live-abc token=xyz'),
    )
    expect(detail).toBeDefined()
    expect(detail).not.toContain('sk-live-abc')
    expect(detail).not.toContain('xyz')
  })
})

describe('redact', () => {
  it('removes bearer tokens and api keys but keeps the cause readable', () => {
    expect(redact('call failed: Bearer sk-123 went nowhere')).toBe(
      'call failed: Bearer [redacted] went nowhere',
    )
    expect(redact('upstream said api_key=secret1 and stopped')).toBe(
      'upstream said api_key=[redacted] and stopped',
    )
  })

  it('matches the marker case-insensitively', () => {
    expect(redact('AUTHORIZATION: token-one')).toBe('AUTHORIZATION: [redacted]')
  })

  it('drops the credential after an auth scheme, not just the scheme', () => {
    // `Authorization: Basic abc` once came back as `Authorization:[redacted] abc`,
    // which removed the word and displayed the secret.
    expect(redact('Authorization: Basic dXNlcjpwYXNz')).toBe('Authorization: Basic [redacted]')
    expect(redact('authorization: bearer sk-lower')).toBe('authorization: bearer [redacted]')
  })

  it('terminates on repeated markers instead of looping', () => {
    // The naive rescan rewrote `Bearer x` to `Bearer [redacted]`, found the marker
    // again at the same index, and hung. This is the regression guard.
    const out = redact('Bearer a Bearer b Bearer c')
    expect(out).toBe('Bearer [redacted] Bearer [redacted] Bearer [redacted]')
  })

  it('keeps the cause before and after a marker', () => {
    // The mirrored regression: a builder that only writes from the marker onward
    // returns a bare `Bearer [redacted]` and throws the diagnosis away.
    const out = redact('research: provider failed: Bearer sk-live-9 then gave up')
    expect(out).toContain('research: provider failed:')
    expect(out).toContain('then gave up')
    expect(out).not.toContain('sk-live-9')
  })

  it('removes a credential containing a colon whole', () => {
    // Why a colon is not a terminator: a base64 secret can contain one, and
    // stopping there would print the rest of the key.
    const out = redact('api_key=abc:def:ghi then the call failed')
    expect(out).not.toContain('def')
    expect(out).not.toContain('ghi')
    expect(out).toContain('then the call failed')
  })

  it('leaves text with no credential alone', () => {
    expect(redact('  report json: unexpected end of JSON input ')).toBe(
      'report json: unexpected end of JSON input',
    )
  })
})
