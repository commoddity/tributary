import { describe, expect, it } from 'vitest'

import type { CitationPayload } from './api'
import { citedWorks } from './citation-display'
import { sourceStats } from './source-stats'

function citation(overrides: Partial<CitationPayload>): CitationPayload {
  return { n: 1, quote: 'q', ...overrides }
}

describe('sourceStats', () => {
  it('counts works rather than passages', () => {
    const citations = [
      citation({ n: 1, title: 'River Notes', authors: ['Ada Rivera'], kind: 'book' }),
      citation({ n: 2, title: 'River Notes', authors: ['Ada Rivera'], kind: 'book' }),
      citation({ n: 3, title: 'The Later Essay', authors: ['Bo Chen'], kind: 'article' }),
    ]
    const stats = sourceStats(citedWorks(citations))
    expect(stats.works).toBe(2)
  })

  it('breaks the works down by kind, books before articles', () => {
    const citations = [
      citation({ n: 1, title: 'The Later Essay', authors: ['Bo Chen'], kind: 'article' }),
      citation({ n: 2, title: 'River Notes', authors: ['Ada Rivera'], kind: 'book' }),
      citation({ n: 3, title: 'Another Book', authors: ['Cy Diaz'], kind: 'book' }),
    ]
    const stats = sourceStats(citedWorks(citations))
    expect(stats.kinds).toEqual([
      { kind: 'book', label: 'Books', count: 2 },
      { kind: 'article', label: 'Articles', count: 1 },
    ])
  })

  it('reports the publication date range, oldest to newest', () => {
    const citations = [
      citation({ n: 1, title: 'A', authors: ['X'], published_at: '1950-01-01T00:00:00Z' }),
      citation({ n: 2, title: 'B', authors: ['Y'], published_at: '1912-06-01T00:00:00Z' }),
    ]
    const stats = sourceStats(citedWorks(citations))
    expect(stats.dateRange).toEqual({ earliest: '1912', latest: '1950' })
  })

  it('omits the range when no work carries a date', () => {
    const stats = sourceStats(citedWorks([citation({ n: 1, title: 'A', authors: ['X'] })]))
    expect(stats.dateRange).toBeNull()
  })

  it('counts each author once, ignoring case and blanks', () => {
    const citations = [
      citation({ n: 1, title: 'A', authors: ['Ada Rivera', 'Bo Chen'] }),
      citation({ n: 2, title: 'B', authors: ['ada rivera', ' '] }),
    ]
    const stats = sourceStats(citedWorks(citations))
    expect(stats.authors).toBe(2)
  })

  it('says nothing about an empty list', () => {
    expect(sourceStats([])).toEqual({ works: 0, kinds: [], dateRange: null, authors: 0 })
  })
})
