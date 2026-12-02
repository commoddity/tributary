/** Parse /read/{id} and its query string from the current location. */
export function parseReaderLocation(href: string): {
  documentId: number | null;
  chunkId: number | null;
  sectionPath: string[];
  charStart?: number;
  charEnd?: number;
} {
  let url: URL;
  try {
    url = new URL(href, 'http://local');
  } catch {
    return { documentId: null, chunkId: null, sectionPath: [] };
  }
  const match = url.pathname.match(/\/read\/(\d+)\/?$/);
  const documentId = match ? Number.parseInt(match[1] ?? '', 10) : null;
  const chunkRaw = url.searchParams.get('chunk_id');
  const chunkId = chunkRaw ? Number.parseInt(chunkRaw, 10) : null;
  const sectionPath = url.searchParams.getAll('section');
  const charStart = parseOptionalInt(url.searchParams.get('char_start'));
  const charEnd = parseOptionalInt(url.searchParams.get('char_end'));
  return { documentId, chunkId, sectionPath, charStart, charEnd };
}

function parseOptionalInt(raw: string | null): number | undefined {
  if (raw === null || raw === '') {
    return undefined;
  }
  const n = Number.parseInt(raw, 10);
  return Number.isFinite(n) ? n : undefined;
}