import { describe, expect, it } from 'vitest'

import { researchFlowSlot } from './research-flow-slot'

describe('researchFlowSlot', () => {
  it('places the live flow at the start of an empty first turn', () => {
    expect(researchFlowSlot([], 'job-1')).toBe('start')
    expect(
      researchFlowSlot([{ role: 'user', content: 'What does the corpus say?' }], 'job-1'),
    ).toBe('start')
  })

  it('places the live flow immediately before the current job report', () => {
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
        ],
        'job-1',
      ),
    ).toBe(1)
  })

  it('places a follow-up flow after the previous report even while the old job id is still current', () => {
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
          { role: 'user', content: 'And the later edition?' },
        ],
        'job-1',
      ),
    ).toBe('end')
  })

  it('places a follow-up flow at the end until the new report arrives', () => {
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
          { role: 'user', content: 'And the later edition?' },
        ],
        'job-2',
      ),
    ).toBe('end')
  })

  it('keeps the live flow slot while the current report is held back', () => {
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
        ],
        'job-1',
        true,
      ),
    ).toBe('start')
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
          { role: 'user', content: 'And the later edition?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-2' } },
        ],
        'job-2',
        true,
      ),
    ).toBe('end')
  })

  it('places a finished follow-up flow between the previous report and the current report', () => {
    expect(
      researchFlowSlot(
        [
          { role: 'user', content: 'What does the corpus say?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-1' } },
          { role: 'user', content: 'And the later edition?' },
          { role: 'assistant', kind: 'research_report', payload: { job_id: 'job-2' } },
        ],
        'job-2',
      ),
    ).toBe(3)
  })
})
