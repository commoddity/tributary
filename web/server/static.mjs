import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

import { classify, pageCSP } from './spa-policy.mjs';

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

export function start({ root, apiOrigin, port, host = '0.0.0.0' }) {
  const base = path.resolve(root);
  const server = http.createServer((req, res) => {
    try {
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
        sendFile(res, path.join(base, 'index.html'));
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
  });
  server.on('error', (err) => {
    report('failed', { operation: 'listen', error: errorClass(err) });
  });
  server.on('listening', () => {
    const addr = server.address();
    const bound = addr && typeof addr === 'object' ? addr.port : port;
    report('ok', { operation: 'listen', port: bound });
  });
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
