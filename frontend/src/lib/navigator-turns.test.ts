import { describe, expect, it } from 'vitest'

import type { ChatMessage } from '@/composables/useConversation'
import { navigatorTurns } from './navigator-turns'

function message(
  kind: string,
  jobId: string | undefined,
  role = 'assistant',
  extra: Record<string, unknown> = {},
): ChatMessage {
  return {
    id: `${kind}-${jobId}`,
    role,
    content: '',
    kind,
    payload: jobId === undefined ? undefined : { job_id: jobId, ...extra },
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
    expect(turns.map((turn) => turn.jobId)).toEqual(['job-b', 'job-a'])
  })

  it('carries the question and summary so a tooltip can describe the section', () => {
    const turns = navigatorTurns([
      message('research_plan', 'job-a', 'assistant', { question: 'Why did the term change?' }),
      message('research_report', 'job-a', 'assistant', { summary: 'It narrowed to a period.' }),
    ])
    expect(turns).toHaveLength(1)
    expect(turns[0]!.jobId).toBe('job-a')
    expect(turns[0]!.summary).toBe('It narrowed to a period.')
    expect(turns[0]!.question ?? '').toBe('Why did the term change?')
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
