import { describe, expect, it } from 'vitest';
import {
  highlightRange,
  runeOffsetsToUtf16,
  splitParagraphs,
  splitParagraphsByRuneOffsets,
  splitParagraphsWithHighlight,
  utf16OffsetToRuneIndex,
} from './highlight';

describe('highlightRange', () => {
  it('highlights the full quote when truncated', () => {
    expect(highlightRange('short quote', 10, 20, true)).toEqual({
      before: '',
      mark: 'short quote',
      after: '',
    });
  });

  it('highlights char offsets when not truncated', () => {
    expect(highlightRange('alpha beta gamma', 6, 10, false)).toEqual({
      before: 'alpha ',
      mark: 'beta',
      after: ' gamma',
    });
  });

  it('clamps offsets past the text end', () => {
    expect(highlightRange('ab', 0, 99, false)).toEqual({
      before: '',
      mark: 'ab',
      after: '',
    });
  });
});

describe('runeOffsetsToUtf16', () => {
  it('maps ASCII rune offsets directly', () => {
    expect(runeOffsetsToUtf16('hello world', [0, 6])).toEqual([0, 6]);
  });

  it('accounts for astral characters consuming two UTF-16 units', () => {
    const emoji = '\u{1F600}';
    expect(runeOffsetsToUtf16(`${emoji} abc`, [0, 2])).toEqual([0, 3]);
  });

  it('sorts unordered offsets', () => {
    expect(runeOffsetsToUtf16('abcdef', [4, 0, 2])).toEqual([0, 2, 4]);
  });
});

describe('utf16OffsetToRuneIndex', () => {
  it('maps ASCII UTF-16 offsets directly', () => {
    expect(utf16OffsetToRuneIndex('hello', 3)).toBe(3);
  });

  it('accounts for astral characters consuming two UTF-16 units', () => {
    const emoji = '\u{1F600}';
    expect(utf16OffsetToRuneIndex(`${emoji} abc`, 3)).toBe(2);
  });
});

describe('splitParagraphsByRuneOffsets', () => {
  it('returns whole text when starts are missing or single', () => {
    expect(splitParagraphsByRuneOffsets('one two', undefined)).toEqual(['one two']);
    expect(splitParagraphsByRuneOffsets('one two', [0])).toEqual(['one two']);
  });

  it('splits text using rune offsets including astral characters', () => {
    expect(splitParagraphsByRuneOffsets('😀 one two', [0, 2])).toEqual(['😀 ', 'one two']);
  });

  it('handles empty text', () => {
    expect(splitParagraphsByRuneOffsets('', [0, 5])).toEqual([]);
  });
});

describe('splitParagraphs', () => {
  it('returns whole text without a mark when starts are absent', () => {
    expect(splitParagraphs('alpha beta', undefined)).toEqual([
      { before: 'alpha beta', mark: '', after: '' },
    ]);
  });

  it('returns one unmarked slice per paragraph when starts are present', () => {
    expect(splitParagraphs('alpha beta gamma delta', [0, 10])).toEqual([
      { before: 'alpha beta', mark: '', after: '' },
      { before: ' gamma delta', mark: '', after: '' },
    ]);
  });
});

describe('splitParagraphsWithHighlight', () => {
  it('marks headings from heading_starts without changing paragraph text', () => {
    const parts = splitParagraphs('alpha beta gamma delta', [0, 10], [10]);
    expect(parts).toEqual([
      { before: 'alpha beta', mark: '', after: '' },
      { before: ' gamma delta', mark: '', after: '' , heading: true },
    ]);
  });
  it('keeps single paragraph fallback when starts absent', () => {
    expect(splitParagraphsWithHighlight('alpha beta gamma', undefined, 6, 10, false)).toEqual([
      { before: 'alpha ', mark: 'beta', after: ' gamma' },
    ]);
  });

  it('splits highlight across a paragraph boundary', () => {
    const parts = splitParagraphsWithHighlight('alpha beta gamma delta', [0, 10], 6, 16, false);
    expect(parts).toEqual([
      { before: 'alpha ', mark: 'beta', after: '' },
      { before: '', mark: ' gamma', after: ' delta' },
    ]);
  });

  it('marks only the second paragraph when highlight is fully inside it', () => {
    const parts = splitParagraphsWithHighlight('alpha beta gamma delta', [0, 10], 12, 16, false);
    expect(parts).toEqual([
      { before: 'alpha beta', mark: '', after: '' },
      { before: ' g', mark: 'amma', after: ' delta' },
    ]);
  });

  it('highlights all paragraphs when truncated', () => {
    expect(splitParagraphsWithHighlight('aa bb cc', [0, 3], 0, 2, true)).toEqual([
      { before: '', mark: 'aa ', after: '' },
      { before: '', mark: 'bb cc', after: '' },
    ]);
  });
});
