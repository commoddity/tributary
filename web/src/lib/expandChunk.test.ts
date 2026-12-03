import { afterEach, describe, expect, it, vi } from 'vitest';

import { expandChunk, setToken } from './api';

describe('expandChunk', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('POSTs the chunk id to /v1/expand', async () => {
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
    const fetchMock = vi.fn(async () => new Response(JSON.stringify({
      chunk_id: 9,
      document_id: 42,
      text: 'around the passage',
    }), { status: 200, headers: { 'Content-Type': 'application/json' } }));
    vi.stubGlobal('fetch', fetchMock);
    const unit = await expandChunk(9);
    expect(fetchMock).toHaveBeenCalledWith('/v1/expand', expect.objectContaining({ method: 'POST' }));
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    expect(JSON.parse(String(init.body))).toEqual({ chunk_id: 9 });
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer dev');
    expect(unit).toMatchObject({ chunk_id: 9, text: 'around the passage' });
  });
});
