import { once } from 'node:events';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import http from 'node:http';
import net from 'node:net';
import { tmpdir } from 'node:os';
import path from 'node:path';
import type { AddressInfo } from 'node:net';

import { afterEach, describe, expect, it, vi } from 'vitest';

import { classify, pageCSP } from './spa-policy.mjs';
import { start } from './static.mjs';

const pagePolicy =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; media-src 'self' https:; frame-src https://www.youtube-nocookie.com";

describe('classify', () => {
  it('sends extensionless paths to the shell and dotted assets to files', () => {
    expect(classify('/search')).toBe('index');
    expect(classify('/read/7')).toBe('index');
    expect(classify('/assets/missing.js')).toBe('file');
    expect(classify('/v1/whoami')).toBe('proxy');
    expect(classify('/mcp')).toBe('proxy');
  });

  it('sends robots.txt to the API, which owns the crawler policy', () => {
    expect(classify('/robots.txt')).toBe('proxy');
  });

  it('names the page policy', () => {
    expect(pageCSP).toBe(pagePolicy);
  });
});

describe('static server', () => {
  const servers: http.Server[] = [];
  let root = '';

  afterEach(async () => {
    await Promise.all(
      servers.splice(0).map(
        (server) =>
          new Promise<void>((resolve, reject) => {
            server.closeAllConnections?.();
            server.close((err) => (err ? reject(err) : resolve()));
          }),
      ),
    );
    if (root) await rm(root, { recursive: true, force: true });
  });

  it('serves the shell, a real asset, and a missing asset', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await mkdir(path.join(root, 'assets'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    await writeFile(path.join(root, 'assets', 'app.js'), 'console.log(1)');
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/search', { cookie: 'session=abc123' });
    expect(page.status).toBe(200);
    expect(page.headers['content-type']).toContain('text/html');
    expect(page.body).toContain('id="app"');
    expect(page.headers['content-security-policy']).toBe(pagePolicy);

    const asset = await get(port, '/assets/app.js');
    expect(asset.status).toBe(200);
    expect(asset.headers['content-type']).toContain('javascript');
    expect(asset.body).toBe('console.log(1)');
    expect(asset.headers['content-security-policy']).toBeUndefined();

    const missing = await get(port, '/assets/missing.js');
    expect(missing.status).toBe(404);
    expect(missing.body).not.toContain('id="app"');
  });

  it('redirects a browser with no session cookie before serving any HTML', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>x</title></head><body><div id="app"></div></body></html>');
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/search?q=1');
    expect(page.status).toBe(302);
    expect(page.headers.location).toBe('/v1/auth/login?return_to=%2Fsearch%3Fq%3D1');
    expect(page.body).not.toContain('id="app"');
  });

  it('serves the shell to a browser that carries a session cookie', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>x</title></head><body><div id="app"></div></body></html>');
    const fetchImpl = vi.fn(async () =>
      new Response(JSON.stringify({ name: 'N', description: 'd', image_path: '/v1/branding/favicon', indexable: false }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/', { cookie: 'session=abc123' });
    expect(page.status).toBe(200);
    expect(page.body).toContain('id="app"');
  });

  it('does not redirect an asset request', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await mkdir(path.join(root, 'assets'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    await writeFile(path.join(root, 'assets', 'a.js'), 'console.log(1)');
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const asset = await get(port, '/assets/a.js');
    expect(asset.status).toBe(200);
    expect(asset.body).toBe('console.log(1)');
  });

  it('writes the instance name and its tags into the served shell', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>Tributary</title></head><body><div id="app"></div></body></html>');
    const fetchImpl = vi.fn(async () =>
      new Response(
        JSON.stringify({ name: 'Field Notes', description: 'A library.', image_path: '/v1/branding/og-image' }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    );
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/search', { cookie: 'session=abc123' });
    expect(page.status).toBe(200);
    expect(page.body).toContain('<title>Field Notes</title>');
    expect(page.body).toContain('og:title" content="Field Notes"');
    expect(page.body).toContain(`og:image" content="http://127.0.0.1:${port}/v1/branding/og-image"`);
    expect(page.body).not.toContain('<title>Tributary</title>');
  });

  it('serves the shell unchanged when the API is unreachable', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>Tributary</title></head><body><div id="app"></div></body></html>');
    const fetchImpl = vi.fn(async () => {
      throw new Error('unreachable');
    });
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/', { cookie: 'session=abc123' });
    expect(page.status).toBe(200);
    expect(page.body).toContain('id="app"');
  });

  it('reads the identity once for a burst of page loads', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>Tributary</title></head><body></body></html>');
    const fetchImpl = vi.fn(async () =>
      new Response(JSON.stringify({ name: 'Field Notes', description: 'd', image_path: '/v1/branding/favicon' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    await get(port, '/', { cookie: 'session=abc123' });
    await get(port, '/search', { cookie: 'session=abc123' });
    await get(port, '/read/7', { cookie: 'session=abc123' });
    expect(fetchImpl).toHaveBeenCalledTimes(1);
  });

  it('forwards an SSE chunk before the upstream finishes', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    let release: () => void = () => {};
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    let upstreamEnded = false;
    const upstream = http.createServer((_req, res) => {
      res.writeHead(200, { 'Content-Type': 'text/event-stream' });
      res.write('event: token\n\n');
      void held.then(() => {
        upstreamEnded = true;
        res.end();
      });
    });
    servers.push(upstream);
    upstream.listen(0, '127.0.0.1');
    await once(upstream, 'listening');
    const apiOrigin = `http://127.0.0.1:${(upstream.address() as AddressInfo).port}`;
    const server = start({ root, apiOrigin, port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const streamed = await new Promise<{ chunk: string; done: Promise<void> }>((resolve, reject) => {
      const req = http.get({ hostname: '127.0.0.1', port, path: '/v1/chat' }, (res) => {
        const done = once(res, 'end').then(() => undefined);
        res.once('data', (buf) => resolve({ chunk: buf.toString(), done }));
        res.on('error', reject);
      });
      req.on('error', reject);
    });
    expect(streamed.chunk).toContain('event: token');
    expect(upstreamEnded).toBe(false);
    release();
    await streamed.done;
  });

  it('proxies an absolute request target to the configured origin', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    const seen: string[] = [];
    const upstream = http.createServer((req, res) => {
      seen.push(req.url ?? '');
      res.end('ok');
    });
    servers.push(upstream);
    upstream.listen(0, '127.0.0.1');
    await once(upstream, 'listening');
    const apiPort = (upstream.address() as AddressInfo).port;
    const server = start({ root, apiOrigin: `http://127.0.0.1:${apiPort}`, port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const body = await new Promise<string>((resolve, reject) => {
      const req = http.request(
        { hostname: '127.0.0.1', port, method: 'GET', path: 'http://127.0.0.1:9/v1/chat?q=1' },
        (res) => {
          const chunks: Buffer[] = [];
          res.on('data', (chunk) => chunks.push(chunk));
          res.on('end', () => resolve(Buffer.concat(chunks).toString()));
        },
      );
      req.on('error', reject);
      req.end();
    });
    expect(body).toBe('ok');
    expect(seen.filter((path) => path !== '/v1/branding/meta')).toEqual(['/v1/chat?q=1']);
  });

  it('sends the robots header on every response when the instance is not indexable', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await mkdir(path.join(root, 'assets'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>Tributary</title></head><body></body></html>');
    await writeFile(path.join(root, 'assets', 'app.js'), 'console.log(1)');
    const fetchImpl = vi.fn(async () =>
      new Response(JSON.stringify({ name: 'Field Notes', description: 'd', image_path: '/v1/branding/favicon', indexable: false }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/', { cookie: 'session=abc123' });
    expect(page.headers['x-robots-tag']).toContain('noindex');
    expect(page.body).toContain('name="robots"');
    expect(page.body).toContain('noindex');

    const asset = await get(port, '/assets/app.js');
    expect(asset.headers['x-robots-tag']).toContain('noindex');
  });

  it('keeps serving when the robots lookup finishes after the response starts', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>Tributary</title></head><body></body></html>');
    const fetchImpl = vi.fn(async () => {
      await new Promise((resolve) => {
        setTimeout(resolve, 40);
      });
      return new Response(JSON.stringify({ name: 'Field Notes', description: 'd', image_path: '/v1/branding/favicon', indexable: false }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    });
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/search');
    expect(page.status).toBe(302);
    expect(page.headers['x-robots-tag']).toContain('noindex');
    await new Promise((resolve) => {
      setTimeout(resolve, 60);
    });
    const again = await get(port, '/search');
    expect(again.status).toBe(302);
  });

  it('sends no robots header once the instance is indexable', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<html><head><title>x</title></head><body></body></html>');
    const fetchImpl = vi.fn(async () =>
      new Response(JSON.stringify({ name: 'N', description: 'd', image_path: '/v1/branding/favicon', indexable: true }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0, fetchImpl });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;

    const page = await get(port, '/', { cookie: 'session=abc123' });
    expect(page.headers['x-robots-tag']).toBeUndefined();
    expect(page.body).not.toContain('noindex');
  });

  it('rejects a malformed request target without exiting', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0 });
    servers.push(server);
    await once(server, 'listening');
    const port = (server.address() as AddressInfo).port;
    const status = await new Promise<number>((resolve, reject) => {
      const socket = net.connect(port, '127.0.0.1', () => {
        socket.write('GET http://[ HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n');
      });
      socket.on('data', (buf) => {
        const line = buf.toString().split('\r\n')[0] ?? '';
        resolve(Number(line.split(' ')[1]));
        socket.end();
      });
      socket.on('error', reject);
    });
    expect(status).toBe(400);
    const page = await get(port, '/search', { cookie: 'session=abc123' });
    expect(page.status).toBe(200);
  });

  it('logs listen success and a proxy failure without the request', async () => {
    root = await mkdtemp(path.join(tmpdir(), 'tributary-web-'));
    await writeFile(path.join(root, 'index.html'), '<div id="app"></div>');
    const lines: string[] = [];
    const spy = vi.spyOn(console, 'error').mockImplementation((line?: unknown) => {
      lines.push(String(line));
    });
    try {
      const server = start({ root, apiOrigin: 'http://127.0.0.1:9', port: 0 });
      servers.push(server);
      await once(server, 'listening');
      const port = (server.address() as AddressInfo).port;
      const refused = await new Promise<{ status: number }>((resolve, reject) => {
        const req = http.get(
          { hostname: '127.0.0.1', port, path: '/v1/whoami', headers: { Authorization: 'Bearer dev' } },
          (res) => {
            res.resume();
            res.on('end', () => resolve({ status: res.statusCode ?? 0 }));
          },
        );
        req.on('error', reject);
      });
      expect(refused.status).toBe(502);
      const events = lines.map((line) => JSON.parse(line) as Record<string, unknown>);
      expect(events).toContainEqual(
        expect.objectContaining({ component: 'web', outcome: 'ok', operation: 'listen', port }),
      );
      expect(events).toContainEqual(
        expect.objectContaining({ component: 'web', outcome: 'failed', operation: 'proxy', error: 'ECONNREFUSED' }),
      );
      expect(lines.join('\n')).not.toContain('/v1/whoami');
      expect(lines.join('\n')).not.toContain('Authorization');
    } finally {
      spy.mockRestore();
    }
  });
});

function get(
  port: number,
  urlPath: string,
  headers: http.OutgoingHttpHeaders = {},
): Promise<{ status: number; headers: http.IncomingHttpHeaders; body: string }> {
  return new Promise((resolve, reject) => {
    const req = http.get({ hostname: '127.0.0.1', port, path: urlPath, headers }, (res) => {
      const chunks: Buffer[] = [];
      res.on('data', (chunk) => chunks.push(chunk));
      res.on('end', () =>
        resolve({
          status: res.statusCode ?? 0,
          headers: res.headers,
          body: Buffer.concat(chunks).toString(),
        }),
      );
    });
    req.on('error', reject);
  });
}
