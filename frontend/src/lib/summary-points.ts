export function summaryPoints(raw: string | undefined): string[] {
  const trimmed = (raw ?? '').trim()
  if (trimmed === '') return []
  const lines = trimmed
    .split(/\n+/)
    .map((line) => line.replace(/^[-*•·\s]+/, '').trim())
    .filter((line) => line !== '')
  if (lines.length > 1) return lines
  return splitSentences(trimmed)
}

/** splitSentences breaks a paragraph at sentence-ending punctuation followed by
 * a capital letter or an opening quote, so initials and abbreviations stay put. */
function splitSentences(paragraph: string): string[] {
  const out: string[] = []
  let start = 0
  for (let i = 0; i < paragraph.length; i++) {
    const ch = paragraph[i]
    if (ch !== '.' && ch !== '!' && ch !== '?') continue
    let next = i + 1
    while (next < paragraph.length && ['"', "'", ')'].includes(paragraph[next]!)) next++
    if (next >= paragraph.length) break
    if (paragraph[next] !== ' ') continue
    while (next < paragraph.length && paragraph[next] === ' ') next++
    if (next >= paragraph.length) break
    if (/[A-Z"'([]/.test(paragraph[next]!)) {
      const cut = paragraph.slice(start, i + 1).trim()
      if (cut !== '') out.push(cut)
      start = next
      i = next - 1
    }
  }
  const tail = paragraph.slice(start).trim()
  if (tail !== '') out.push(tail)
  return out.length > 0 ? out : [paragraph]
}
