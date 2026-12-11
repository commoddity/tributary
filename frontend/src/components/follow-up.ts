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
