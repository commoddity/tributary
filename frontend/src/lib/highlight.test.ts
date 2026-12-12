import { describe, expect, it } from 'vitest';
import { highlightRange } from './highlight';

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
