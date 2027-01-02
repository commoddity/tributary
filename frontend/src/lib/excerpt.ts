
/** Characters of context kept on each side of the quote. */
const DEFAULT_PAD = 420

/** Sentence-ending punctuation followed by whitespace, or a paragraph break. */
const BOUNDARY = /[.!?]["'”’)]*\s+|\n\s*\n/g

export type Excerpt = {
  before: string
  mark: string
  after: string
}

/** normalize folds case, whitespace and quote variants, matching the server. */
export function normalize(s: string): string {
  return s
    .replace(/["'‘’“”]/g, '')
    .replace(/\s+/g, ' ')
    .trim()
    .toLowerCase()
}

/**
 * locate finds the quote in the text, tolerating typographic and whitespace
 * differences between what the model wrote and what the document contains.
 */
export function locate(text: string, quote: string): { start: number; end: number } | null {
  const needle = quote.trim()
  if (text === '' || needle === '') return null
  const direct = text.indexOf(needle)
  if (direct >= 0) return { start: direct, end: direct + needle.length }

  const folded = normalize(needle)
  if (folded === '') return null
  // Fall back to a word-by-word scan so a changed quote character or a
  // collapsed double space still finds its span.
  const words = folded.split(' ')
  const haystack = normalize(text)
  const at = haystack.indexOf(folded)
  if (at < 0) {
    // Try the first and last few words, which survives an elision in the middle.
    if (words.length > 4) {
      const head = words.slice(0, 3).join(' ')
      const tail = words.slice(-3).join(' ')
      const h = haystack.indexOf(head)
      const t = haystack.indexOf(tail, Math.max(0, h))
      if (h >= 0 && t >= 0) {
        return { start: mapFoldedIndex(text, h), end: mapFoldedIndex(text, t + tail.length) }
      }
    }
    return null
  }
  return { start: mapFoldedIndex(text, at), end: mapFoldedIndex(text, at + folded.length) }
}

/**
 * mapFoldedIndex converts an index in normalized text back to one in the
 * original, by walking both and counting the characters normalization kept.
 */
function mapFoldedIndex(text: string, foldedIndex: number): number {
  let kept = 0
  let pendingSpace = false
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]!
    if (/\s/.test(ch)) {
      pendingSpace = kept > 0
      continue
    }
    if (/["'‘’“”]/.test(ch)) {
      continue
    }
    if (pendingSpace) {
      kept += 1
      pendingSpace = false
      if (kept > foldedIndex) return i
    }
    kept += 1
    if (kept > foldedIndex) return i
  }
  return text.length
}

/** snapBack moves a position to the start of the sentence containing it. */
function snapBack(text: string, at: number): number {
  let best = 0
  for (const m of text.matchAll(BOUNDARY)) {
    const end = m.index! + m[0].length
    if (end > at) break
    best = end
  }
  return best
}

/** snapForward moves a position to the end of the sentence containing it. */
function snapForward(text: string, at: number): number {
  for (const m of text.matchAll(BOUNDARY)) {
    const end = m.index! + m[0].length
    if (end >= at) return end
  }
  return text.length
}

export function excerptAround(text: string, quote: string, pad: number = DEFAULT_PAD): Excerpt {
  const body = text.trim()
  if (body === '') return { before: '', mark: '', after: '' }

  const span = locate(body, quote)
  if (span === null) {
    const clipped = body.length > pad * 2 ? body.slice(0, pad * 2) : body
    return { before: clipped, mark: '', after: '' }
  }

  const start = snapBack(body, Math.max(0, span.start - pad))
  const end = snapForward(body, Math.min(body.length, span.end + pad))
  return {
    before: body.slice(start, span.start),
    mark: body.slice(span.start, span.end),
    after: body.slice(span.end, end),
  }
}
