import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import type { IncomingMessage, ServerResponse } from 'node:http';

import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Connect, Plugin } from 'vite';

type ProxyRule = { target?: string; changeOrigin?: boolean };

afterEach(() => {
  vi.unstubAllEnvs();
  vi.resetModules();
});

async function loadConfig(origin: string | undefined) {
  if (origin === undefined) {
    vi.stubEnv('TRIBUTARY_API_ORIGIN', '');
  } else {
    vi.stubEnv('TRIBUTARY_API_ORIGIN', origin);
  }
  vi.resetModules();
  const loaded = await import('../vite.config');
  return loaded.default;
}

function pluginsOf(config: Awaited<ReturnType<typeof loadConfig>>): Plugin[] {
  const out: Plugin[] = [];
  const visit = (entry: unknown) => {
    if (!entry) return;
    if (Array.isArray(entry)) {
      for (const item of entry) visit(item);
      return;
    }
    if (typeof entry === 'object' && entry !== null && 'name' in entry) {
      out.push(entry as Plugin);
    }
  };
  visit(config.plugins);
  return out;
}

describe('dev proxy', () => {
  it('sends /v1 and /mcp to the API on both dev and preview', async () => {
    const config = await loadConfig(undefined);
    const proxy = config.server?.proxy as Record<string, ProxyRule>;
    expect(proxy['/v1']).toEqual({ target: 'http://127.0.0.1:8080', changeOrigin: true });
    expect(proxy['/mcp']).toEqual({ target: 'http://127.0.0.1:8080', changeOrigin: true });
    expect(config.preview?.proxy).toBe(config.server?.proxy);

    const configured = await loadConfig('http://tributary:8080');
    const aimed = configured.server?.proxy as Record<string, ProxyRule>;
    expect(aimed['/v1']?.target).toBe('http://tributary:8080');
    expect(aimed['/mcp']?.target).toBe('http://tributary:8080');
  });

  it('answers a missing hashed asset with plain text and leaves a real file alone', async () => {
    const root = await mkdtemp(path.join(tmpdir(), 'tributary-vite-'));
    try {
      await mkdir(path.join(root, 'dist', 'assets'), { recursive: true });
      await writeFile(path.join(root, 'dist', 'assets', 'app.js'), 'console.log(1)');
      const config = await loadConfig(undefined);
      const plugin = pluginsOf(config).find((item) => item.name === 'missing-hashed-asset');
      expect(plugin?.configureServer).toEqual(expect.any(Function));
      const used: Connect.NextHandleFunction[] = [];
      const configure = plugin?.configureServer;
      if (typeof configure !== 'function') {
        throw new Error('missing asset guard');
      }
      configure({
        config: { root },
        middlewares: { use(fn: Connect.NextHandleFunction) { used.push(fn); } },
      } as never);
      expect(used).toHaveLength(1);
      const guard = used[0]!;

      const missing = await run(guard, '/assets/missing.js');
      expect(missing.next).toBe(false);
      expect(missing.status).toBe(404);
      expect(missing.type).toContain('text/plain');
      expect(missing.body).toBe('not found');
      expect(missing.body).not.toContain('<html');

      const present = await run(guard, '/assets/app.js');
      expect(present.next).toBe(true);
      expect(present.status).toBe(0);

      const page = await run(guard, '/search');
      expect(page.next).toBe(true);
    } finally {
      await rm(root, { recursive: true, force: true });
    }
  });
});

function run(guard: Connect.NextHandleFunction, url: string): Promise<{ next: boolean; status: number; type: string; body: string }> {
  return new Promise((resolve, reject) => {
    const req = { url } as IncomingMessage;
    let status = 0;
    let type = '';
    let body = '';
    const res = {
      statusCode: 0,
      setHeader(name: string, value: string) {
        if (name.toLowerCase() === 'content-type') type = value;
      },
      end(chunk?: string) {
        status = this.statusCode;
        body = chunk ?? '';
        resolve({ next: false, status, type, body });
      },
    } as unknown as ServerResponse;
    guard(req, res, (err?: unknown) => {
      if (err) {
        reject(err);
        return;
      }
      resolve({ next: true, status: 0, type: '', body: '' });
    });
  });
}
