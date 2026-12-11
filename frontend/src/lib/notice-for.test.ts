import { describe, expect, it } from 'vitest'

import { APIError } from './api'
import { noticeFor } from './errors'

/**
 * An unrecognised code must still say something true.
 *
 * Every sentence here used to fall through to "That request was refused", so a
 * deleted conversation — a 404 the API reports as `conversation_not_found` — told
 * the reader they had been denied rather than that the thread was gone. The
 * fallback now keys on the status, which every response carries, instead of on a
 * code a given build may not know.
 */
describe('noticeFor', () => {
  const cases = [
    {
      name: 'a conversation the API says is gone',
      err: new APIError(404, 'conversation_not_found', 'conversation not found'),
      want: 'no longer exists',
    },
    {
      name: 'a report that is no longer in the thread',
      err: new APIError(404, 'report_not_found', 'report not found'),
      want: 'no longer in the thread',
    },
    {
      name: 'an empty question',
      err: new APIError(400, 'empty_question', 'question is empty'),
      want: 'empty',
    },
    {
      name: 'a question over the limit',
      err: new APIError(400, 'question_too_long', 'question is too long'),
      want: 'too long',
    },
    {
      name: 'usage it could not check',
      err: new APIError(503, 'usage_unavailable', 'usage unavailable'),
      want: 'could not be checked',
    },
  ]

  for (const c of cases) {
    it(`names ${c.name}`, () => {
      const notice = noticeFor(c.err)
      expect(notice.message.toLowerCase()).toContain(c.want.toLowerCase())
      // The old sentence claimed a refusal, which reads as a permission problem.
      expect(notice.message).not.toContain('refused')
    })
  }

  // A code this build has never heard of is the real fallback case.
  it('does not call an unknown code a refusal', () => {
    const notice = noticeFor(new APIError(404, 'some_future_code', 'gone'))
    expect(notice.message).not.toContain('refused')
    expect(notice.message).toContain('no longer there')
    // The technical detail is still carried, because it is what diagnoses it.
    expect(notice.detail).toBe('gone')
  })

  it('still reports a 403 as a permission problem', () => {
    const notice = noticeFor(new APIError(403, 'forbidden', 'token lacks the required permission'))
    expect(notice.message).toContain('researcher role')
  })
})
