import { locate, normalize } from './excerpt'
import { utf16OffsetToRuneIndex } from './highlight'

export type HighlightInput = {
  text: string
  offset?: number
  quote?: string
  charStart?: number
  charEnd?: number
}

export type HighlightSpan = {
  start: number
  end: number
}

function runeToUtf16(text: string, runeIndex: number): number {
  if (runeIndex <= 0) return 0
  const total = Array.from(text).length
  if (runeIndex >= total) return text.length
  let rune = 0
  let utf16 = 0
  while (utf16 < text.length && rune < runeIndex) {
    const code = text.codePointAt(utf16)
    if (code === undefined) break
    utf16 += code > 0xffff ? 2 : 1
    rune += 1
  }
  return utf16
}

function storedSpan(input: HighlightInput): HighlightSpan | null {
  const { charStart, charEnd } = input
  if (charStart === undefined || charEnd === undefined) return null
  if (!Number.isFinite(charStart) || !Number.isFinite(charEnd)) return null
  if (charEnd <= charStart) return null
  const base = input.offset ?? 0
  const localStart = charStart - base
  const localEnd = charEnd - base
  const runeLength = Array.from(input.text).length
  if (localEnd <= 0 || localStart >= runeLength) return null
  const clampedStart = Math.max(0, localStart)
  const clampedEnd = Math.min(runeLength, localEnd)
  return {
    start: runeToUtf16(input.text, clampedStart),
    end: runeToUtf16(input.text, clampedEnd),
  }
}

export function resolveHighlight(input: HighlightInput): HighlightSpan | null {
  if (input.text === '') return null
  const stored = storedSpan(input)
  const quote = (input.quote ?? '').trim()
  if (stored !== null) {
    if (quote === '') return stored
    const candidate = input.text.slice(stored.start, stored.end)
    if (normalize(candidate) === normalize(quote)) return stored
  }
  if (quote === '') return null
  return locate(input.text, quote)
}

export function highlightRuneBounds(
  text: string,
  span: HighlightSpan,
): { start: number; end: number } {
  return {
    start: utf16OffsetToRuneIndex(text, span.start),
    end: utf16OffsetToRuneIndex(text, span.end),
  }
}
