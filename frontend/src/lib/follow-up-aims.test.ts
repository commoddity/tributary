import { describe, expect, it } from 'vitest'

import { aimKind, agreementSubject, disagreementAim } from './follow-up-aims'

const item = {
  claim_a: 'Iran provides key military assistance to Ansar Allah.',
  evidence_a: 15,
  claim_b: 'Iranian involvement in Yemen is not significant.',
  evidence_b: 14,
  note: 'Scale of Iranian involvement in Yemen',
}

describe('follow-up-aims', () => {
  it('classifies staged disagreement aims apart from open questions', () => {
    expect(aimKind(disagreementAim(item))).toBe('disagreement')
    expect(aimKind('Which edition?')).toBe('open_question')
  })

  it('uses the note as the disagreement subject and falls back to the first claim', () => {
    expect(agreementSubject(item)).toBe('Scale of Iranian involvement in Yemen')
    expect(agreementSubject({ ...item, note: '' })).toBe(
      'Iran provides key military assistance to Ansar Allah',
    )
  })

  it('builds a disagreement aim carrying both claims', () => {
    expect(disagreementAim(item)).toBe(
      'Resolve the disagreement over Scale of Iranian involvement in Yemen: ' +
        'Iran provides key military assistance to Ansar Allah. (against Iranian involvement in Yemen is not significant.)',
    )
  })

  it('does not freeze a reported view as a disagreement to resolve', () => {
    const reported = {
      ...item,
      claim_b: "B. Commentator reports C. Author's view that involvement is limited.",
    }
    const aim = disagreementAim(reported)
    expect(aimKind(aim)).toBe('open_question')
    expect(aim.startsWith('Resolve the disagreement')).toBe(false)
    expect(aim).toContain('what each cited passage actually holds')
    expect(aim).toContain(reported.claim_a)
    expect(aim).toContain(reported.claim_b)
  })
})
