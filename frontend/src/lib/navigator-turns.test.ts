import { describe, expect, it } from 'vitest'

import type { ChatMessage } from '@/composables/useConversation'
import { navigatorTurns } from './navigator-turns'

function message(kind: string, jobId: string | undefined, role = 'assistant'): ChatMessage {
  return {
    id: `${kind}-${jobId}`,
    role,
    content: '',
    kind,
    payload: jobId === undefined ? undefined : { job_id: jobId },
  } as ChatMessage
}

describe('navigatorTurns', () => {
  it('lists one turn per research job in first-seen order', () => {
    const turns = navigatorTurns([
      message('chat', undefined),
      message('research_plan', 'job-b'),
      message('research_report', 'job-b'),
      message('research_plan', 'job-a'),
      message('research_report', 'job-a'),
    ])
    expect(turns).toEqual([{ jobId: 'job-b' }, { jobId: 'job-a' }])
  })

  it('ignores progress messages and messages with no job id', () => {
    const turns = navigatorTurns([
      message('research_progress', 'job-a'),
      message('research_plan', undefined),
      message('research_plan', ''),
    ])
    expect(turns).toEqual([])
  })
})
