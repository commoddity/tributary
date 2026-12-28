import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

import { classify, pageCSP } from './spa-policy.mjs';
import { hasSession, loginPath, returnToFor } from './session-gate.mjs';
import { noindexHeader, originFor, renderShell } from './site-meta.mjs';

const types = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.json': 'application/json',
  '.map': 'application/json',
  '.png': 'image/png',
  '.ico': 'image/x-icon',
  '.webp': 'image/webp',
  '.woff2': 'font/woff2',
};

const hop = new Set(['connection', 'transfer-encoding', 'keep-alive']);

function errorClass(err) {
  if (err && typeof err.code === 'string' && err.code) return err.code;
  return 'error';
}

function report(outcome, fields) {
  console.error(JSON.stringify({ component: 'web', outcome, ...fields }));
}

const META_TTL_MS = 30_000;

export function start({ root, apiOrigin, port, host = '0.0.0.0', fetchImpl = fetch, metaTtlMs = META_TTL_MS }) {
  const base = path.resolve(root);
  const shell = { html: null, meta: null, readAt: 0, pending: null };
  const server = http.createServer((req, res) => {
    void handle(req, res);
  });
  async function handle(req, res) {
    try {
      await applyRobotsHeader(res);
      const requested = requestPath(req.url);
      if (!requested) {
        text(res, 400, 'bad request');
        return;
      }
      const kind = classify(requested.pathname);
      if (kind === 'proxy') {
        proxy(req, res, apiOrigin, requested.pathname + requested.search);
        return;
      }
      if (kind === 'index') {
        void sendShell(res, req);
        return;
      }
      const file = path.resolve(base, requested.pathname.slice(1));
      if (file !== base && !file.startsWith(base + path.sep)) {
        text(res, 404, 'not found');
        return;
      }
      sendFile(res, file);
    } catch {
      if (!res.headersSent) text(res, 400, 'bad request');
      else res.destroy();
    }
  }
  server.on('error', (err) => {
    report('failed', { operation: 'listen', error: errorClass(err) });
  });
  server.on('listening', () => {
    const addr = server.address();
    const bound = addr && typeof addr === 'object' ? addr.port : port;
    report('ok', { operation: 'listen', port: bound });
  });
  // The header covers every response, including an asset a crawler fetches
  // directly, and it is the one signal a crawler cannot ignore by skipping the
  // head: a beta instance is meant to be unfindable, so it is sent on all of them.
  async function applyRobotsHeader(res) {
    const meta = await readMeta();
    if (!res.headersSent && meta?.indexable === false) res.setHeader('X-Robots-Tag', noindexHeader);
  }

  async function sendShell(res, req) {
    try {
      // The gate runs here, before any HTML exists: a browser with no session
      // cookie gets a 302 and downloads nothing, which is what makes the
      // redirect instant rather than a painted page that later navigates.
      if (!hasSession(req.headers.cookie)) {
        const target = loginPath(returnToFor(req.url));
        res.setHeader('Location', target);
        res.setHeader('Cache-Control', 'no-store');
        res.writeHead(302);
        res.end();
        return;
      }
      const [html, meta] = await Promise.all([readShell(), readMeta()]);
      const body = Buffer.from(renderShell(html, meta, originFor(req)), 'utf8');
      res.setHeader('Content-Security-Policy', pageCSP);
      res.setHeader('Content-Type', 'text/html; charset=utf-8');
      res.setHeader('Content-Length', String(body.length));
      res.writeHead(200);
      res.end(body);
    } catch (err) {
      report('failed', { operation: 'shell', error: errorClass(err) });
      if (!res.headersSent) text(res, 500, 'internal error');
      else res.destroy();
    }
  }

  async function readShell() {
    if (shell.html !== null) return shell.html;
    shell.html = await fs.promises.readFile(path.join(base, 'index.html'), 'utf8');
    return shell.html;
  }

  // A crawler reads the first response, so a stale tag beats a slow one: the
  // answer is cached, and an unreachable API serves the shell unchanged rather
  // than an error page a link preview would record.
  async function readMeta() {
    const now = Date.now();
    if (shell.meta !== null && now - shell.readAt < metaTtlMs) return shell.meta;
    if (shell.pending) return shell.pending;
    shell.pending = (async () => {
      try {
        const res = await fetchImpl(new URL('/v1/branding/meta', apiOrigin), {
          signal: AbortSignal.timeout(2_000),
        });
        if (!res.ok) return shell.meta ?? null;
        const meta = await res.json();
        shell.meta = meta;
        shell.readAt = Date.now();
        return meta;
      } catch {
        return shell.meta ?? null;
      } finally {
        shell.pending = null;
      }
    })();
    return shell.pending;
  }

  server.listen(port, host);
  return server;
}

function sendFile(res, file) {
  const type = types[path.extname(file)] ?? 'application/octet-stream';
  const stream = fs.createReadStream(file);
  stream.on('error', () => {
    if (!res.headersSent) text(res, 404, 'not found');
    else res.destroy();
  });
  stream.once('open', () => {
    if (type.startsWith('text/html')) res.setHeader('Content-Security-Policy', pageCSP);
    res.writeHead(200, { 'Content-Type': type });
    stream.pipe(res);
  });
}

function requestPath(raw) {
  try {
    const parsed = new URL(raw || '/', 'http://127.0.0.1');
    return { pathname: parsed.pathname, search: parsed.search };
  } catch {
    return null;
  }
}

function proxy(req, res, apiOrigin, pathAndQuery) {
  let target;
  try {
    const origin = new URL(apiOrigin);
    target = new URL(pathAndQuery, origin);
    if (target.origin !== origin.origin) {
      text(res, 400, 'bad request');
      return;
    }
  } catch {
    text(res, 502, 'bad gateway');
    return;
  }
  const headers = strip(req.headers);
  headers.host = target.host;
  let upstream;
  try {
    upstream = http.request(target, { method: req.method, headers }, (up) => {
      res.writeHead(up.statusCode ?? 502, strip(up.headers));
      up.pipe(res);
    });
  } catch {
    text(res, 502, 'bad gateway');
    return;
  }
  upstream.on('error', (err) => {
    report('failed', { operation: 'proxy', error: errorClass(err) });
    if (!res.headersSent) text(res, 502, 'bad gateway');
    else res.end();
  });
  req.pipe(upstream);
}

function strip(headers) {
  const out = { ...headers };
  for (const name of hop) delete out[name];
  return out;
}

function text(res, status, body) {
  res.writeHead(status, { 'Content-Type': 'text/plain; charset=utf-8' });
  res.end(body);
}

const launched = process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href;
if (launched) {
  start({
    root: process.env.WEB_ROOT || 'dist',
    apiOrigin: process.env.TRIBUTARY_API_ORIGIN || 'http://127.0.0.1:8080',
    port: Number(process.env.PORT || 5173),
  });
}
