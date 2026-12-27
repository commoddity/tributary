import type { CitationPayload } from './api';

const readerKinds = new Set(['book', 'article', 'report']);

const mediaKinds = new Set(['podcast_episode', 'video', 'documentary']);

/** In-app reader path for a book, article, or report citation. */
export function readerHref(citation: CitationPayload): string | null {
  if (!citation.kind || !readerKinds.has(citation.kind)) {
    return null;
  }
  return documentReaderPath(citation);
}

/** Reader path for a citation. Media kinds use this; readerHref stays null for them. */
export function sourceHref(citation: CitationPayload): string | null {
  const reader = readerHref(citation);
  if (reader !== null) {
    return reader;
  }
  if (!citation.kind || !mediaKinds.has(citation.kind)) {
    return null;
  }
  return documentReaderPath(citation);
}

function documentReaderPath(citation: CitationPayload): string | null {
  const documentId = citation.document_id;
  if (typeof documentId !== 'number' || !Number.isInteger(documentId) || documentId <= 0) {
    return null;
  }
  const url = new URL(`/read/${documentId}`, 'http://local');
  const chunkId = citation.chunk_id;
  if (typeof chunkId === 'number' && Number.isInteger(chunkId) && chunkId > 0) {
    url.searchParams.set('chunk_id', String(chunkId));
  }
  const locator = citation.locator;
  for (const part of locator?.section_path ?? []) {
    url.searchParams.append('section', part);
  }
  setFiniteParam(url, 'char_start', locator?.char_start);
  setFiniteParam(url, 'char_end', locator?.char_end);
  setFiniteParam(url, 'start_ms', locator?.start_ms);
  setFiniteParam(url, 'end_ms', locator?.end_ms);
  setTextParam(url, 'claim', citation.claim);
  setTextParam(url, 'quote', citation.quote);
  return url.pathname + url.search;
}

function setTextParam(url: URL, key: string, value: string | undefined): void {
  const text = (value ?? '').trim();
  if (text !== '') {
    url.searchParams.set(key, text);
  }
}

function setFiniteParam(url: URL, key: string, value: number | undefined): void {
  if (typeof value === 'number' && Number.isFinite(value)) {
    url.searchParams.set(key, String(value));
  }
}

/** Parse /read/{id} and its query string from the current location. */
export function parseReaderLocation(href: string): {
  documentId: number | null;
  chunkId: number | null;
  sectionPath: string[];
  charStart?: number;
  charEnd?: number;
  startMs?: number;
  endMs?: number;
  claim?: string;
  quote?: string;
} {
  let url: URL;
  try {
    url = new URL(href, 'http://local');
  } catch {
    return {
      documentId: null,
      chunkId: null,
      sectionPath: [],
      charStart: undefined,
      charEnd: undefined,
      startMs: undefined,
      endMs: undefined,
      claim: undefined,
      quote: undefined,
    };
  }
  const match = url.pathname.match(/\/read\/(\d+)\/?$/);
  const documentId = match ? Number.parseInt(match[1] ?? '', 10) : null;
  const chunkRaw = url.searchParams.get('chunk_id');
  const chunkId = chunkRaw ? Number.parseInt(chunkRaw, 10) : null;
  const sectionPath = url.searchParams.getAll('section');
  const charStart = parseOptionalInt(url.searchParams.get('char_start'));
  const charEnd = parseOptionalInt(url.searchParams.get('char_end'));
  const startMs = parseOptionalInt(url.searchParams.get('start_ms'));
  const endMs = parseOptionalInt(url.searchParams.get('end_ms'));
  const claim = url.searchParams.get('claim')?.trim() ?? '';
  const quote = url.searchParams.get('quote')?.trim() ?? '';
  return {
    documentId,
    chunkId,
    sectionPath,
    charStart,
    charEnd,
    startMs,
    endMs,
    claim: claim === '' ? undefined : claim,
    quote: quote === '' ? undefined : quote,
  };
}

function parseOptionalInt(raw: string | null): number | undefined {
  if (raw === null || raw === '') {
    return undefined;
  }
  const n = Number.parseInt(raw, 10);
  return Number.isFinite(n) ? n : undefined;
}
