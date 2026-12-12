/**
 * Split text into before, highlighted, and after for safe DOM text nodes.
 * When truncated, the visible passage is the quote — highlight all of it.
 */
export function highlightRange(
  text: string,
  start: number | undefined,
  end: number | undefined,
  truncated: boolean,
): { before: string; mark: string; after: string } {
  if (!text) {
    return { before: '', mark: '', after: '' };
  }
  if (truncated) {
    return { before: '', mark: text, after: '' };
  }
  const len = text.length;
  let s = start ?? 0;
  let e = end ?? len;
  if (s < 0) {
    s = 0;
  }
  if (e > len) {
    e = len;
  }
  if (s >= e) {
    return { before: text, mark: '', after: '' };
  }
  return {
    before: text.slice(0, s),
    mark: text.slice(s, e),
    after: text.slice(e),
  };
}
