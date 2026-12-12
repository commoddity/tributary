import type { CitationPayload } from '@/lib/api'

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

export function compareQuestion(titles: string[]): string {
  const named =
    titles.length <= 1
      ? titles.join('')
      : `${titles.slice(0, -1).join(', ')} and ${titles[titles.length - 1]}`
  return `Compare ${named}: where do they agree, and where do they contradict each other?`
}

export function comparisonHint(left: string, right: string): string {
  if (left === '' || right === '') {
    return ''
  }
  return `The next research turn compares ${left} with ${right}. Type what you want asked about them.`
}

export function comparisonQuestion(typed: string, titles: string[]): string {
  const question = typed.trim()
  if (question !== '') {
    return question
  }
  return titles.length === 2 ? compareQuestion(titles) : question
}
