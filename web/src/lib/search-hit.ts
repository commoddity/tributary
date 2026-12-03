import type { CitationLocator, CitationPayload, SearchHit } from './api';

export function hitToCitation(hit: SearchHit): CitationPayload {
  const citation: CitationPayload = {
    n: 1,
    quote: hit.snippet,
    chunk_id: hit.chunk_id,
    document_id: hit.document_id,
    title: hit.title,
    kind: hit.kind,
    source: hit.source,
    published_at: hit.published_at,
    deep_link: hit.deep_link,
  };
  const locator = citationLocator(hit);
  if (locator) {
    citation.locator = locator;
  }
  return citation;
}

function citationLocator(hit: SearchHit): CitationLocator | undefined {
  const source = hit.locator;
  const locator: CitationLocator = {};
  if (source.section_path !== undefined) {
    locator.section_path = source.section_path;
  }
  if (source.char_start !== undefined) {
    locator.char_start = source.char_start;
  }
  if (source.char_end !== undefined) {
    locator.char_end = source.char_end;
  }
  if (source.start_ms !== undefined) {
    locator.start_ms = source.start_ms;
  }
  if (source.end_ms !== undefined) {
    locator.end_ms = source.end_ms;
  }
  if (
    locator.section_path === undefined &&
    locator.char_start === undefined &&
    locator.char_end === undefined &&
    locator.start_ms === undefined &&
    locator.end_ms === undefined
  ) {
    return undefined;
  }
  return locator;
}
