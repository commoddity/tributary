import type { CitationPayload } from './api'

export type ThreadCitation = CitationPayload & {
  round?: number
}

export type ThreadSourceMessage = {
  kind?: string
  payload?: { compiled?: boolean }
  citations: CitationPayload[]
}

/** threadSources lists every citation in a thread, stamped with the research
 * round that added it. A compiled report is skipped: its citations are copies
 * of the reports already in the thread. */
export function threadSources(messages: ThreadSourceMessage[]): ThreadCitation[] {
  const out: ThreadCitation[] = []
  let round = 0
  for (const message of messages) {
    if (message.kind === 'research_report' && message.payload?.compiled === true) {
      continue
    }
    if (message.kind === 'research_report') {
      round += 1
    }
    for (const citation of message.citations) {
      if (round > 0) {
        out.push({ ...citation, round })
      } else {
        out.push(citation)
      }
    }
  }
  return out
}
