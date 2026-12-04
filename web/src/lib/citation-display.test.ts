import { describe, expect, it } from 'vitest'

import {
  ACTION_LABELS,
  citationActions,
  citationDetails,
  citationReference,
  formatDate,
  isFileLink,
} from './citation-display'

describe('isFileLink', () => {
  it('recognises a downloadable book file', () => {
    expect(isFileLink('https://example.test/book.epub')).toBe(true)
    expect(isFileLink('https://example.test/book.pdf?token=abc')).toBe(true)
    expect(isFileLink('https://example.test/B00K.PDF')).toBe(true)
  })

  it('treats a page as a page', () => {
    expect(isFileLink('https://example.test/an-article')).toBe(false)
    expect(isFileLink('https://example.test/an-article?x=.pdf')).toBe(false)
    expect(isFileLink('')).toBe(false)
    expect(isFileLink(undefined)).toBe(false)
  })
})

describe('formatDate', () => {
  it('formats an ISO timestamp', () => {
    expect(formatDate('1972-01-01T00:00:00Z')).toContain('1972')
  })

  it('returns nothing rather than "Invalid Date"', () => {
    expect(formatDate('not a date')).toBe('')
    expect(formatDate(undefined)).toBe('')
  })
})

describe('citationDetails', () => {
  it('shows the publication name and never the provider slug', () => {
    const details = citationDetails({
      n: 1,
      quote: 'a span',
      title: 'An Article',
      // The provider slug the server sends for filtering.
      source: 'example-feed',
      source_name: 'Hood Communist',
      source_link: 'https://hoodcommunist.org/x',
      published_at: '2026-03-12T00:00:00Z',
      summary: 'What the piece argues.',
    })
    expect(details.source).toBe('Hood Communist')
    expect(details.summary).toBe('What the piece argues.')
    expect(details.isFile).toBe(false)
    expect(JSON.stringify(details)).not.toContain("example-feed")
  })

  it('survives a payload with only a quote', () => {
    const details = citationDetails({ n: 9, quote: 'just a span' })
    expect(details).toMatchObject({ source: '', title: '', url: '', isFile: false })
  })

  it('marks a book with a file link as a file', () => {
    const details = citationDetails({
      n: 2,
      quote: 'a span',
      kind: 'book',
      source_link: 'https://example.test/novel.epub',
    })
    expect(details.isFile).toBe(true)
  })
})

describe('citationActions', () => {
  it('offers external and expand for a page, never download', () => {
    const actions = citationActions(
      citationDetails({ n: 1, quote: 'q', source_link: 'https://example.test/a' }),
    )
    expect(actions).toEqual(['external', 'expand'])
  })

  it('offers download and expand for a file, never external', () => {
    const actions = citationActions(
      citationDetails({ n: 2, quote: 'q', source_link: 'https://example.test/b.epub' }),
    )
    expect(actions).toEqual(['download', 'expand'])
  })

  // Expand is the one action that works without a resolved link: the passage is
  // already in the database, so the reader can always see it in context.
  it('always offers expand', () => {
    expect(citationActions(citationDetails({ n: 3, quote: 'q' }))).toEqual(['expand'])
  })

  it('names every action it can return', () => {
    for (const action of ['external', 'download', 'expand'] as const) {
      expect(ACTION_LABELS[action].label.length).toBeGreaterThan(0)
      expect(ACTION_LABELS[action].hint.length).toBeGreaterThan(0)
    }
  })
})

describe('citationReference', () => {
  it('builds a reference line without the provider slug', () => {
    const ref = citationReference({
      n: 4,
      quote: 'q',
      title: 'How Europe Underdeveloped Africa',
      source: 'example-feed',
      source_name: "Bogle-L'Ouverture Publications",
      source_link: 'https://example.test/h',
      published_at: '1972-01-01T00:00:00Z',
    })
    expect(ref.title).toBe('How Europe Underdeveloped Africa')
    expect(ref.publication).toBe("Bogle-L'Ouverture Publications")
    expect(ref.date).toContain('1972')
    expect(ref.url).toBe('https://example.test/h')
    expect(JSON.stringify(ref)).not.toContain("example-feed")
  })
})
