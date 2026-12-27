// @vitest-environment node

import { describe, expect, it } from 'vitest';

import { hasSession, loginPath, returnToFor, sessionCookie } from './session-gate.mjs';

describe('hasSession', () => {
  it.each([
    { name: 'no header', header: undefined, want: false },
    { name: 'empty header', header: '', want: false },
    { name: 'another cookie only', header: 'theme=dark', want: false },
    { name: 'an empty session value', header: 'session=', want: false },
    { name: 'a session value', header: 'session=abc123', want: true },
    { name: 'a session among others', header: 'theme=dark; session=abc123; other=1', want: true },
    { name: 'a name that only starts the same', header: 'session_backup=abc', want: false },
    { name: 'a value containing an equals', header: 'session=a=b', want: true },
  ])('$name', ({ header, want }) => {
    expect(hasSession(header)).toBe(want);
  });

  it('names the cookie the API sets', () => {
    expect(sessionCookie).toBe('session');
  });
});

describe('loginPath', () => {
  it('carries the return path, encoded', () => {
    expect(loginPath('/search?q=a b')).toBe('/v1/auth/login?return_to=%2Fsearch%3Fq%3Da%20b');
  });

  it('defaults to the root', () => {
    expect(loginPath('/')).toBe('/v1/auth/login?return_to=%2F');
  });
});

describe('returnToFor', () => {
  it('keeps the path and query', () => {
    expect(returnToFor('/read/7?chunk=2')).toBe('/read/7?chunk=2');
  });

  it('drops an absolute origin so a redirect cannot leave this host', () => {
    expect(returnToFor('https://evil.example.test/x?y=1')).toBe('/x?y=1');
  });

  it('falls back to the root for an unreadable url', () => {
    expect(returnToFor('http://[bad')).toBe('/');
  });

  it('treats a missing url as the root', () => {
    expect(returnToFor(undefined)).toBe('/');
  });
});
