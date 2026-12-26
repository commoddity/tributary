export const AUTH_TOKEN_KEY = 'tributary.auth_token';

export type CitationLocator = {
  start_ms?: number;
  end_ms?: number;
  section_path?: string[];
  char_start?: number;
  char_end?: number;
  reproduced_work?: string;
  reproduced_authors?: string[];
};

export type CitationPayload = {
  n: number;
  chunk_id?: number;
  quote: string;
  title?: string;
  /** Filter identifier (the provider slug). Never shown in the UI. */
  source?: string;
  /** Publication display name, e.g. "Hood Communist". This is what a citation shows. */
  source_name?: string;
  /** The publication's site, for a reference line. */
  source_url?: string;
  /** The document's own abstract, shown in the citation popover. */
  summary?: string;
  /** Document authors, when the server has them. */
  authors?: string[];
  published_at?: string | null;
  kind?: string;
  document_id?: number;
  locator?: CitationLocator;
  deep_link?: string;
  source_link?: string;
  /** The work a compilation section reproduces, separate from its container. */
  reproduced_work?: string;
  reproduced_authors?: string[];
  /** The claim the passage was quoted for, built from server facts. */
  claim?: string;
};

export type ConversationSummary = {
  id: string;
  title?: string;
  created_at: string;
  updated_at: string;
  archived?: boolean;
};

export type ConversationMessage = {
  id: string;
  role: string;
  content: string;
  created_at: string;
  citations?: CitationPayload[];
  /** chat, research_plan, research_progress or research_report. */
  kind?: string;
  /** A research plan or report, rendered instead of plain prose. */
  payload?: ResearchTurnPayload;
};

/** ScopePayload is a job's stored ceiling, in the shape the setup strip renders. */
export type ScopePayload = {
  kinds?: string[];
  include_journalism?: boolean;
  published_after?: string;
  published_before?: string;
  range_stated?: boolean;
};

/** The structured part a research turn carries. */
export type ResearchTurnPayload = {
  job_id: string;
  question?: string;
  partial?: boolean;
  unanswered?: string[];
  summary?: string;
  /** What the job may read, written with the plan turn. */
  scope?: ScopePayload;
  sub_questions?: { id: string; text: string; rationale?: string }[];
  concepts?: {
    id: string;
    term: string;
    kind: string;
    period?: string;
    sense?: string;
    /** What the diagram node shows, which is not the sense restated. */
    gloss?: string;
    added_by_reader?: boolean;
  }[];
  works?: {
    title: string;
    author?: string;
    year?: number;
    in_corpus: boolean;
    /** True for a work the reader added, which is the only kind removable. */
    added_by_reader?: boolean;
  }[];
  relations?: { from: string; to: string; relation: string; sentence: string; why?: string }[];
  glossary?: { term: string; definition: string }[];
  method?: string;
  version?: string;
  state?: string;
  sections?: {
    title: string;
    /** The work or period this section speaks for, when the server sent one. */
    identity?: string;
    identity_kind?: 'work' | 'period' | 'sub_question';
    lens?: 'principal_tension' | 'both_sides' | 'what_would_shift' | 'evidence_supports' | 'remains_to_test';
    blocks: { text: string; footnotes: number[] }[];
  }[];
  synthesis?: { text: string; footnotes: number[] }[];
  contradictions?: {
    claim_a: string;
    evidence_a: number;
    extra_a?: number[];
    claim_b: string;
    evidence_b: number;
    extra_b?: number[];
    note: string;
  }[];
  open_questions?: string[];
  /** A reader's rewrite of an open question, keyed by the original text. */
  open_questions_edited?: Record<string, string>;
  /** Open questions a reader removed from future work. */
  open_questions_dismissed?: string[];
  exports?: Record<string, string>;
  failed?: boolean;
  scoped?: boolean;
  /** The reader's own choice to search only the named works, which scoped reports. */
  focus_only?: boolean;
  /** Works the reader excluded from the research, by title. */
  excluded_works?: string[];
  expect?: {
    title: string;
    author?: string;
    year?: number;
    in_corpus: boolean;
  }[];
  /** Suggested focus works the corpus search found, split into books and articles. */
  focus_suggestions?: {
    books?: { title: string; author?: string; year?: number; kind?: string; url?: string; in_corpus?: boolean; why?: string; score?: number }[];
    articles?: { title: string; author?: string; year?: number; kind?: string; url?: string; in_corpus?: boolean; why?: string; score?: number }[];
    loading?: boolean;
    none_reason?: string;
  };
  continues?: string;
  /** The same continuation in parts, so the chat can lay it out as lines. */
  continuation?: { question: string; summary?: string };
  /** True on a report that merges every earlier report in the thread. */
  compiled?: boolean;
  /** Which write produced this report. Above one, the turn replaced an earlier revision. */
  revision?: number;
  focus_works?: string[];
  /** The revision round a progress turn opened. Zero on a turn that is not one. */
  rounds?: number;
  /** The gaps a review round found, as that round reported them. */
  gaps?: string[];
  /** The claims a review round found unsupported. */
  unsupported?: string[];
  /** The items the report finished with still open, which its card lists. */
  unresolved?: string[];
  /** True on the progress turn that records a reader stopping the job. */
  stopped?: boolean;
  /** How many sub-questions finished before the stop. */
  reading?: number;
  /** How many passages were kept before the stop. */
  evidence?: number;
};

