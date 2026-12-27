import { describe, expect, it } from 'vitest'

import type { ChatMessage } from '@/composables/useConversation'
import { navigatorTurns, turnStartJobByMessageId } from './navigator-turns'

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

  it('counts a running follow-up that has not written a plan turn yet', () => {
    const turns = navigatorTurns(
      [
        message('research_plan', 'job-a', 'assistant', { question: 'Why?' }),
        message('research_report', 'job-a', 'assistant', { summary: 'It narrowed.' }),
      ],
      { jobId: 'job-b', question: 'What remains?' },
    )
    expect(turns.map((turn) => turn.jobId)).toEqual(['job-a', 'job-b'])
    expect(turns[1]!.question).toBe('What remains?')
  })

  it('carries the method so a simple-retrieval turn can omit its plan line', () => {
    const turns = navigatorTurns([
      message('research_report', 'job-a', 'assistant', {
        question: 'What does the corpus say?',
        method: 'simple-retrieval',
        summary: 'These works answer it.',
      }),
    ])
    expect(turns).toHaveLength(1)
    expect(turns[0]!.method).toBe('simple-retrieval')
  })

  it('names the user message that opened a follow-up with no plan turn', () => {
    const starts = turnStartJobByMessageId([
      message('chat', undefined, 'user'),
      message('research_plan', 'job-a'),
      message('research_report', 'job-a'),
      { ...message('chat', undefined, 'user'), id: 'follow-up' },
      message('research_report', 'job-b'),
    ])
    expect(starts.get('follow-up')).toBe('job-b')
    expect(starts.get('chat-undefined')).toBe('job-a')
  })
})
