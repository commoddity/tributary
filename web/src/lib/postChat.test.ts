import { afterEach, describe, expect, it, vi } from 'vitest';

import { AUTH_TOKEN_KEY, postChat, setToken } from './api';

function sseBody(events: { event: string; data: string }[]): ReadableStream<Uint8Array> {
  const text = events.map((e) => `event: ${e.event}\ndata: ${e.data}\n\n`).join('');
  return new ReadableStream({
    start(controller) {
      controller.enqueue(new TextEncoder().encode(text));
      controller.close();
    },
  });
}

describe('postChat', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('POSTs SSE chat and forwards parsed events', async () => {
    const storage = new Map<string, string>();
    vi.stubGlobal('sessionStorage', {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => {
        storage.set(key, value);
      },
      removeItem: (key: string) => {
        storage.delete(key);
      },
    });
    setToken('dev');
    const events: { event: string; data: unknown }[] = [];
    const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => {
      expect(init?.method).toBe('POST');
      const headers = init?.headers as Record<string, string>;
      expect(headers.Accept).toBe('text/event-stream');
      const body = JSON.parse(String(init?.body));
      expect(body.message).toBe('hello world question');
      return new Response(
        sseBody([
          { event: 'meta', data: '{"conversation_id":"c1","message_id":"m1"}' },
          { event: 'token', data: '{"text":"hi"}' },
          { event: 'done', data: '{}' },
        ]),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      );
    });
    vi.stubGlobal('fetch', fetchMock);
    await postChat({
      message: 'hello world question',
      onEvent: async (ev) => {
        events.push(ev);
      },
    });
    expect(fetchMock).toHaveBeenCalledWith('/v1/chat', expect.any(Object));
    expect(events.map((e) => e.event)).toEqual(['meta', 'token', 'done']);
  });

  it('sends the bearer token stored in sessionStorage', async () => {
    const storage = new Map<string, string>();
    vi.stubGlobal('sessionStorage', {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => {
        storage.set(key, value);
      },
      removeItem: (key: string) => {
        storage.delete(key);
      },
    });
    storage.set(AUTH_TOKEN_KEY, 'canary');
    const fetchMock = vi.fn(async () => new Response(sseBody([]), {
      status: 200,
      headers: { 'Content-Type': 'text/event-stream' },
    }));
    vi.stubGlobal('fetch', fetchMock);
    await postChat({
      message: 'hello world question',
      conversationId: 'c1',
      kinds: ['book'],
      sources: ['pg-1'],
      onEvent: async () => {},
    });
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    const headers = init.headers as Record<string, string>;
    expect(headers.Authorization).toBe('Bearer canary');
    expect(JSON.parse(String(init.body))).toEqual({
      message: 'hello world question',
      conversation_id: 'c1',
      kinds: ['book'],
      sources: ['pg-1'],
    });
  });
});