export type ConversationDetail = {
  id: string;
  created_at: string;
  updated_at: string;
  messages: ConversationMessage[];
};

export type ChatRuntime = {
  mode: 'fake' | 'live' | 'unconfigured';
  provider?: string;
  model?: string;
  missing_api_keys?: string[];
  ready: boolean;
};

/** DebugRuntime reports the debug switches this instance has turned on. */
export type DebugRuntime = {
  research_export: boolean;
};

export type RuntimeResponse = {
  chat: ChatRuntime;
  debug?: DebugRuntime;
};

export class APIError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

let memoryToken = '';

export function getToken(): string {
  return memoryToken;
}

export function setToken(value: string): void {
  memoryToken = value;
}

export function authHeaders(extra: Record<string, string> = {}): Record<string, string> {
  const headers: Record<string, string> = { ...extra };
  const token = getToken();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}

// onAuthStatus is called for the three auth outcomes the shell renders. The
// session module installs it at startup; tests leave it unset.
type AuthStatusHandler = (status: number, body: Record<string, unknown>) => void;
let authStatusHandler: AuthStatusHandler | null = null;

export function setAuthStatusHandler(handler: AuthStatusHandler | null): void {
  authStatusHandler = handler;
}

async function readAPIError(res: Response): Promise<APIError> {
  let code = 'unknown';
  let message = res.statusText || 'request failed';
  try {
    // The API writes `error` for most refusals and `code` for the usage limit.
    // Reading only `error` lost the limit, so a 429 arrived at the UI with no
    // code and could not be given its own sentence.
    const body = (await res.json()) as { error?: string; code?: string; message?: string };
    if (body.error) {
      code = body.error;
    } else if (body.code) {
      code = body.code;
    }
    if (body.message) {
      message = body.message;
    }
  } catch {
    // keep defaults
  }
  const error = new APIError(res.status, code, message);
  if (authStatusHandler && (res.status === 401 || res.status === 403 || res.status === 429)) {
    let raw: Record<string, unknown>
    try {
      raw = JSON.parse(error.message) as Record<string, unknown>;
    } catch {
      raw = {};
    }
    authStatusHandler(res.status, raw);
  }
  return error;
}

