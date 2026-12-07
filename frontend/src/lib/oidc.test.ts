import { describe, expect, it, vi } from 'vitest'

import {
  authorizeURL,
  challengeFor,
  discover,
  exchangeCode,
  parseCallback,
  randomString,
  refresh,
} from './oidc'

const config = {
  issuer: 'https://auth.example.test/',
  clientId: 'spa-client',
  audience: 'https://api.example.test',
  redirectURI: 'http://127.0.0.1:5173/callback',
  logoutRedirectURI: 'http://127.0.0.1:5173/',
}

const discovery = {
  issuer: 'https://auth.example.test/',
  authorization_endpoint: 'https://auth.example.test/authorize',
  token_endpoint: 'https://auth.example.test/oauth/token',
  end_session_endpoint: 'https://auth.example.test/oidc/logout',
}

describe('challengeFor', () => {
  // RFC 7636 appendix B: the verifier maps to this exact S256 challenge.
  it('matches the RFC 7636 S256 vector', async () => {
    const verifier = 'dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk'
    expect(await challengeFor(verifier)).toBe('E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM')
  })
})

describe('randomString', () => {
  it('is an unreserved string in the PKCE length range', () => {
    const a = randomString()
    const b = randomString()
    expect(a).toMatch(/^[A-Za-z0-9\-._~]+$/)
    expect(a.length).toBeGreaterThanOrEqual(43)
    expect(a.length).toBeLessThanOrEqual(128)
    expect(a).not.toBe(b)
  })
})

describe('discover', () => {
  it('reads the document from the trimmed issuer', async () => {
    const fetchFn = vi.fn(async () => new Response(JSON.stringify(discovery), { status: 200 }))
    const doc = await discover(config.issuer, fetchFn)
    expect(fetchFn).toHaveBeenCalledWith(
      'https://auth.example.test/.well-known/openid-configuration',
      expect.anything(),
    )
    expect(doc.authorization_endpoint).toBe(discovery.authorization_endpoint)
  })

  it('rejects a discovery issuer that differs from the configured one', async () => {
    const fetchFn = vi.fn(
      async () =>
        new Response(JSON.stringify({ ...discovery, issuer: 'https://other.test/' }), { status: 200 }),
    )
    await expect(discover(config.issuer, fetchFn)).rejects.toThrow(/issuer/)
  })

  it('rejects a non-200 response', async () => {
    const fetchFn = vi.fn(async () => new Response('nope', { status: 500 }))
    await expect(discover(config.issuer, fetchFn)).rejects.toThrow()
  })
})

describe('authorizeURL', () => {
  it('carries PKCE, the audience and fresh state and nonce', () => {
    const url = new URL(
      authorizeURL({ config, discovery, state: 'the-state', nonce: 'the-nonce', challenge: 'the-challenge' }),
    )
    expect(url.origin + url.pathname).toBe(discovery.authorization_endpoint)
    expect(url.searchParams.get('response_type')).toBe('code')
    expect(url.searchParams.get('client_id')).toBe(config.clientId)
    expect(url.searchParams.get('redirect_uri')).toBe(config.redirectURI)
    expect(url.searchParams.get('audience')).toBe(config.audience)
    expect(url.searchParams.get('scope')).toContain('openid')
    expect(url.searchParams.get('code_challenge')).toBe('the-challenge')
    expect(url.searchParams.get('code_challenge_method')).toBe('S256')
    expect(url.searchParams.get('state')).toBe('the-state')
    expect(url.searchParams.get('nonce')).toBe('the-nonce')
  })
})

describe('parseCallback', () => {
  it('returns the code when the state matches', () => {
    const got = parseCallback('http://127.0.0.1:5173/callback?code=abc&state=xyz', 'xyz')
    expect(got).toEqual({ code: 'abc' })
  })

  it('rejects a mismatched state', () => {
    expect(() => parseCallback('http://127.0.0.1:5173/callback?code=abc&state=other', 'xyz')).toThrow(
      /state/,
    )
  })

  it('rejects a missing code', () => {
    expect(() => parseCallback('http://127.0.0.1:5173/callback?state=xyz', 'xyz')).toThrow(/code/)
  })

  it('surfaces an auth server error', () => {
    expect(() =>
      parseCallback('http://127.0.0.1:5173/callback?error=access_denied&state=xyz', 'xyz'),
    ).toThrow(/access_denied/)
  })
})

describe('exchangeCode', () => {
  it('posts form fields and returns the tokens', async () => {
    const fetchFn = vi.fn(async (url: string, init?: RequestInit) => {
      expect(url).toBe(discovery.token_endpoint)
      const body = new URLSearchParams(init?.body as string)
      expect(body.get('grant_type')).toBe('authorization_code')
      expect(body.get('code')).toBe('abc')
      expect(body.get('code_verifier')).toBe('the-verifier')
      expect(body.get('redirect_uri')).toBe(config.redirectURI)
      expect(body.get('client_id')).toBe(config.clientId)
      return new Response(
        JSON.stringify({ access_token: 'at', refresh_token: 'rt', expires_in: 3600, token_type: 'Bearer' }),
        { status: 200 },
      )
    })
    const tokens = await exchangeCode({
      config,
      discovery,
      code: 'abc',
      verifier: 'the-verifier',
      fetchFn,
    })
    expect(tokens.accessToken).toBe('at')
    expect(tokens.refreshToken).toBe('rt')
    expect(tokens.expiresIn).toBe(3600)
  })

  it('throws the auth server error code', async () => {
    const fetchFn = vi.fn(
      async () => new Response(JSON.stringify({ error: 'invalid_grant' }), { status: 400 }),
    )
    await expect(
      exchangeCode({ config, discovery, code: 'abc', verifier: 'v', fetchFn }),
    ).rejects.toThrow(/invalid_grant/)
  })
})

describe('refresh', () => {
  it('rotates tokens with the refresh grant', async () => {
    const fetchFn = vi.fn(async (_url: string, init?: RequestInit) => {
      const body = new URLSearchParams(init?.body as string)
      expect(body.get('grant_type')).toBe('refresh_token')
      expect(body.get('refresh_token')).toBe('old-rt')
      return new Response(
        JSON.stringify({ access_token: 'new-at', refresh_token: 'new-rt', expires_in: 60 }),
        { status: 200 },
      )
    })
    const tokens = await refresh({ config, discovery, refreshToken: 'old-rt', fetchFn })
    expect(tokens.accessToken).toBe('new-at')
    expect(tokens.refreshToken).toBe('new-rt')
  })
})
