import type { InjectionKey } from 'vue'

import type { CitationPayload } from './api'

export type CitationContext = {
  citations: CitationPayload[]
  open: (citation: CitationPayload) => void
  /** fullscreen reads the citation without opening the side panel. */
  fullscreen?: (citation: CitationPayload) => void
}

export const citationContextKey: InjectionKey<CitationContext> = Symbol('tributary-citations')

/** Prefix of an in-answer citation link, e.g. `#cite-3`. */
export const citeHrefPrefix = '#cite-'

export function citeHref(n: number): string {
  return `${citeHrefPrefix}${n}`
}

export function citeNumber(href: string | undefined): number | null {
  if (!href || !href.startsWith(citeHrefPrefix)) {
    return null
  }
  const raw = href.slice(citeHrefPrefix.length)
  return /^\d+$/.test(raw) ? Number(raw) : null
}
