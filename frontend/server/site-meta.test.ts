// @vitest-environment node

import { describe, expect, it } from 'vitest';

import { absoluteImage, metaTags, originFor, renderShell } from './site-meta.mjs';

const shell = '<html><head><title>Tributary</title></head><body><div id="app"></div></body></html>';

describe('renderShell', () => {
  it('replaces the hardcoded title with the instance name', () => {
    const out = renderShell(shell, { name: 'Field Notes', description: 'A library.', image_path: '/v1/branding/og-image' }, 'https://app.example.test');
    expect(out).toContain('<title>Field Notes</title>');
    expect(out).not.toContain('<title>Tributary</title>');
  });

  it('writes the tags a crawler reads into the head', () => {
    const out = renderShell(shell, { name: 'Field Notes', description: 'A library.', image_path: '/v1/branding/og-image' }, 'https://app.example.test');
    expect(out).toContain('<meta property="og:title" content="Field Notes" />');
    expect(out).toContain('<meta property="og:site_name" content="Field Notes" />');
    expect(out).toContain('<meta property="og:description" content="A library." />');
    expect(out).toContain('<meta property="og:image" content="https://app.example.test/v1/branding/og-image" />');
    expect(out).toContain('<meta name="description" content="A library." />');
    expect(out.indexOf('og:title')).toBeLessThan(out.indexOf('</head>'));
  });

  it('escapes a name so it cannot break out of the attribute', () => {
    const out = renderShell(shell, { name: '"><script>alert(1)</script>', description: 'x' }, 'https://app.example.test');
    expect(out).not.toContain('<script>alert(1)</script>');
    expect(out).toContain('&quot;&gt;&lt;script&gt;');
  });

  it('falls back to the product name when the API answered nothing', () => {
    const out = renderShell(shell, null, 'https://app.example.test');
    expect(out).toContain('<title>Tributary</title>');
    expect(out).toContain('og:title');
  });

  it('adds a title when the shell has none', () => {
    const out = renderShell('<html><head></head><body></body></html>', { name: 'Field Notes' }, 'https://app.example.test');
    expect(out).toContain('<title>Field Notes</title>');
  });

  it('names the tab icon with the branding version, so a rebrand cannot paint the previous icon', () => {
    const built = '<html><head><title>Research</title><link rel="icon" href="/v1/branding/favicon" /></head><body></body></html>';
    const out = renderShell(built, { name: 'Field Notes', favicon_version: 'abc123' }, 'https://app.example.test');
    expect(out).toContain('<link rel="icon" href="/v1/branding/favicon?v=abc123" />');
    expect(out).not.toContain('<link rel="icon" href="/v1/branding/favicon" />');
  });

  it('keeps one icon link when the branding has no version yet', () => {
    const built = '<html><head><title>Research</title><link rel="icon" href="/v1/branding/favicon" /></head><body></body></html>';
    const out = renderShell(built, { name: 'Field Notes' }, 'https://app.example.test');
    expect(out.match(/rel="icon"/g)).toHaveLength(1);
    expect(out).toContain('href="/v1/branding/favicon"');
  });
});

describe('absoluteImage', () => {
  it('joins a path to the origin', () => {
    expect(absoluteImage('/v1/branding/favicon', 'https://app.example.test')).toBe('https://app.example.test/v1/branding/favicon');
  });

  it('leaves an absolute URL alone', () => {
    expect(absoluteImage('https://cdn.example.test/a.png', 'https://app.example.test')).toBe('https://cdn.example.test/a.png');
  });

  it('tolerates a trailing slash on the origin', () => {
    expect(absoluteImage('/a', 'https://app.example.test/')).toBe('https://app.example.test/a');
  });
});

describe('originFor', () => {
  const req = (headers, encrypted = false) => ({ headers, socket: { encrypted } });

  it('prefers the forwarded proto and host', () => {
    expect(originFor(req({ 'x-forwarded-proto': 'https', 'x-forwarded-host': 'app.example.test', host: 'web:5173' }))).toBe('https://app.example.test');
  });

  it('takes the first value of a repeated header', () => {
    expect(originFor(req({ 'x-forwarded-proto': 'https,http', 'x-forwarded-host': 'a.example.test,b.example.test' }))).toBe('https://a.example.test');
  });

  it('falls back to the host header', () => {
    expect(originFor(req({ host: '127.0.0.1:5173' }))).toBe('http://127.0.0.1:5173');
  });
});

describe('metaTags', () => {
  it('asks for a small card when the image is a vector mark', () => {
    const tags = metaTags({ name: 'Field Notes', description: 'd', image_path: '/v1/branding/favicon' }, 'https://app.example.test');
    expect(tags).toContain('twitter:card" content="summary"');
  });

  it('asks for a large card for an uploaded image', () => {
    const tags = metaTags({ name: 'Field Notes', description: 'd', image_path: '/v1/branding/og-image' }, 'https://app.example.test');
    expect(tags).toContain('twitter:card" content="summary_large_image"');
  });
});
