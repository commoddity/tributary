/**
 * Turns a citation into the details a reader needs before deciding whether to
 * open the source.
 *
 * The server sends the pieces separately and some are optional, so the order and
 * the omissions live here rather than in a template: a field that is missing must
 * disappear cleanly, not render as "undefined" or an empty row.
 */
import type { CitationPayload } from './api'

/** A downloadable file, as opposed to a page. */
const FILE_PATTERN = /\.(epub|pdf|mobi|azw3?)$/i

/**
 * isFileLink reports whether a server-resolved link points at a file.
 *
 * The query string and fragment are dropped before testing, because a page's
 * address can legitimately contain ".pdf" in its parameters while still being an
 * HTML page. Only the path decides.
 *
 * This is only ever a hint for which affordance to offer, never a permission
 * check: the server decides whether a link exists at all, and the extension is
 * the one part of that decision the client can see. A book's `source_link` is the
 * EPUB or PDF, while an article's is the page itself.
 */
export function isFileLink(url: string | undefined): boolean {
  if (!url) return false
  let path = url
  try {
    const parsed = new URL(url, 'https://placeholder.invalid')
    path = parsed.pathname
  } catch {
    // A relative or malformed value: fall back to the raw string, minus any
    // query and fragment.
    path = url.split(/[?#]/)[0] ?? ''
  }
  return FILE_PATTERN.test(path)
}

export type CitationAction = 'external' | 'expand' | 'download'

export type CitationDetails = {
  /** Publication name, e.g. "Hood Communist". Never the provider slug. */
  source: string
  title: string
  authors: string
  /** Publication date, already formatted for display. */
  date: string
  summary: string
  /** The outbound URL, when the server resolved one. */
  url: string
  quote: string
  /** True when the source is a file rather than a page. */
  isFile: boolean
}

/** formatDate renders an ISO date as "17 March 2026", or empty when unparseable. */
export function formatDate(iso: string | undefined): string {
  if (!iso) return ''
  const at = new Date(iso)
  if (Number.isNaN(at.getTime())) return ''
  return at.toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' })
}

/**
 * citationDetails assembles the popover model from one citation.
 *
 * `source` falls back to the payload's `source_name` only. The older `source`
 * field is the provider slug and is deliberately never used as a label.
 */
export function citationDetails(citation: CitationPayload): CitationDetails {
  const url = citation.source_link ?? ''
  return {
    source: (citation.source_name ?? '').trim(),
    title: (citation.title ?? '').trim(),
    authors: '',
    date: formatDate(citation.published_at),
    summary: (citation.summary ?? '').trim(),
    url,
    quote: (citation.quote ?? '').trim(),
    isFile: isFileLink(url),
  }
}

/**
 * citationActions decides which buttons a popover offers.
 *
 * Expand is always available: the reader can show the passage in context even
 * when there is no outbound link. External and download are mutually exclusive,
 * because the same server field is a page for an article and a file for a book,
 * and offering "open in a new tab" for an EPUB would download it instead of
 * showing anything.
 */
export function citationActions(details: CitationDetails): CitationAction[] {
  const actions: CitationAction[] = []
  if (details.url && !details.isFile) actions.push('external')
  if (details.url && details.isFile) actions.push('download')
  actions.push('expand')
  return actions
}

/** Tooltip copy for each action, so the affordance never needs explaining twice. */
export const ACTION_LABELS: Record<CitationAction, { label: string; hint: string }> = {
  external: { label: 'Open the original page', hint: 'Opens the source in a new tab' },
  download: { label: 'Download the file', hint: 'Downloads the book or report file' },
  expand: { label: 'Show in context', hint: 'Opens the passage in the reading panel' },
}

/**
 * citationReference is the one-line entry for the reference list, in the order a
 * reader expects: who wrote it, what it is called, where it was published, when,
 * and at what address.
 *
 * Every part is optional and an absent one is simply skipped, so a document with
 * only a title still produces a usable line. `citation.source` is never used:
 * that field is the provider slug.
 */
export function citationReference(citation: CitationPayload): {
  byline: string
  title: string
  publication: string
  date: string
  url: string
} {
  return {
    byline: '',
    title: (citation.title ?? '').trim(),
    publication: (citation.source_name ?? '').trim(),
    date: formatDate(citation.published_at),
    url: (citation.source_link ?? '').trim(),
  }
}
