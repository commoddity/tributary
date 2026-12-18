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

/**
 * Convert Unicode code-point offsets into UTF-16 code-unit indices so
 * astral characters do not shift JavaScript string slices.
 */
export function runeOffsetsToUtf16(text: string, runeOffsets: number[]): number[] {
  if (runeOffsets.length === 0) {
    return [];
  }
  const sorted = [...runeOffsets].sort((a, b) => a - b);
  const out: number[] = [];
  let runeIndex = 0;
  let utf16Index = 0;
  let target = 0;
  while (target < sorted.length) {
    while (runeIndex < sorted[target] && utf16Index < text.length) {
      const code = text.codePointAt(utf16Index);
      if (code === undefined) {
        break;
      }
      utf16Index += code > 0xffff ? 2 : 1;
      runeIndex += 1;
    }
    out.push(utf16Index);
    target += 1;
  }
  return out;
}

/**
 * Convert a UTF-16 code-unit index into a Unicode code-point offset.
 */
export function utf16OffsetToRuneIndex(text: string, utf16Index: number): number {
  let runeIndex = 0;
  let index = 0;
  const limit = Math.min(utf16Index, text.length);
  while (index < limit) {
    const code = text.codePointAt(index);
    if (code === undefined) {
      break;
    }
    index += code > 0xffff ? 2 : 1;
    runeIndex += 1;
  }
  return runeIndex;
}

/** Split text into paragraph slices using rune offsets (code points). */
export function splitParagraphsByRuneOffsets(text: string, starts: number[] | undefined): string[] {
  if (!text) {
    return [];
  }
  if (!starts || starts.length < 2) {
    return [text];
  }
  const utf16 = runeOffsetsToUtf16(text, starts);
  if (utf16.length < 2 || utf16[0] !== 0) {
    return [text];
  }
  const out: string[] = [];
  for (let i = 0; i < utf16.length; i++) {
    const from = utf16[i]!;
    const to = i + 1 < utf16.length ? utf16[i + 1]! : text.length;
    out.push(text.slice(from, to));
  }
  return out;
}

export type ParagraphParts = {
  before: string;
  mark: string;
  after: string;
};

/**
 * Split text into per-paragraph slices with no highlighted span.
 */
export function splitParagraphs(text: string, starts: number[] | undefined): ParagraphParts[] {
  if (!text) {
    return [];
  }
  return splitParagraphsByRuneOffsets(text, starts).map((paragraph) => ({
    before: paragraph,
    mark: '',
    after: '',
  }));
}

/**
 * Build per-paragraph before/mark/after slices for a highlight crossing
 * a paragraph break; offsets are UTF-16 code units.
 */
export function splitParagraphsWithHighlight(
  text: string,
  starts: number[] | undefined,
  start: number | undefined,
  end: number | undefined,
  truncated: boolean,
): ParagraphParts[] {
  const paragraphs = splitParagraphsByRuneOffsets(text, starts);
  if (paragraphs.length <= 1) {
    return [highlightRange(text, start, end, truncated)];
  }
  let s = truncated ? 0 : (start ?? 0);
  let e = truncated ? text.length : (end ?? text.length);
  if (s < 0) s = 0;
  if (e > text.length) e = text.length;
  if (e < s) e = s;

  const out: ParagraphParts[] = [];
  let cursor = 0;
  for (const p of paragraphs) {
    const pStart = cursor;
    const pEnd = cursor + p.length;
    cursor = pEnd;
    if (truncated) {
      out.push({ before: '', mark: p, after: '' });
      continue;
    }
    const localStart = Math.max(0, Math.min(p.length, s - pStart));
    const localEnd = Math.max(0, Math.min(p.length, e - pStart));
    if (localEnd <= localStart) {
      if (e <= pStart) {
        out.push({ before: '', mark: '', after: p });
      } else if (s >= pEnd) {
        out.push({ before: p, mark: '', after: '' });
      } else {
        out.push({ before: p, mark: '', after: '' });
      }
      continue;
    }
    out.push({
      before: p.slice(0, localStart),
      mark: p.slice(localStart, localEnd),
      after: p.slice(localEnd),
    });
  }
  return out;
}
