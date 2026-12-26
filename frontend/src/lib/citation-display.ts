import type { CitationPayload } from './api'

/** A downloadable file, as opposed to a page. */
const FILE_PATTERN = /\.(epub|pdf|mobi|azw3?)$/i

export function isFileLink(url: string | undefined): boolean {
  if (!url) return false
  let path: string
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
  /** Section path split into cleaned parts, for a nested contents list. */
  sectionPath: string[]
  /** Publication date, already formatted for display. */
  date: string
  summary: string
  externalUrl: string
  /** File URL for the download action, when `source_link` is a book/report file. */
  downloadUrl: string
  quote: string
  /** For a compilation, the work the passage reproduces and its authors. */
  reproducedWork: string
  reproducedAuthors: string
  /** Server-built claim the passage was quoted for. */
  claim: string
}

export function citationChipLabel(citation: CitationPayload): string {
  const who = shortAuthors(citation.authors)
  const title = (citation.title ?? '').trim()
  const kind = (citation.kind ?? '').trim()
  let label: string
  if (who !== '' && title !== '') label = `${who}, ${title}`
  else label = title || who
  if (label !== '' && kind !== '' && kind !== 'book') label = `${label} · ${kind}`
  if (label === '') return `[${citation.n}]`
  return label
}

export function worksRead(citations: CitationPayload[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const citation of citations) {
    const label = citationChipLabel(citation)
    const key = workKey(citation)
    if (seen.has(key)) continue
    seen.add(key)
    out.push(label)
  }
  return out
}

export type CitedWork = {
  /** The work's display name, without the byline. */
  title: string
  /** Author line, when the record has authors. */
  byline: string
  /** Every passage of this work, in citation-number order. */
  citations: CitationPayload[]
}

export function citedWorks(citations: CitationPayload[]): CitedWork[] {
  const order: string[] = []
  const byKey = new Map<string, CitedWork>()
  const seenNumbers = new Map<string, Set<number>>()
  for (const citation of citations) {
    const key = workKey(citation)
    let work = byKey.get(key)
    if (!work) {
      work = { title: workTitle(citation), byline: formatAuthors(citation.authors), citations: [] }
      byKey.set(key, work)
      seenNumbers.set(key, new Set())
      order.push(key)
    }
    const numbers = seenNumbers.get(key)
    if (numbers?.has(citation.n)) continue
    numbers?.add(citation.n)
    work.citations.push(citation)
  }
  for (const key of order) {
    byKey.get(key)?.citations.sort((a, b) => a.n - b.n)
  }
  return order.map((key) => byKey.get(key)).filter((work): work is CitedWork => work !== undefined)
}

/** workKey groups the copies of one work together: the same title by the same
 * authors is one entry however many documents it was ingested as, and otherwise
 * the document id (or title) keeps distinct works apart. */
function workKey(citation: CitationPayload): string {
  const title = (citation.title ?? '').trim().toLowerCase()
  if (title !== '') {
    const byline = (citation.authors ?? [])
      .map((name) => name.trim().toLowerCase())
      .filter((name) => name !== '')
      .join(',')
    return `t:${title}\u0000${byline}`
  }
  const id = citation.document_id
  if (id !== undefined && id > 0) return `d:${id}`
  return ''
}

/** workTitle is the work's name without the author, for a grouped entry. */
function workTitle(citation: CitationPayload): string {
  const title = (citation.title ?? '').trim()
  if (title !== '') return title
  const who = shortAuthors(citation.authors)
  return who !== '' ? who : `Passage ${citation.n}`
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

/** splitSectionPath trims each part and drops blanks, so a nested path reads
 * as parts rather than a flattened string. */
export function splitSectionPath(path: string[] | undefined): string[] {
  return (path ?? []).map((part) => part.trim()).filter((part) => part !== '')
}

function sectionLabel(citation: CitationPayload): string {
  return splitSectionPath(citation.locator?.section_path).join(' · ')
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
export function formatDate(iso: string | null | undefined): string {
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

function pageURL(citation: CitationPayload): string {
  const link = (citation.source_link ?? '').trim()
  if (webURL(link) && !isFileLink(link)) return link
  const site = (citation.source_url ?? '').trim()
  if (webURL(site) && !isFileLink(site)) return site
  return ''
}

export function citationDetails(citation: CitationPayload): CitationDetails {
  const link = (citation.source_link ?? '').trim()
  return {
    source: (citation.source_name ?? '').trim(),
    title: (citation.title ?? '').trim(),
    authors: formatAuthors(citation.authors),
    kind: (citation.kind ?? '').trim(),
    section: sectionLabel(citation),
    sectionPath: splitSectionPath(citation.locator?.section_path),
    date: formatDate(citation.published_at),
    summary: (citation.summary ?? '').trim(),
    externalUrl: pageURL(citation),
    downloadUrl: webURL(link) && isFileLink(link) ? link : '',
    quote: (citation.quote ?? '').trim(),
    reproducedWork: (citation.reproduced_work ?? '').trim(),
    reproducedAuthors: formatAuthors(citation.reproduced_authors),
    claim: (citation.claim ?? '').trim(),
  }
}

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

/** The download action names the kind it downloads, so a book reads as a book. */
export function downloadActionLabel(kind: string): string {
  return kind.trim().toLowerCase() === 'book' ? 'Download the book' : 'Download the file'
}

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