export async function listConversations(limit = 20): Promise<ConversationSummary[]> {
  const res = await fetch(`/v1/conversations?limit=${limit}`, {
    headers: authHeaders(),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  const data = (await res.json()) as { conversations: ConversationSummary[] };
  return data.conversations ?? [];
}

export async function getConversation(id: string): Promise<ConversationDetail> {
  const res = await fetch(`/v1/conversations/${encodeURIComponent(id)}`, {
    headers: authHeaders(),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as ConversationDetail;
}

export async function setConversationArchived(id: string, archived: boolean): Promise<void> {
  const res = await fetch(`/v1/conversations/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { ...authHeaders(), 'Content-Type': 'application/json' },
    body: JSON.stringify({ archived }),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
}

export async function deleteConversation(id: string): Promise<void> {
  const res = await fetch(`/v1/conversations/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
}

export type FacetsResponse = {
  topics: { slug: string; name: string; category: string; count: number }[];
  sources: { id: string; name: string; count: number }[];
  kinds: { kind: string; count: number }[];
  dates: { month: string; count: number }[];
  counts: { documents: number; journalism: number };
};

export async function listFacets(): Promise<FacetsResponse> {
  const res = await fetch('/v1/facets', { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as FacetsResponse;
}

export type CorpusStatsResponse = {
  documents: number;
  chunks: number;
  embedded_chunks: number;
  pending_embedding: number;
  database_size_bytes: number;
  kinds: { kind: string; count: number }[];
  active_embedding: {
    model_id: string;
    dimensions: number;
    endpoint_label: string;
  } | null;
};

export async function getCorpusStats(): Promise<CorpusStatsResponse> {
  const res = await fetch('/v1/corpus/stats', { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as CorpusStatsResponse;
}

export async function getRuntime(): Promise<RuntimeResponse> {
  const res = await fetch('/v1/runtime', { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as RuntimeResponse;
}

export type DocumentSection = {
  ordinal: number;
  path: string[];
  title: string;
};

export type DocumentMeta = {
  id: number;
  title: string;
  kind: string;
  authors?: string[];
  source?: { id: string; name: string; url?: string };
  published_at?: string | null;
  language?: string;
  canonical_url?: string;
  media_url?: string;
  sections?: DocumentSection[];
};

export type ContentPage = {
  document_id: number;
  section?: string[];
  offset: number;
  text: string;
  next_offset?: number;
  truncated: boolean;
  deep_link?: string;
  paragraph_starts?: number[];
  heading_starts?: number[];
};

export type ExpandUnit = {
  chunk_id: number;
  title: string;
  kind: string;
  text: string;
  locator: {
    document_id: number;
    section_path?: string[];
    char_start?: number;
    char_end?: number;
    start_ms?: number;
    end_ms?: number;
  };
  deep_link?: string;
  truncated: boolean;
};

export async function getDocument(id: number): Promise<DocumentMeta> {
  const res = await fetch(`/v1/documents/${id}`, { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as DocumentMeta;
}

export async function getDocumentContent(
  id: number,
  opts: { section?: string[]; sectionOrdinal?: number; offset?: number; maxChars?: number } = {},
): Promise<ContentPage> {
  const params = new URLSearchParams();
  for (const part of opts.section ?? []) {
    params.append('section', part);
  }
  if (opts.sectionOrdinal !== undefined) {
    params.set('section_ordinal', String(opts.sectionOrdinal));
  }
  if (opts.offset !== undefined) {
    params.set('offset', String(opts.offset));
  }
  if (opts.maxChars !== undefined) {
    params.set('max_chars', String(opts.maxChars));
  }
  const q = params.toString();
  const res = await fetch(`/v1/documents/${id}/content${q ? `?${q}` : ''}`, { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as ContentPage;
}

export async function expandChunk(chunkId: number): Promise<ExpandUnit> {
  const res = await fetch('/v1/expand', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ chunk_id: chunkId }),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as ExpandUnit;
}

export type SearchRank = {
  rank: number;
  score: number;
};

export type SearchHit = {
  chunk_id: number;
  document_id: number;
  title: string;
  kind: string;
  source: string;
  authors: string[];
  published_at: string | null;
  snippet: string;
  locator: {
    document_id: number;
    section_path?: string[];
    char_start?: number;
    char_end?: number;
    start_ms?: number;
    end_ms?: number;
  };
  deep_link: string;
  score: number;
  rank_sources: {
    bm25: SearchRank | null;
    vector: SearchRank | null;
    rerank: SearchRank | null;
  };
};

export type BrowseDocument = {
  id: number;
  title: string;
  authors: string[];
  kind: string;
  source_name: string;
  published_at: string | null;
  date_precision?: string;
  canonical_url?: string;
  media_url?: string;
  favourited_at?: string | null;
  score?: number;
};

export type BrowseResponse = {
  documents: BrowseDocument[];
  total: number;
  page: number;
  per_page: number;
  resolved?: BrowseDocument[];
};

export type BrowseSort = 'date_desc' | 'date_asc' | 'author' | 'publication' | 'title' | 'relevance';

export async function listDocuments(input: {
  q?: string;
  kind?: string;
  sort?: BrowseSort;
  page?: number;
  limit?: number;
  resolve?: string[];
} = {}): Promise<BrowseResponse> {
  const params = new URLSearchParams();
  if (input.q && input.q.trim() !== '') params.set('q', input.q.trim());
  for (const kind of input.kind ? [input.kind] : []) {
    if (kind) params.append('kind', kind);
  }
  if (input.sort && input.sort !== 'date_desc') params.set('sort', input.sort);
  for (const title of input.resolve ?? []) {
    if (title.trim() !== '') params.append('resolve', title.trim());
  }
  if (input.page !== undefined) params.set('page', String(input.page));
  if (input.limit !== undefined) params.set('limit', String(input.limit));
  const q = params.toString();
  const res = await fetch(`/v1/documents${q ? `?${q}` : ''}`, { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as BrowseResponse;
}

export async function listFavourites(
  page = 1,
  limit = 32,
  sort: BrowseSort = 'date_desc',
): Promise<BrowseResponse> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (sort !== 'date_desc') params.set('sort', sort);
  const res = await fetch(`/v1/favourites?${params.toString()}`, { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as BrowseResponse;
}

export async function addFavourite(documentId: number): Promise<void> {
  const res = await fetch('/v1/favourites', {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ document_id: documentId }),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
}

export async function removeFavourite(documentId: number): Promise<void> {
  const res = await fetch(`/v1/favourites/${documentId}`, {
    method: 'DELETE',
    headers: authHeaders(),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
}

export type SearchResponse = {
  results: SearchHit[];
  warnings: string[];
  meta: {
    took_ms: number;
    reranked: boolean;
  };
};

export async function postSearch(input: {
  q: string;
  kinds?: string[];
  sources?: string[];
}): Promise<SearchResponse> {
  const body: { q: string; kinds?: string[]; sources?: string[] } = { q: input.q };
  if (input.kinds && input.kinds.length > 0) {
    body.kinds = input.kinds;
  }
  if (input.sources && input.sources.length > 0) {
    body.sources = input.sources;
  }
  const res = await fetch('/v1/search', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as SearchResponse;
}
