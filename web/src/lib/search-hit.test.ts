import { describe, expect, it } from 'vitest';

import type { CitationPayload, SearchHit } from './api';
import { readerHref, sourceHref } from './reader-url';
import { hitToCitation } from './search-hit';

function bookHit(overrides: Partial<SearchHit> = {}): SearchHit {
  return {
    chunk_id: 9,
    document_id: 42,
    title: 'River Notes',
    kind: 'book',
    source: 'pg-1',
    authors: [],
    published_at: '1912-01-01T00:00:00Z',
    snippet: 'alpha beta',
    locator: {
      document_id: 42,
      section_path: ['Part I', 'Chapter 2'],
      char_start: 1,
      char_end: 5,
      start_ms: 12000,
      end_ms: 15000,
    },
    deep_link: 'https://example.com/river#:~:text=alpha',
    score: 1,
    rank_sources: { bm25: null, vector: null, rerank: null },
    ...overrides,
  };
}

const bookCitation: CitationPayload = {
  n: 1,
  quote: 'alpha beta',
  chunk_id: 9,
  document_id: 42,
  title: 'River Notes',
  source: 'pg-1',
  published_at: '1912-01-01T00:00:00Z',
  kind: 'book',
  locator: {
    section_path: ['Part I', 'Chapter 2'],
    char_start: 1,
    char_end: 5,
    start_ms: 12000,
    end_ms: 15000,
  },
  deep_link: 'https://example.com/river#:~:text=alpha',
};

describe('hitToCitation', () => {
  it('maps a book hit onto the citation the source pane already accepts', () => {
    const hit = bookHit();
    const citation = hitToCitation(hit);
    expect(citation).toEqual(bookCitation);
    const href = sourceHref(citation);
    expect(href).toBe(sourceHref(bookCitation));
    expect(readerHref(citation)).toBe(href);
    expect(href?.startsWith('/read/42')).toBe(true);
    expect(href).toContain('start_ms=12000');
    expect(href).not.toContain('example.com');
  });

  it('keeps a podcast on the reader path without using the deep link', () => {
    const hit = bookHit({
      kind: 'podcast_episode',
      deep_link: 'https://cdn.example.com/ep.mp3#t=12',
    });
    const citation = hitToCitation(hit);
    const href = sourceHref(citation);
    expect(readerHref(citation)).toBeNull();
    expect(href).toBe(
      sourceHref({
        ...bookCitation,
        kind: 'podcast_episode',
        deep_link: 'https://cdn.example.com/ep.mp3#t=12',
      }),
    );
    expect(href).toContain('start_ms=12000');
    expect(href).not.toContain('cdn.example.com');
  });

  it('does not open a pane for kind other', () => {
    expect(sourceHref(hitToCitation(bookHit({ kind: 'other' })))).toBeNull();
  });

  it('omits a locator that only repeats the document id', () => {
    const citation = hitToCitation(bookHit({ locator: { document_id: 42 } }));
    expect(citation.locator).toBeUndefined();
  });
});
