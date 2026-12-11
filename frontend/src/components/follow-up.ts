import type { CitationPayload } from '@/lib/api'

/**
 * One work a report cited, which the compare section offers as a choice.
 *
 * Distinct by document. A book cited from nine passages is one choice, not nine;
 * `firstN` is the citation number a reader saw first, so the chip can echo the
 * report they just read.
 */
export type CitedWork = {
  documentId: number
  title: string
  kind?: string
  firstN: number
}

/** citedWorks lists the distinct works a report cited, in first-citation order. */
export function citedWorks(citations: CitationPayload[]): CitedWork[] {
  const seen = new Map<number, CitedWork>()
  for (const citation of citations) {
    const documentId = citation.document_id
    if (typeof documentId !== 'number' || !Number.isInteger(documentId) || documentId <= 0) {
      // A citation with no document cannot be picked: the follow-up would have a title
      // and no way to scope to it.
      continue
    }
    if (seen.has(documentId)) {
      continue
    }
    seen.set(documentId, {
      documentId,
      title: citation.title?.trim() ?? '',
      kind: citation.kind,
      firstN: citation.n,
    })
  }
  return [...seen.values()]
}

/**
 * compareQuestion writes the comparison request for the works a reader picked.
 *
 * It names the works so the plan carries them as focus works, and asks for both
 * agreement and contradiction because that is what the compare-sources method is for:
 * a comparison that reports only agreement has not tested anything.
 */
export function compareQuestion(titles: string[]): string {
  const named =
    titles.length <= 1
      ? titles.join('')
      : `${titles.slice(0, -1).join(', ')} and ${titles[titles.length - 1]}`
  return `Compare ${named}: where do they agree, and where do they contradict each other?`
}

/**
 * comparisonHint is the one line under the pickers when a pair is set.
 *
 * It says what the next turn will do rather than quoting a question, because the reader
 * still writes that question: the pair scopes the search and tells the writer to set the
 * two works beside each other, and the typed text is what they are asked about.
 */
export function comparisonHint(left: string, right: string): string {
  if (left === '' || right === '') {
    return ''
  }
  return `The next research turn compares ${left} with ${right}. Type what you want asked about them.`
}

/**
 * comparisonQuestion is the turn's question when a comparison is set.
 *
 * A reader can set the pair and press send with nothing typed, in which case the turn
 * has no question at all — the comparison *is* the question, so the standard comparison
 * ask is used. Typed text wins, because it is what the reader actually asked.
 */
export function comparisonQuestion(typed: string, titles: string[]): string {
  const question = typed.trim()
  if (question !== '') {
    return question
  }
  return titles.length === 2 ? compareQuestion(titles) : question
}
