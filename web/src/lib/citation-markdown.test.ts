import { describe, expect, it } from 'vitest'

import { linkCitationMarkers } from './citation-markdown'

describe('linkCitationMarkers', () => {
  it('turns a marker into a citation link and keeps the prose around it', () => {
    expect(linkCitationMarkers('See [1] now.')).toBe('See [1](#cite-1) now.')
  })

  it('leaves fenced code alone', () => {
    expect(linkCitationMarkers('before\n```\ncode [1] stays\n```\nafter [2]')).toBe(
      'before\n```\ncode [1] stays\n```\nafter [2](#cite-2)',
    )
  })

  it('links adjacent and multi-digit markers', () => {
    expect(linkCitationMarkers('See [1][12].')).toBe('See [1](#cite-1)[12](#cite-12).')
  })

  it('does not touch text that is not a marker', () => {
    expect(linkCitationMarkers('no [a] or [] or [ 1 ]')).toBe('no [a] or [] or [ 1 ]')
  })
})
