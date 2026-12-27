import { describe, expect, it } from 'vitest';
import type { CitationPayload } from './api';
import { parseReaderLocation, readerHref, sourceHref } from './reader-url';

const bookCitation: CitationPayload = {
  n: 1,
  quote: 'q',
  kind: 'book',
  document_id: 42,
  chunk_id: 9,
  deep_link: 'https://example.com/original',
  locator: {
    section_path: ['Part I', 'Chapter 2'],
    char_start: 1,
    char_end: 5,
    start_ms: 12000,
    end_ms: 15000,
  },
};

describe('parseReaderLocation', () => {
  it('reads document id, chunk id, and section path', () => {
    expect(
      parseReaderLocation('/read/42?chunk_id=9&section=Part+I&section=Chapter+2&char_start=1&char_end=5'),
    ).toEqual({
      documentId: 42,
      chunkId: 9,
      sectionPath: ['Part I', 'Chapter 2'],
      charStart: 1,
      charEnd: 5,
      startMs: undefined,
      endMs: undefined,
    });
  });

  it('returns null document id for unrelated paths', () => {
    expect(parseReaderLocation('/conversations/')).toEqual({
      documentId: null,
      chunkId: null,
      sectionPath: [],
      charStart: undefined,
      charEnd: undefined,
      startMs: undefined,
      endMs: undefined,
    });
  });
});

describe('readerHref', () => {
  it('builds a book reader path and keeps the deep link off it', () => {
    const href = readerHref(bookCitation);
    expect(href).not.toBeNull();
    expect(href!.startsWith('/read/42')).toBe(true);
    expect(href).toContain('start_ms=12000');
    expect(href).toContain('end_ms=15000');
    expect(href).not.toContain('example.com');
    expect(parseReaderLocation(href!)).toEqual({
      documentId: 42,
      chunkId: 9,
      sectionPath: ['Part I', 'Chapter 2'],
      charStart: 1,
      charEnd: 5,
      startMs: 12000,
      endMs: 15000,
      quote: 'q',
    });
  });

  it('builds article and report reader paths', () => {
    expect(readerHref({ ...bookCitation, kind: 'article' })!.startsWith('/read/42')).toBe(true);
    expect(readerHref({ ...bookCitation, kind: 'report' })!.startsWith('/read/42')).toBe(true);
  });

  it('returns null for media kinds and a missing or zero document id', () => {
    for (const kind of ['podcast_episode', 'video', 'documentary', 'other'] as const) {
      expect(readerHref({ ...bookCitation, kind })).toBeNull();
    }
    const { kind: _kind, ...missingKind } = bookCitation;
    expect(readerHref(missingKind)).toBeNull();
    expect(readerHref({ ...bookCitation, document_id: 0 })).toBeNull();
    const { document_id: _id, ...missingId } = bookCitation;
    expect(readerHref(missingId)).toBeNull();
  });

  it('keeps finite offsets and drops the rest', () => {
    const href = readerHref({
      ...bookCitation,
      locator: {
        section_path: ['Part I'],
        char_start: Number.NaN,
        char_end: Number.POSITIVE_INFINITY,
        start_ms: 0,
        end_ms: 15000,
      },
    });
    expect(href).toContain('section=Part+I');
    expect(href).toContain('start_ms=0');
    expect(href).toContain('end_ms=15000');
    expect(href).not.toContain('char_start');
    expect(href).not.toContain('char_end');
    expect(href).not.toContain('Infinity');
    expect(href).not.toContain('NaN');
  });

  it('returns a bare path when a book has no locator or chunk', () => {
    const href = readerHref({ n: 1, quote: 'q', kind: 'book', document_id: 7 });
    expect(href).toBe('/read/7?quote=q');
    expect(parseReaderLocation(href!)).toEqual({
      documentId: 7,
      chunkId: null,
      sectionPath: [],
      charStart: undefined,
      charEnd: undefined,
      startMs: undefined,
      endMs: undefined,
      quote: 'q',
    });
  });
});

describe('sourceHref', () => {
  it('matches the reader href for a book', () => {
    expect(sourceHref(bookCitation)).toBe(readerHref(bookCitation));
  });

  it('builds a media path and keeps the deep link off it', () => {
    for (const kind of ['podcast_episode', 'video', 'documentary'] as const) {
      const citation: CitationPayload = {
        ...bookCitation,
        kind,
        deep_link: 'https://cdn.example.com/ep.mp3#t=12',
      };
      const href = sourceHref(citation);
      expect(href).toEqual(expect.stringMatching(/^\/read\/42/));
      expect(href).toContain('start_ms=12000');
      expect(href).not.toContain('cdn.example.com');
      expect(readerHref(citation)).toBeNull();
      expect(parseReaderLocation(href!)).toEqual(
        expect.objectContaining({ startMs: 12000, endMs: 15000 }),
      );
    }
  });

  it('returns null for other and a bad document id', () => {
    expect(sourceHref({ ...bookCitation, kind: 'other' })).toBeNull();
    expect(sourceHref({ ...bookCitation, document_id: 0 })).toBeNull();
    const { document_id: _id, ...missingId } = bookCitation;
    expect(sourceHref(missingId)).toBeNull();
  });
});

describe('the citation quote', () => {
  it('travels on the reader path so the reader can mark the same span as the popover', () => {
    const citation: CitationPayload = { ...bookCitation, quote: 'beta gamma' }
    const href = readerHref(citation)!
    expect(href).toContain('quote=beta+gamma')
    expect(parseReaderLocation(href).quote).toBe('beta gamma')
  })

  it('is absent when the citation carries none', () => {
    const href = readerHref({ ...bookCitation, quote: '   ' })!
    expect(href).not.toContain('quote=')
    expect(parseReaderLocation(href).quote).toBeUndefined()
  })
})

describe('the citation claim', () => {
  it('travels on the reader path and comes back out of it', () => {
    const citation: CitationPayload = { ...bookCitation, claim: 'a methodology would be independent of time and place' };
    const href = readerHref(citation)!;
    expect(href).toContain('claim=a+methodology+would+be+independent+of+time+and+place');
    expect(parseReaderLocation(href).claim).toBe('a methodology would be independent of time and place');
  });

  it('is absent when the citation carries none, so a Browse open never inherits one', () => {
    const href = readerHref(bookCitation)!;
    expect(href).not.toContain('claim=');
    expect(parseReaderLocation(href).claim).toBeUndefined();
    expect(parseReaderLocation('/read/42').claim).toBeUndefined();
  });

  it('trims a blank claim away rather than writing an empty parameter', () => {
    const href = readerHref({ ...bookCitation, claim: '   ' })!;
    expect(href).not.toContain('claim=');
  });
});
