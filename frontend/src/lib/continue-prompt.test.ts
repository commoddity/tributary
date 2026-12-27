import { describe, expect, it } from 'vitest'

import { parseContinuePrompt, parseContinuesSentence, researchReportHeading } from './continue-prompt'

describe('parseContinuePrompt', () => {
  it('splits framed disagreements and open questions into separate bullets', () => {
    const blocks = parseContinuePrompt(
      [
        'Resolve these disagreements from the earlier report:',
        '- Resolve the disagreement over Scale: It rose. (against It fell.)',
        '- Resolve the disagreement over Scope: It grew. (against It shrank.)',
        '',
        'Please address these open questions:',
        '- What remains?',
      ].join('\n'),
    )
    expect(blocks).toEqual([
      {
        kind: 'list',
        heading: 'Resolve these disagreements from the earlier report:',
        items: [
          'Resolve the disagreement over Scale: It rose. (against It fell.)',
          'Resolve the disagreement over Scope: It grew. (against It shrank.)',
        ],
      },
      {
        kind: 'list',
        heading: 'Please address these open questions:',
        items: ['What remains?'],
      },
    ])
  })

  it('keeps a typed lead-in above the framed aims', () => {
    const blocks = parseContinuePrompt(
      'Widen this to reception.\n\nPlease address these open questions:\n- What remains?',
    )
    expect(blocks?.[0]).toEqual({ kind: 'text', text: 'Widen this to reception.' })
    expect(blocks?.[1]).toEqual({
      kind: 'list',
      heading: 'Please address these open questions:',
      items: ['What remains?'],
    })
  })

  it('returns null for an ordinary question', () => {
    expect(parseContinuePrompt('What made the concept useful?')).toBeNull()
  })
})

describe('researchReportHeading', () => {
  it('keeps the first report title and names later rounds in words', () => {
    expect(researchReportHeading(1)).toBe('Research report')
    expect(researchReportHeading(2)).toBe('Research report - Round two')
    expect(researchReportHeading(3)).toBe('Research report - Round three')
    expect(researchReportHeading(2, true)).toBe('Compiled report')
  })
})

describe('parseContinuesSentence', () => {
  it('splits the stored continuation sentence into the earlier question and conclusion', () => {
    expect(
      parseContinuesSentence(
        "This report continues an earlier one on: What made the concept useful?. That report concluded: It narrowed.",
      ),
    ).toEqual({
      question: 'What made the concept useful?',
      summary: 'It narrowed.',
    })
  })
})
