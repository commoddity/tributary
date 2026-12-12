import { describe, expect, it } from 'vitest'

import { APIError } from './api'
import { noticeFor } from './errors'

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
    {
      name: 'debug export switched off',
      err: new APIError(404, 'debug_export_disabled', 'debug export is not enabled'),
      want: 'switched off',
    },
    {
      name: 'a model that declined the question',
      err: new APIError(502, 'model_refused', 'the model declined to answer this question from the report'),
      want: 'declined',
    },
  ]

  for (const c of cases) {
    it(`names ${c.name}`, () => {
      const notice = noticeFor(c.err)
      expect(notice.message.toLowerCase()).toContain(c.want.toLowerCase())
      expect(notice.message).not.toContain('refused')
    })
  }

  it('does not call an unknown code a refusal', () => {
    const notice = noticeFor(new APIError(404, 'some_future_code', 'gone'))
    expect(notice.message).not.toContain('refused')
    expect(notice.message).toContain('no longer there')
    expect(notice.detail).toBe('gone')
  })

  it('still reports a 403 as a permission problem', () => {
    const notice = noticeFor(new APIError(403, 'forbidden', 'token lacks the required permission'))
    expect(notice.message).toContain('researcher role')
  })
})
