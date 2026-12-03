// @vitest-environment jsdom

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createAuth, type AuthDeps } from './auth'
import type { Discovery, OIDCConfig, Tokens } from './oidc'

// idToken builds an unsigned JWT carrying the claims a nonce check reads. The
// browser never verifies the signature; the API validates the access token.
function idToken(claims: { nonce?: string }): string {
  const part = btoa(JSON.stringify(claims)).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')
  return `header.${part}.signature`
}

const config: OIDCConfig = {
  issuer: 'https://auth.example.test/',
  clientId: 'spa-client',
  audience: 'https://api.example.test',
  redirectURI: 'http://127.0.0.1:5173/callback',
  logoutRedirectURI: 'http://127.0.0.1:5173/',
}

const discovery: Discovery = {
  issuer: 'https://auth.example.test/',
  authorization_endpoint: 'https://auth.example.test/authorize',
  token_endpoint: 'https://auth.example.test/oauth/token',
  end_session_endpoint: 'https://auth.example.test/oidc/logout',
}

// deps builds a deterministic set of auth dependencies.
function deps(overrides: Partial<AuthDeps> = {}): AuthDeps {
  return {
    config,
    discover: vi.fn(async () => discovery),
    exchangeCode: vi.fn(async (): Promise<Tokens> => ({
      accessToken: 'at',
      refreshToken: 'rt',
      expiresIn: 3600,
      // randomString() is 'state-nonce' for every call, so this matches.
      idToken: idToken({ nonce: 'state-nonce' }),
    })),
    refresh: vi.fn(async (): Promise<Tokens> => ({ accessToken: 'at2', refreshToken: 'rt2', expiresIn: 3600 })),
    navigate: vi.fn(),
    now: () => 1_000_000,
    challengeFor: async () => 'challenge',
    randomString: () => 'state-nonce',
    ...overrides,
  }
}

