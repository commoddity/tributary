import { feedSSE, type SSEMessage } from './sse';

export const AUTH_TOKEN_KEY = 'tributary.auth_token';

export type CitationLocator = {
  start_ms?: number;
  end_ms?: number;
  section_path?: string[];
  char_start?: number;
  char_end?: number;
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
  published_at?: string;
  kind?: string;
  document_id?: number;
  locator?: CitationLocator;
  deep_link?: string;
  /**
   * Server-resolved outbound link. It is the page for an article and the EPUB or
   * PDF for a book, which is why the download affordance keys on it rather than
   * sniffing an extension.
   */
  source_link?: string;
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

/** The structured part a research turn carries. */
export type ResearchTurnPayload = {
  job_id: string;
  question?: string;
  partial?: boolean;
  unanswered?: string[];
  summary?: string;
  sub_questions?: { id: string; text: string; rationale?: string }[];
  concepts?: { id?: string; term: string; kind: string; period?: string; sense?: string }[];
  works?: {
    title: string;
    author?: string;
    year?: number;
    in_corpus: boolean;
    /** True for a work the reader added, which is the only kind removable. */
    added_by_reader?: boolean;
  }[];
  relations?: { from: string; to: string; relation: string; sentence: string }[];
  method?: string;
  version?: string;
  state?: string;
  sections?: { title: string; blocks: { text: string; footnotes: number[] }[] }[];
  synthesis?: { text: string; footnotes: number[] }[];
  contradictions?: {
    claim_a: string;
    evidence_a: number;
    claim_b: string;
    evidence_b: number;
    note: string;
  }[];
  open_questions?: string[];
  exports?: Record<string, string>;
  /**
   * True on the progress turn that records a job giving up.
   *
   * A progress turn used to be prose with no payload, so a reloaded thread could
   * not tell a job still reading from one that had died — and the plan card kept
   * offering Start on a job that was already over.
   */
  failed?: boolean;
  /**
   * True when the harvest is confined to the plan's named works.
   *
   * False means the search stays corpus-wide and the report may cite works the
   * plan card never listed, so the card must not promise a closed set.
   */
  scoped?: boolean;
  /**
   * Works the corpus offers for this plan, found by searching its own ideas.
   *
   * The plan can only name works the model thought of; this is what the retrieval
   * layer will actually reach.
   */
  expect?: {
    title: string;
    author?: string;
    year?: number;
    in_corpus: boolean;
  }[];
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

export type RuntimeResponse = {
  chat: ChatRuntime;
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

// The access token lives in memory only, held by the auth store. These
// accessors exist so every call site keeps its shape; setToken is for tests and
// the legacy field during the sign-in migration.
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
    let raw: Record<string, unknown> = {};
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

export type PostChatInput = {
  message: string;
  conversationId?: string;
  kinds?: string[];
  sources?: string[];
  signal?: AbortSignal;
  onEvent: (ev: SSEMessage) => void | Promise<void>;
};

export type FacetsResponse = {
  topics: { slug: string; name: string; category: string; count: number }[];
  sources: { id: string; name: string; count: number }[];
  kinds: { kind: string; count: number }[];
  dates: { month: string; count: number }[];
  counts: { documents: number };
};

export async function listFacets(): Promise<FacetsResponse> {
  const res = await fetch('/v1/facets', { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as FacetsResponse;
}

export async function getRuntime(): Promise<RuntimeResponse> {
  const res = await fetch('/v1/runtime', { headers: authHeaders() });
  if (!res.ok) {
    throw await readAPIError(res);
  }
  return (await res.json()) as RuntimeResponse;
}

export type DocumentMeta = {
  id: number;
  title: string;
  kind: string;
  authors?: string[];
  source?: { id: string; name: string; url?: string };
  published_at?: string;
  language?: string;
  canonical_url?: string;
  media_url?: string;
};

export type ContentPage = {
  document_id: number;
  section?: string[];
  offset: number;
  text: string;
  next_offset?: number;
  truncated: boolean;
  deep_link?: string;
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
  opts: { section?: string[]; offset?: number; maxChars?: number } = {},
): Promise<ContentPage> {
  const params = new URLSearchParams();
  for (const part of opts.section ?? []) {
    params.append('section', part);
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
  published_at: string;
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

export async function postChat(input: PostChatInput): Promise<void> {
  const body: { message: string; conversation_id?: string; kinds?: string[]; sources?: string[] } = {
    message: input.message,
  };
  if (input.conversationId) {
    body.conversation_id = input.conversationId;
  }
  if (input.kinds && input.kinds.length > 0) {
    body.kinds = input.kinds;
  }
  if (input.sources && input.sources.length > 0) {
    body.sources = input.sources;
  }
  const res = await fetch('/v1/chat', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json', Accept: 'text/event-stream' }),
    body: JSON.stringify(body),
    signal: input.signal,
  });
  if (!res.ok) {
    const ctype = res.headers.get('Content-Type') ?? '';
    if (ctype.includes('application/json')) {
      throw await readAPIError(res);
    }
    throw new APIError(res.status, 'http_error', res.statusText || 'chat failed');
  }
  if (!res.body) {
    throw new APIError(502, 'no_body', 'empty response body');
  }
  const reader = res.body.getReader();
  for await (const ev of feedSSE(reader)) {
    await input.onEvent(ev);
  }
}