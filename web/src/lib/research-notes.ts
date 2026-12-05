/**
 * Lifts a trailing disagreement or limit out of an answer.
 *
 * The model is asked to end with one line, `Disagreement:` or `Limit:`, and
 * only then. The argument stays the page; that line is shown under it. A line
 * of either kind earlier in the answer is left where the model wrote it.
 */

export type ResearchNote = {
  kind: 'limit' | 'disagreement'
  text: string
}

const noteLine = /^(Limit|Disagreement):\s+(\S.*)$/

export function splitResearchNotes(content: string): { body: string; notes: ResearchNote[] } {
  const lines = content.split('\n')
  const notes: ResearchNote[] = []
  let i = lines.length
  while (i > 0 && lines[i - 1]?.trim() === '') i--
  while (i > 0) {
    const match = noteLine.exec(lines[i - 1]?.trim() ?? '')
    if (!match) break
    const label = match[1]
    const text = match[2]
    if (label === undefined || text === undefined) break
    notes.unshift({ kind: label === 'Limit' ? 'limit' : 'disagreement', text })
    i--
    while (i > 0 && lines[i - 1]?.trim() === '') i--
  }
  if (notes.length === 0) return { body: content, notes }
  return { body: lines.slice(0, i).join('\n').replace(/\s+$/, ''), notes }
}
