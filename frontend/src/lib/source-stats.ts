import type { CitationPayload } from './api'
import type { CitedWork } from './citation-display'
import { kindLabel } from './kind-label'

export type SourceKindCount = { kind: string; label: string; count: number }

export type SourceStats = {
  works: number
  kinds: SourceKindCount[]
  dateRange: { earliest: string; latest: string } | null
  authors: number
}

const BOOK_FIRST = ['book', 'article']

function kindRank(kind: string): number {
  const index = BOOK_FIRST.indexOf(kind)
  return index === -1 ? BOOK_FIRST.length : index
}

function workCitations(work: CitedWork): CitationPayload[] {
  return work.citations
}

export function sourceStats(works: CitedWork[]): SourceStats {
  const byKind = new Map<string, number>()
  const authors = new Set<string>()
  let earliest: number | null = null
  let latest: number | null = null

  for (const work of works) {
    const citations = workCitations(work)
    const kind = (citations[0]?.kind ?? '').trim()
    if (kind !== '') {
      byKind.set(kind, (byKind.get(kind) ?? 0) + 1)
    }
    for (const citation of citations) {
      for (const name of citation.authors ?? []) {
        const trimmed = name.trim()
        if (trimmed !== '') authors.add(trimmed.toLowerCase())
      }
      const raw = citation.published_at
      if (raw === undefined || raw === null || raw === '') continue
      const at = new Date(raw)
      const year = at.getTime()
      if (Number.isNaN(year)) continue
      earliest = earliest === null ? year : Math.min(earliest, year)
      latest = latest === null ? year : Math.max(latest, year)
    }
  }

  const kinds = [...byKind.entries()]
    .map(([kind, count]) => ({ kind, label: kindLabel(kind), count }))
    .sort((a, b) => kindRank(a.kind) - kindRank(b.kind) || b.count - a.count)

  return {
    works: works.length,
    kinds,
    dateRange:
      earliest === null || latest === null
        ? null
        : {
            earliest: String(new Date(earliest).getUTCFullYear()),
            latest: String(new Date(latest).getUTCFullYear()),
          },
    authors: authors.size,
  }
}
