import {
  APIError,
  type CitationPayload,
  getConversation,
  postChat,
} from '../lib/api';
import { focusAuthTokenField, mountAuthTokenField } from './AuthTokenField';
import { renderCitationList } from './CitationPanel';

const phaseLabel: Record<string, string> = {
  searching: 'Searching…',
  reading: 'Reading…',
  writing: 'Writing…',
};

export function mountChatApp(root: HTMLElement): void {
  const params = new URLSearchParams(window.location.search);
  const initialConv = params.get('conversation_id');

  const authMount = document.createElement('div');
  authMount.className = 'auth-token-host';
  mountAuthTokenField(authMount);

  const statusEl = document.createElement('p');
  statusEl.className = 'chat-status';
  statusEl.setAttribute('role', 'status');
  statusEl.setAttribute('aria-live', 'polite');

  const bannerEl = document.createElement('div');
  bannerEl.className = 'chat-banner';
  bannerEl.setAttribute('role', 'alert');

  const transcript = document.createElement('div');
  transcript.className = 'chat-transcript';
  transcript.setAttribute('aria-live', 'polite');
  transcript.setAttribute('aria-busy', 'false');

  const citationHost = document.createElement('section');
  citationHost.className = 'citation-panel';
  citationHost.setAttribute('aria-label', 'Citations');

  const composer = document.createElement('form');
  composer.className = 'chat-composer';
  const label = document.createElement('label');
  label.textContent = 'Question';
  const textarea = document.createElement('textarea');
  textarea.name = 'message';
  textarea.rows = 3;
  textarea.required = true;
  label.append(textarea);
  const submit = document.createElement('button');
  submit.type = 'submit';
  submit.textContent = 'Ask';
  composer.append(label, submit);

  root.replaceChildren(authMount, statusEl, bannerEl, transcript, citationHost, composer);

  const citations = new Map<number, CitationPayload>();
  let conversationId = initialConv;
  let streamTarget: HTMLElement | null = null;
  let abort: AbortController | null = null;

  function setBanner(text: string, kind: 'error' | 'warning' | '') {
    bannerEl.textContent = text;
    bannerEl.className = kind ? `chat-banner chat-banner-${kind}` : 'chat-banner';
  }

  function setStatus(phase: string | null) {
    statusEl.textContent = phase ? (phaseLabel[phase] ?? phase) : '';
  }

  function appendMessage(role: string, content: string, citeMap?: Map<number, CitationPayload>) {
    const row = document.createElement('article');
    row.className = `chat-message chat-message-${role}`;
    const title = document.createElement('h2');
    title.className = 'chat-message-label';
    title.textContent = role === 'user' ? 'You' : 'Answer';
    const body = document.createElement('div');
    body.className = 'chat-message-body';
    body.append(document.createTextNode(content));
    row.append(title, body);
    if (role === 'assistant' && citeMap && citeMap.size > 0) {
      const actions = document.createElement('div');
      actions.className = 'citation-buttons';
      for (const [n] of [...citeMap.entries()].sort((a, b) => a[0] - b[0])) {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.textContent = `[${n}]`;
        btn.setAttribute('aria-label', `Citation ${n}`);
        btn.addEventListener('click', () => {
          renderCitationList(citationHost, citeMap.values(), n);
          const target = citationHost.querySelector(`#citation-${n}`);
          target?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        });
        actions.append(btn);
      }
      row.append(actions);
    }
    transcript.append(row);
    return body;
  }

  async function loadConversation(id: string) {
    transcript.setAttribute('aria-busy', 'true');
    setBanner('', '');
    transcript.replaceChildren();
    citations.clear();
    renderCitationList(citationHost, citations.values());
    try {
      const detail = await getConversation(id);
      conversationId = detail.id;
      for (const msg of detail.messages) {
        const map = new Map<number, CitationPayload>();
        for (const c of msg.citations ?? []) {
          map.set(c.n, c);
          citations.set(c.n, c);
        }
        appendMessage(msg.role, msg.content, msg.role === 'assistant' ? map : undefined);
      }
      renderCitationList(citationHost, citations.values());
    } catch (err) {
      handleError(err);
    } finally {
      transcript.setAttribute('aria-busy', 'false');
    }
  }

  function handleError(err: unknown) {
    if (err instanceof APIError && err.status === 401) {
      setBanner('Sign in with a valid access token.', 'error');
      focusAuthTokenField(authMount);
      return;
    }
    const message = err instanceof Error ? err.message : 'Something went wrong.';
    setBanner(message, 'error');
  }

  composer.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const text = textarea.value.trim();
    if (!text) {
      return;
    }
    if (abort) {
      abort.abort();
    }
    abort = new AbortController();
    appendMessage('user', text);
    streamTarget = appendMessage('assistant', '');
    textarea.value = '';
    setBanner('', '');
    setStatus('writing');
    transcript.setAttribute('aria-busy', 'true');
    submit.disabled = true;
    citations.clear();
    renderCitationList(citationHost, citations.values());

    const localCites = new Map<number, CitationPayload>();

    try {
      await postChat({
        message: text,
        conversationId: conversationId ?? undefined,
        signal: abort.signal,
        onEvent: async (ev) => {
          switch (ev.event) {
            case 'meta': {
              const data = ev.data as { conversation_id?: string };
              if (data.conversation_id) {
                conversationId = data.conversation_id;
                const url = new URL(window.location.href);
                url.searchParams.set('conversation_id', conversationId);
                window.history.replaceState({}, '', url);
              }
              break;
            }
            case 'status': {
              const data = ev.data as { phase?: string };
              if (data.phase) {
                setStatus(data.phase);
              }
              break;
            }
            case 'token': {
              const data = ev.data as { text?: string };
              if (data.text && streamTarget) {
                streamTarget.append(document.createTextNode(data.text));
              }
              break;
            }
            case 'citation': {
              const data = ev.data as CitationPayload;
              if (typeof data.n === 'number') {
                citations.set(data.n, data);
                localCites.set(data.n, data);
              }
              break;
            }
            case 'warning': {
              const data = ev.data as { message?: string };
              setBanner(data.message ?? 'Warning', 'warning');
              break;
            }
            case 'error': {
              const data = ev.data as { message?: string; code?: string };
              setBanner(data.message ?? data.code ?? 'Error', 'error');
              break;
            }
            case 'done':
              setStatus(null);
              break;
            default:
              break;
          }
        },
      });
      if (streamTarget && localCites.size > 0) {
        const row = streamTarget.closest('.chat-message');
        if (row) {
          const actions = document.createElement('div');
          actions.className = 'citation-buttons';
          for (const [n] of [...localCites.entries()].sort((a, b) => a[0] - b[0])) {
            const btn = document.createElement('button');
            btn.type = 'button';
            btn.textContent = `[${n}]`;
            btn.setAttribute('aria-label', `Citation ${n}`);
            btn.addEventListener('click', () => {
              renderCitationList(citationHost, citations.values(), n);
            });
            actions.append(btn);
          }
          row.append(actions);
        }
        renderCitationList(citationHost, citations.values());
      }
    } catch (err) {
      if (!(err instanceof DOMException && err.name === 'AbortError')) {
        handleError(err);
      }
    } finally {
      submit.disabled = false;
      transcript.setAttribute('aria-busy', 'false');
      setStatus(null);
      streamTarget = null;
    }
  });

  if (initialConv) {
    void loadConversation(initialConv);
  } else if (transcript.childElementCount === 0) {
    const empty = document.createElement('p');
    empty.className = 'chat-empty';
    empty.textContent = 'Ask a question about the corpus to get a cited answer.';
    transcript.append(empty);
  }
}