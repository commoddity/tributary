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
  /** Document kind, e.g. "book" or "article". Empty when the record has none. */
  kind: string
  /** Section path joined for display. Empty when the locator has none. */
  section: string
  /** Publication date, already formatted for display. */
  date: string
  summary: string
  /**
   * Page URL for the external-link action. Prefer the document's own page
   * (`source_link` when it is not a file); otherwise the publication site
   * (`source_url`) when that is a page. Empty when neither qualifies.
   */
  externalUrl: string
  /** File URL for the download action, when `source_link` is a book/report file. */
  downloadUrl: string
  quote: string
}

/**
 * citationChipLabel is the text of the marker in the sentence.
 *
 * The model emits a passage number. This renders who wrote the passage and
 * which work it is, from the record, so the prose does not have to. A kind
 * other than book is included because a commentary and a primary text must
 * not look the same in the sentence. A passage with neither author nor title
 * falls back to the number.
 */
export function citationChipLabel(citation: CitationPayload): string {
  const who = shortAuthors(citation.authors)
  const title = (citation.title ?? '').trim()
  const kind = (citation.kind ?? '').trim()
  let label = ''
  if (who !== '' && title !== '') label = `${who}, ${title}`
  else label = title || who
  if (label !== '' && kind !== '' && kind !== 'book') label = `${label} · ${kind}`
  if (label === '') return `[${citation.n}]`
  return label
}

/**
 * worksRead lists each cited work once, in the order the citations arrive.
 *
 * Two passages of one document are one work. A document id is the identity
 * when the server sent one; otherwise the chip label is, which is all a
 * citation without a document id can be distinguished by.
 */
export function worksRead(citations: CitationPayload[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const citation of citations) {
    const label = citationChipLabel(citation)
    const id = citation.document_id
    const key = id !== undefined && id > 0 ? `d:${id}` : label
    if (seen.has(key)) continue
    seen.add(key)
    out.push(label)
  }
  return out
}

/** shortAuthors reduces a byline to surnames, which is what a chip can hold. */
function shortAuthors(authors: string[] | undefined): string {
  const names = (authors ?? []).map((name) => name.trim()).filter((name) => name !== '')
  const surnames = names.map(surname)
  if (surnames.length === 0) return ''
  if (surnames.length === 1) return surnames[0] ?? ''
  if (surnames.length === 2) return `${surnames[0]} and ${surnames[1]}`
  return `${surnames[0]} and others`
}

function surname(name: string): string {
  const parts = name.split(/\s+/).filter((part) => part !== '')
  return parts[parts.length - 1] ?? name
}

function sectionLabel(citation: CitationPayload): string {
  const path = citation.locator?.section_path ?? []
  return path.map((part) => part.trim()).filter((part) => part !== '').join(' · ')
}

/** formatAuthors joins a citation's authors for display, skipping blanks. */
export function formatAuthors(authors: string[] | undefined): string {
  if (!authors?.length) return ''
  return authors
    .map((name) => name.trim())
    .filter((name) => name !== '')
    .join(', ')
}

/** formatDate renders an ISO date as "17 March 2026", or empty when unparseable. */
export function formatDate(iso: string | undefined): string {
  if (!iso) return ''
  const at = new Date(iso)
  if (Number.isNaN(at.getTime())) return ''
  return at.toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' })
}

/** webURL reports whether a value is an absolute http(s) address. */
function webURL(value: string): boolean {
  if (!value) return false
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:'
  } catch {
    return false
  }
}

/**
 * pageURL picks a non-file http(s) address suitable for "open in a new tab".
 *
 * A book's `source_link` is the EPUB or PDF, so the publication site is the
 * fallback. An article's `source_link` is the page itself and wins. Only
 * absolute http(s) addresses qualify: a `javascript:` or `data:` value in a
 * citation field must never become an anchor, however it got there.
 */
function pageURL(citation: CitationPayload): string {
  const link = (citation.source_link ?? '').trim()
  if (webURL(link) && !isFileLink(link)) return link
  const site = (citation.source_url ?? '').trim()
  if (webURL(site) && !isFileLink(site)) return site
  return ''
}

/**
 * citationDetails assembles the popover model from one citation.
 *
 * `source` falls back to the payload's `source_name` only. The older `source`
 * field is the provider slug and is deliberately never used as a label.
 */
export function citationDetails(citation: CitationPayload): CitationDetails {
  const link = (citation.source_link ?? '').trim()
  return {
    source: (citation.source_name ?? '').trim(),
    title: (citation.title ?? '').trim(),
    authors: formatAuthors(citation.authors),
    kind: (citation.kind ?? '').trim(),
    section: sectionLabel(citation),
    date: formatDate(citation.published_at),
    summary: (citation.summary ?? '').trim(),
    externalUrl: pageURL(citation),
    downloadUrl: webURL(link) && isFileLink(link) ? link : '',
    quote: (citation.quote ?? '').trim(),
  }
}

/**
 * citationActions decides which buttons a popover offers.
 *
 * Expand is always available: the reader can show the passage in context even
 * when there is no outbound link. External and download are independent: a book
 * can offer both a publisher page and an EPUB download when each URL is present.
 */
export function citationActions(details: CitationDetails): CitationAction[] {
  const actions: CitationAction[] = []
  if (details.externalUrl) actions.push('external')
  if (details.downloadUrl) actions.push('download')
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
  const details = citationDetails(citation)
  return {
    byline: details.authors,
    title: details.title,
    publication: details.source,
    date: details.date,
    url: details.externalUrl || details.downloadUrl,
  }
}
