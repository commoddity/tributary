import { describe, expect, it } from 'vitest';
import { parseReaderLocation } from './reader-url';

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
    });
  });

  it('returns null document id for unrelated paths', () => {
    expect(parseReaderLocation('/conversations/')).toEqual({
      documentId: null,
      chunkId: null,
      sectionPath: [],
      charStart: undefined,
      charEnd: undefined,
    });
  });
});