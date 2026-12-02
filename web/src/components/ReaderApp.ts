import {
  APIError,
  expandChunk,
  getDocument,
  getDocumentContent,
  type DocumentMeta,
  type ExpandUnit,
} from '../lib/api';
import { focusAuthTokenField, mountAuthTokenField } from './AuthTokenField';
import { highlightRange } from '../lib/highlight';
import { parseReaderLocation } from '../lib/reader-url';

type ReaderLoad =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'ready'; meta: DocumentMeta; text: string; truncated: boolean; charStart?: number; charEnd?: number; deepLink?: string }
  | { kind: 'error'; message: string };

function renderPassage(container: HTMLElement, text: string, start?: number, end?: number, truncated?: boolean): void {
  const { before, mark, after } = highlightRange(text, start, end, truncated ?? false);
  container.replaceChildren();
  if (before) {
    container.append(document.createTextNode(before));
  }
  if (mark) {
    const el = document.createElement('mark');
    el.className = 'reader-highlight';
    el.textContent = mark;
    container.append(el);
  }
  if (after) {
    container.append(document.createTextNode(after));
  }
}

function appendMeta(dl: HTMLElement, label: string, value: string): void {
  const dt = document.createElement('dt');
  dt.textContent = label;
  const dd = document.createElement('dd');
  dd.textContent = value;
  dl.append(dt, dd);
}

export function mountReaderApp(root: HTMLElement): void {
  const parsed = parseReaderLocation(window.location.pathname + window.location.search);
  const authMount = document.createElement('div');
  authMount.className = 'auth-token-host';
  mountAuthTokenField(authMount);

  const statusEl = document.createElement('p');
  statusEl.className = 'reader-status';
  statusEl.setAttribute('role', 'status');

  const errorEl = document.createElement('div');
  errorEl.className = 'reader-error';
  errorEl.setAttribute('role', 'alert');
  errorEl.hidden = true;

  const metaDl = document.createElement('dl');
  metaDl.className = 'reader-meta';
  metaDl.hidden = true;

  const passage = document.createElement('article');
  passage.className = 'reader-passage';
  passage.setAttribute('aria-busy', 'true');

  const links = document.createElement('p');
  links.className = 'reader-links';
  links.hidden = true;

  root.append(authMount, statusEl, errorEl, metaDl, passage, links);

  function setState(next: ReaderLoad): void {
    errorEl.hidden = true;
    metaDl.hidden = true;
    links.hidden = true;
    passage.setAttribute('aria-busy', 'true');
    passage.replaceChildren();

    if (next.kind === 'loading') {
      statusEl.textContent = 'Loading…';
      return;
    }
    if (next.kind === 'error') {
      statusEl.textContent = '';
      errorEl.hidden = false;
      errorEl.textContent = next.message;
      passage.setAttribute('aria-busy', 'false');
      return;
    }
    if (next.kind === 'ready') {
      statusEl.textContent = '';
      metaDl.hidden = false;
      metaDl.replaceChildren();
      appendMeta(metaDl, 'Title', next.meta.title);
      if (next.meta.authors?.length) {
        appendMeta(metaDl, 'Authors', next.meta.authors.join(', '));
      }
      if (next.meta.source?.name) {
        appendMeta(metaDl, 'Source', next.meta.source.name);
      }
      if (next.meta.published_at) {
        appendMeta(metaDl, 'Published', next.meta.published_at.slice(0, 10));
      }
      renderPassage(passage, next.text, next.charStart, next.charEnd, next.truncated);
      passage.setAttribute('aria-busy', 'false');
      if (next.deepLink && next.deepLink.startsWith('http')) {
        links.hidden = false;
        const a = document.createElement('a');
        a.href = next.deepLink;
        a.textContent = 'Open original';
        a.target = '_blank';
        a.rel = 'noopener noreferrer';
        links.replaceChildren(a);
      }
    }
  }

  async function loadFromExpand(chunkId: number, docId: number | null): Promise<void> {
    const unit: ExpandUnit = await expandChunk(chunkId);
    if (docId !== null && unit.locator.document_id !== docId) {
      throw new APIError(400, 'mismatch', 'chunk does not belong to this document');
    }
    const meta = await getDocument(unit.locator.document_id);
    setState({
      kind: 'ready',
      meta,
      text: unit.text,
      truncated: unit.truncated,
      charStart: unit.locator.char_start,
      charEnd: unit.locator.char_end,
      deepLink: unit.deep_link,
    });
  }

  async function loadFromContent(docId: number, sectionPath: string[], charStart?: number, charEnd?: number): Promise<void> {
    const meta = await getDocument(docId);
    const page = await getDocumentContent(docId, {
      section: sectionPath.length ? sectionPath : undefined,
      maxChars: 20000,
    });
    setState({
      kind: 'ready',
      meta,
      text: page.text,
      truncated: page.truncated,
      charStart,
      charEnd,
      deepLink: page.deep_link,
    });
  }

  async function load(): Promise<void> {
    if (parsed.documentId === null || !Number.isFinite(parsed.documentId) || parsed.documentId <= 0) {
      setState({ kind: 'error', message: 'Enter a valid reader URL with a document id.' });
      return;
    }
    setState({ kind: 'loading' });
    try {
      if (parsed.chunkId !== null && Number.isFinite(parsed.chunkId) && parsed.chunkId > 0) {
        await loadFromExpand(parsed.chunkId, parsed.documentId);
        return;
      }
      await loadFromContent(parsed.documentId, parsed.sectionPath, parsed.charStart, parsed.charEnd);
    } catch (err) {
      const message = err instanceof APIError ? err.message : 'Could not load this passage.';
      setState({ kind: 'error', message });
    }
  }

  const tokenInput = authMount.querySelector('input[type="password"]');
  tokenInput?.addEventListener('change', () => {
    void load();
  });

  if (!parsed.documentId) {
    setState({ kind: 'error', message: 'No document id in this URL.' });
    focusAuthTokenField(authMount);
    return;
  }

  void load();
  focusAuthTokenField(authMount);
}