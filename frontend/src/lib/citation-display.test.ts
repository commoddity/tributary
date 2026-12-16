import { describe, expect, it } from 'vitest'

import {
  ACTION_LABELS,
  citationActions,
  citationChipLabel,
  citationDetails,
  citationReference,
  citedWorks,
  formatAuthors,
  formatDate,
  isFileLink,
  worksRead,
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

describe('formatAuthors', () => {
  it('joins authors and drops blanks', () => {
    expect(formatAuthors(['A. Writer', ' B. Editor ', ''])).toBe('A. Writer, B. Editor')
  })

  it('returns nothing when there are no authors', () => {
    expect(formatAuthors(undefined)).toBe('')
    expect(formatAuthors([])).toBe('')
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
  it('splits a nested section path into a part and a chapter', () => {
    const details = citationDetails({
      n: 1,
      quote: 'a span',
      locator: { section_path: [' Part I ', 'Chapter 2', '  '] },
    })
    expect(details.sectionPath).toEqual(['Part I', 'Chapter 2'])
    expect(details.section).toBe('Part I · Chapter 2')
  })

  it('separates the container from the reproduced work', () => {
    const details = citationDetails({
      n: 1,
      quote: 'a span',
      title: 'Curriculum',
      authors: ['An Editor'],
      reproduced_work: 'The State and Revolution',
      reproduced_authors: ['V. I. Lenin'],
    })
    expect(details.title).toBe('Curriculum')
    expect(details.authors).toBe('An Editor')
    expect(details.reproducedWork).toBe('The State and Revolution')
    expect(details.reproducedAuthors).toBe('V. I. Lenin')
  })

  it('shows the publication name and never the provider slug', () => {
    const details = citationDetails({
      n: 1,
      quote: 'a span',
      title: 'An Article',
      source: 'example-feed',
      source_name: 'Hood Communist',
      source_link: 'https://hoodcommunist.org/x',
      authors: ['A. Writer'],
      published_at: '2026-03-12T00:00:00Z',
      summary: 'What the piece argues.',
    })
    expect(details.source).toBe('Hood Communist')
    expect(details.authors).toBe('A. Writer')
    expect(details.summary).toBe('What the piece argues.')
    expect(details.externalUrl).toBe('https://hoodcommunist.org/x')
    expect(details.downloadUrl).toBe('')
    expect(JSON.stringify(details)).not.toContain('example-feed')
  })

  it('survives a payload with only a quote', () => {
    const details = citationDetails({ n: 9, quote: 'just a span' })
    expect(details).toMatchObject({
      source: '',
      title: '',
      authors: '',
      externalUrl: '',
      downloadUrl: '',
    })
  })

  it('refuses a non-http link scheme', () => {
    const details = citationDetails({
      n: 5,
      quote: 'q',
      source_link: 'javascript:alert(1)',
      source_url: 'data:text/html,<script>alert(1)</script>',
    })
    expect(details.externalUrl).toBe('')
    expect(details.downloadUrl).toBe('')
  })

  it('uses the publication site as the page when the source link is a file', () => {
    const details = citationDetails({
      n: 2,
      quote: 'a span',
      kind: 'book',
      source_link: 'https://example.test/novel.epub',
      source_url: 'https://example.test/publisher',
      authors: ['B. Author'],
    })
    expect(details.downloadUrl).toBe('https://example.test/novel.epub')
    expect(details.externalUrl).toBe('https://example.test/publisher')
    expect(details.authors).toBe('B. Author')
  })
})

describe('citationActions', () => {
  it('offers external and expand for a page, never download', () => {
    const actions = citationActions(
      citationDetails({ n: 1, quote: 'q', source_link: 'https://example.test/a' }),
    )
    expect(actions).toEqual(['external', 'expand'])
  })

  it('offers download and expand for a file with no page URL', () => {
    const actions = citationActions(
      citationDetails({ n: 2, quote: 'q', source_link: 'https://example.test/b.epub' }),
    )
    expect(actions).toEqual(['download', 'expand'])
  })

  it('offers external, download, and expand when both URLs are present', () => {
    const actions = citationActions(
      citationDetails({
        n: 4,
        quote: 'q',
        source_link: 'https://example.test/b.epub',
        source_url: 'https://example.test/publisher',
      }),
    )
    expect(actions).toEqual(['external', 'download', 'expand'])
  })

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

describe('citationChipLabel', () => {
  it('renders the surname and the title, and marks a commentary', () => {
    expect(citationChipLabel({
      n: 1,
      quote: 'q',
      title: 'Capital - Volume III',
      authors: ['Karl Marx'],
      kind: 'book',
    })).toBe('Marx, Capital - Volume III')
    expect(citationChipLabel({
      n: 2,
      quote: 'q',
      title: 'Encountering Education',
      authors: ['Derek R. Ford'],
      kind: 'article',
    })).toBe('Ford, Encountering Education · article')
  })

  it('falls back to the number when the record has no name', () => {
    expect(citationChipLabel({ n: 4, quote: 'q' })).toBe('[4]')
  })
})

describe('worksRead', () => {
  it('lists each document once, in citation order', () => {
    expect(worksRead([
      { n: 1, quote: 'q', document_id: 9, title: 'Capital - Volume III', authors: ['Karl Marx'], kind: 'book' },
      { n: 2, quote: 'q', document_id: 9, title: 'Capital - Volume III', authors: ['Karl Marx'], kind: 'book' },
      { n: 3, quote: 'q', document_id: 4, title: 'Encountering Education', authors: ['Derek R. Ford'], kind: 'article' },
    ])).toEqual([
      'Marx, Capital - Volume III',
      'Ford, Encountering Education · article',
    ])
  })

  it('groups a republished work ingested under two document ids', () => {
    const citations = [
      { n: 2, quote: 'q', document_id: 985, title: 'European Russophobia', authors: ['Jeffrey D. Sachs'], kind: 'article' },
      { n: 6, quote: 'q', document_id: 1366, title: 'European Russophobia', authors: ['Jeffrey D. Sachs'], kind: 'article' },
    ]
    expect(worksRead(citations)).toEqual(['Sachs, European Russophobia · article'])
    expect(citedWorks(citations)).toHaveLength(1)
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
      authors: ['Walter Rodney'],
      published_at: '1972-01-01T00:00:00Z',
    })
    expect(ref.byline).toBe('Walter Rodney')
    expect(ref.title).toBe('How Europe Underdeveloped Africa')
    expect(ref.publication).toBe("Bogle-L'Ouverture Publications")
    expect(ref.date).toContain('1972')
    expect(ref.url).toBe('https://example.test/h')
    expect(JSON.stringify(ref)).not.toContain('example-feed')
  })
})
