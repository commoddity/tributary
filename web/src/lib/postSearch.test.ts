import { afterEach, describe, expect, it, vi } from 'vitest';

import { APIError, postSearch, setToken } from './api';

const emptySearch = {
  results: [],
  warnings: [],
  meta: { took_ms: 0, reranked: false },
};

function installStorage() {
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
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('postSearch', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('POSTs the query and the selected filters', async () => {
    installStorage();
    const fetchMock = vi.fn(async () => jsonResponse(200, emptySearch));
    vi.stubGlobal('fetch', fetchMock);
    await postSearch({ q: 'pigeons', kinds: ['book'], sources: ['pg-1'] });
    expect(fetchMock).toHaveBeenCalledWith(
      '/v1/search',
      expect.objectContaining({ method: 'POST' }),
    );
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    const headers = init.headers as Record<string, string>;
    expect(headers.Authorization).toBe('Bearer dev');
    expect(headers['Content-Type']).toBe('application/json');
    expect(JSON.parse(String(init.body))).toEqual({
      q: 'pigeons',
      kinds: ['book'],
      sources: ['pg-1'],
    });
  });

  it('omits sources when none are selected', async () => {
    installStorage();
    const fetchMock = vi.fn(async () => jsonResponse(200, emptySearch));
    vi.stubGlobal('fetch', fetchMock);
    await postSearch({ q: 'pigeons', kinds: ['book'] });
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    const body = JSON.parse(String(init.body)) as Record<string, unknown>;
    expect(body).toEqual({ q: 'pigeons', kinds: ['book'] });
    expect(Object.hasOwn(body, 'sources')).toBe(false);
  });

  it('omits kinds when none are selected', async () => {
    installStorage();
    const fetchMock = vi.fn(async () => jsonResponse(200, emptySearch));
    vi.stubGlobal('fetch', fetchMock);
    await postSearch({ q: 'pigeons', sources: ['pg-1'] });
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    const body = JSON.parse(String(init.body)) as Record<string, unknown>;
    expect(body).toEqual({ q: 'pigeons', sources: ['pg-1'] });
    expect(Object.hasOwn(body, 'kinds')).toBe(false);
  });

  it('sends only q when filters are absent or empty', async () => {
    installStorage();
    const fetchMock = vi.fn(async () => jsonResponse(200, emptySearch));
    vi.stubGlobal('fetch', fetchMock);
    await postSearch({ q: 'pigeons' });
    await postSearch({ q: 'pigeons', kinds: [], sources: [] });
    const bodies = fetchMock.mock.calls.map((call) =>
      JSON.parse(String((call[1] as RequestInit).body)),
    );
    expect(bodies).toEqual([{ q: 'pigeons' }, { q: 'pigeons' }]);
  });

  it('turns an empty query response into APIError', async () => {
    installStorage();
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        jsonResponse(400, { error: 'empty_query', message: 'query is empty' }),
      ),
    );
    await expect(postSearch({ q: 'pigeons' })).rejects.toEqual(
      expect.objectContaining({
        status: 400,
        code: 'empty_query',
        message: 'query is empty',
      }),
    );
    await expect(postSearch({ q: 'pigeons' })).rejects.toBeInstanceOf(APIError);
  });
});