describe('createAuth', () => {
  let written: Map<string, string>

  beforeEach(() => {
    // A real map-backed store: the reload test needs the PKCE challenge to
    // survive between two instances.
    written = new Map()
    const store = {
      getItem: (k: string) => written.get(k) ?? null,
      setItem: (k: string, v: string) => void written.set(k, v),
      removeItem: (k: string) => void written.delete(k),
    }
    vi.stubGlobal('localStorage', store)
    vi.stubGlobal('sessionStorage', store)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('starts signed out with no token', () => {
    const auth = createAuth(deps())
    expect(auth.state.kind).toBe('signed-out')
    expect(auth.token()).toBe('')
  })

  it('never writes the token to storage', async () => {
    const d = deps()
    const auth = createAuth(d)
    await auth.beginSignIn()
    auth.onSignInOk({ accessToken: 'canary-access-token', refreshToken: 'canary-refresh-token' }, 3600)
    // Only the PKCE challenge may be stored, and it is cleared on success.
    const stored = [...written.entries()].map(([k, v]) => `${k}=${v}`).join(' ')
    expect(stored).not.toContain('canary-access-token')
    expect(stored).not.toContain('canary-refresh-token')
    // Nothing remains once sign-in succeeded.
    expect(written.size).toBe(0)
  })

  it('beginSignIn navigates to the authorize URL', async () => {
    const d = deps()
    await createAuth(d).beginSignIn()
    expect(d.navigate).toHaveBeenCalledTimes(1)
    const url = new URL((d.navigate as ReturnType<typeof vi.fn>).mock.calls[0][0] as string)
    expect(url.searchParams.get('response_type')).toBe('code')
    expect(url.searchParams.get('code_challenge_method')).toBe('S256')
  })

  it('onSignInOk holds the token in memory and expires it on time', () => {
    const auth = createAuth(deps())
    auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt' }, 60)
    expect(auth.state.kind).toBe('signed-in')
    expect(auth.token()).toBe('at')
    // Time passes beyond the token's life.
    expect(auth.token(1_000_000 + 61_000)).toBe('')
    expect(auth.state.kind).toBe('expired')
  })

  it('marks expired, forbidden and limit states', () => {
    const auth = createAuth(deps())
    auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt' }, 3600)
    auth.markExpired()
    expect(auth.state.kind).toBe('expired')
    auth.markForbidden()
    expect(auth.state.kind).toBe('forbidden')
    auth.markLimit('2027-01-01T00:00:00Z')
    expect(auth.state).toMatchObject({ kind: 'limit', resetsAt: '2027-01-01T00:00:00Z' })
  })

  it('signOut clears memory and navigates to the end-session endpoint', async () => {
    const d = deps()
    const auth = createAuth(d)
    auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt' }, 3600)
    await auth.signOut()
    expect(auth.state.kind).toBe('signed-out')
    expect(auth.token()).toBe('')
    const landed = (d.navigate as ReturnType<typeof vi.fn>).mock.calls.map((c) => String(c[0]))
    expect(landed.some((u) => u.includes('/oidc/logout'))).toBe(true)
  })

  it('signOut still signs out when discovery is unavailable', async () => {
    const d = deps({ discover: vi.fn(async () => Promise.reject(new Error('offline'))) })
    const auth = createAuth(d)
    auth.onSignInOk({ accessToken: 'at', refreshToken: 'rt' }, 3600)
    await auth.signOut()
    expect(auth.state.kind).toBe('signed-out')
    expect(auth.token()).toBe('')
  })

  it('exchanges a callback code and signs in', async () => {
    const d = deps()
    const auth = createAuth(d)
    await auth.beginSignIn()
    await auth.completeSignIn('http://127.0.0.1:5173/callback?code=abc&state=state-nonce')
    expect(d.exchangeCode).toHaveBeenCalledTimes(1)
    expect(auth.state.kind).toBe('signed-in')
  })

  it('rejects an id_token whose nonce does not match the request', async () => {
    const d = deps({
      exchangeCode: vi.fn(async (): Promise<Tokens> => ({
        accessToken: 'at',
        refreshToken: 'rt',
        expiresIn: 3600,
        // randomString() returns 'state-nonce' for both state and nonce, so a
        // different id_token nonce must be refused.
        idToken: idToken({ nonce: 'a-different-nonce' }),
      })),
    })
    const auth = createAuth(d)
    await auth.beginSignIn()
    await expect(
      auth.completeSignIn('http://127.0.0.1:5173/callback?code=abc&state=state-nonce'),
    ).rejects.toThrow(/nonce/)
    expect(auth.state.kind).toBe('signed-out')
  })

  it('accepts an id_token whose nonce matches the request', async () => {
    const d = deps({
      exchangeCode: vi.fn(async (): Promise<Tokens> => ({
        accessToken: 'at',
        refreshToken: 'rt',
        expiresIn: 3600,
        idToken: idToken({ nonce: 'state-nonce' }),
      })),
    })
    const auth = createAuth(d)
    await auth.beginSignIn()
    await auth.completeSignIn('http://127.0.0.1:5173/callback?code=abc&state=state-nonce')
    expect(auth.state.kind).toBe('signed-in')
  })

  it('refuses a sign-in whose id_token carries no nonce', async () => {
    const d = deps({
      exchangeCode: vi.fn(async (): Promise<Tokens> => ({
        accessToken: 'at',
        refreshToken: 'rt',
        expiresIn: 3600,
        idToken: idToken({}),
      })),
    })
    const auth = createAuth(d)
    await auth.beginSignIn()
    await expect(
      auth.completeSignIn('http://127.0.0.1:5173/callback?code=abc&state=state-nonce'),
    ).rejects.toThrow(/nonce/)
  })

  it('leaves the sign-in view when discovery fails', async () => {
    // A rejected fetch (an untrusted certificate, an offline issuer) must not
    // strand the button on "Signing in…".
    const d = deps({ discover: vi.fn(async () => Promise.reject(new Error('failed to fetch'))) })
    const auth = createAuth(d)
    await expect(auth.beginSignIn()).rejects.toThrow()
    expect(auth.state.kind).toBe('signed-out')
    expect(auth.state.message).toMatch(/could not reach the auth server/i)
    expect(auth.state.message).toContain(config.issuer)
  })

  it('leaves the sign-in view when the challenge cannot be computed', async () => {
    // crypto.subtle is unavailable outside a secure context.
    const d = deps({ challengeFor: async () => Promise.reject(new Error('subtle unavailable')) })
    const auth = createAuth(d)
    await expect(auth.beginSignIn()).rejects.toThrow()
    expect(auth.state.kind).toBe('signed-out')
    expect(auth.state.message).toMatch(/secure context/i)
  })

  it('survives a page reload between beginSignIn and the callback', async () => {
    // The auth server redirects the browser back, which reloads the app and
    // destroys in-memory state. The PKCE verifier and state must be stored so
    // the callback can still be validated.
    const d = deps()
    const first = createAuth(d)
    await first.beginSignIn()

    // A fresh instance stands in for the reloaded page.
    const second = createAuth(d)
    await second.completeSignIn('http://127.0.0.1:5173/callback?code=abc&state=state-nonce')
    expect(second.state.kind).toBe('signed-in')
  })

  it('reports a callback error instead of signing in', async () => {
    const auth = createAuth(deps())
    await auth.beginSignIn()
    await expect(
      auth.completeSignIn('http://127.0.0.1:5173/callback?error=access_denied&state=state-nonce'),
    ).rejects.toThrow()
    expect(auth.state.kind).toBe('signed-out')
  })
})
