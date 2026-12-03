import { describe, expect, it } from 'vitest';

import { citationLabel, splitCitationMarkers, type CitationSegment } from './citation-markers';

function markers(segments: CitationSegment[]): number[] {
  return segments.filter((segment) => segment.kind === 'marker').map((segment) => segment.n);
}

function markdown(segments: CitationSegment[]): string {
  return segments
    .filter((segment) => segment.kind === 'markdown')
    .map((segment) => segment.text)
    .join('');
}

describe('splitCitationMarkers', () => {
  it('splits a marker out of the surrounding prose', () => {
    expect(splitCitationMarkers('See [1] now.')).toEqual([
      { kind: 'markdown', text: 'See ' },
      { kind: 'marker', n: 1 },
      { kind: 'markdown', text: ' now.' },
    ]);
  });

  it('leaves the quoted text in the markdown pieces', () => {
    const segments = splitCitationMarkers('He wrote [1] "a short quote".');
    expect(markers(segments)).toEqual([1]);
    expect(markdown(segments)).toBe('He wrote  "a short quote".');
  });

  it('skips markers inside a fenced block', () => {
    const segments = splitCitationMarkers('before\n```\ncode [1] stays\n```\nafter [2]');
    expect(markers(segments)).toEqual([2]);
    expect(markdown(segments)).toContain('code [1] stays');
  });

  it('skips the rest of an unclosed fence', () => {
    const segments = splitCitationMarkers('```\n[1]\n');
    expect(markers(segments)).toEqual([]);
    expect(markdown(segments)).toContain('[1]');
  });

  it('does not treat tildes as a fence', () => {
    expect(markers(splitCitationMarkers('use ~~~ [1] here'))).toEqual([1]);
  });

  it('does not treat inline backticks as a fence', () => {
    expect(markers(splitCitationMarkers('`[1]`'))).toEqual([1]);
  });

  it('splits adjacent markers', () => {
    expect(markers(splitCitationMarkers('See [1][2].'))).toEqual([1, 2]);
  });

  it('reads a multi-digit marker', () => {
    expect(markers(splitCitationMarkers('[12]'))).toEqual([12]);
  });

  it('ignores markers that are not bare digits', () => {
    expect(markers(splitCitationMarkers('no [a] or [] or [ 1 ]'))).toEqual([]);
  });
});

describe('citationLabel', () => {
  it('uses the trimmed title, or the number alone when the title is blank', () => {
    expect(citationLabel(1, 'River Notes')).toBe('[1] River Notes');
    expect(citationLabel(2, '  ')).toBe('[2]');
    expect(citationLabel(2, undefined)).toBe('[2]');
  });
});
