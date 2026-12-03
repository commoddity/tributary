// A minimal OpenID Connect authorization-code client with PKCE (S256).
//
// It implements only what the web app needs: discovery, the authorize URL, the
// code exchange and refresh rotation. There is no SDK, no storage and no
// tracking.

export type OIDCConfig = {
  issuer: string
  clientId: string
  audience: string
  redirectURI: string
  logoutRedirectURI: string
}

export type Discovery = {
  issuer: string
  authorization_endpoint: string
  token_endpoint: string
  end_session_endpoint?: string
}

export type Tokens = {
  accessToken: string
  refreshToken: string
  expiresIn: number
  /** The OIDC ID token, when the auth server returned one. */
  idToken?: string
}

type FetchFn = (input: string, init?: RequestInit) => Promise<Response>

export const scope = 'openid profile offline_access'

const discoveryPath = '/.well-known/openid-configuration'

// randomString returns a cryptographically random PKCE-sized string of
// unreserved characters.
export function randomString(bytes = 32): string {
  const buf = new Uint8Array(bytes)
  crypto.getRandomValues(buf)
  return Array.from(buf, (b) => b.toString(16).padStart(2, '0')).join('')
}

// challengeFor returns the S256 challenge for a verifier (RFC 7636 §4.2).
export async function challengeFor(verifier: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier))
  const bytes = new Uint8Array(digest)
  let binary = ''
  for (const b of bytes) {
    binary += String.fromCharCode(b)
  }
  return btoa(binary).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')
}

// discover reads the issuer's OpenID configuration and requires the reported
// issuer to match the configured one byte for byte.
export async function discover(issuer: string, fetchFn: FetchFn = fetch): Promise<Discovery> {
  const url = issuer.replace(/\/+$/, '') + discoveryPath
  const res = await fetchFn(url, { headers: { accept: 'application/json' } })
  if (!res.ok) {
    throw new Error(`discovery failed: ${res.status}`)
  }
  const doc = (await res.json()) as Discovery
  if (doc.issuer !== issuer) {
    throw new Error(`discovery issuer mismatch: got ${doc.issuer}, want ${issuer}`)
  }
  if (!doc.authorization_endpoint || !doc.token_endpoint) {
    throw new Error('discovery is missing an endpoint')
  }
  return doc
}

// authorizeURL builds the authorization request.
export function authorizeURL(input: {
  config: OIDCConfig
  discovery: Discovery
  state: string
  nonce: string
  challenge: string
}): string {
  const url = new URL(input.discovery.authorization_endpoint)
  url.searchParams.set('response_type', 'code')
  url.searchParams.set('client_id', input.config.clientId)
  url.searchParams.set('redirect_uri', input.config.redirectURI)
  url.searchParams.set('audience', input.config.audience)
  url.searchParams.set('scope', scope)
  url.searchParams.set('code_challenge', input.challenge)
  url.searchParams.set('code_challenge_method', 'S256')
  url.searchParams.set('state', input.state)
  url.searchParams.set('nonce', input.nonce)
  return url.toString()
}

// parseCallback validates the redirect and returns the authorization code.
export function parseCallback(href: string, expectedState: string): { code: string } {
  const url = new URL(href)
  const error = url.searchParams.get('error')
  if (error) {
    throw new Error(`sign-in failed: ${error}`)
  }
  if (url.searchParams.get('state') !== expectedState) {
    throw new Error('state does not match')
  }
  const code = url.searchParams.get('code')
  if (!code) {
    throw new Error('callback has no code')
  }
  return { code }
}

// exchangeCode trades the authorization code for tokens.
export async function exchangeCode(input: {
  config: OIDCConfig
  discovery: Discovery
  code: string
  verifier: string
  fetchFn?: FetchFn
}): Promise<Tokens> {
  return tokenRequest(input.discovery.token_endpoint, input.fetchFn ?? fetch, {
    grant_type: 'authorization_code',
    client_id: input.config.clientId,
    code: input.code,
    code_verifier: input.verifier,
    redirect_uri: input.config.redirectURI,
  })
}

// refresh rotates the tokens with the refresh grant.
export async function refresh(input: {
  config: OIDCConfig
  discovery: Discovery
  refreshToken: string
  fetchFn?: FetchFn
}): Promise<Tokens> {
  return tokenRequest(input.discovery.token_endpoint, input.fetchFn ?? fetch, {
    grant_type: 'refresh_token',
    client_id: input.config.clientId,
    refresh_token: input.refreshToken,
  })
}

async function tokenRequest(
  endpoint: string,
  fetchFn: FetchFn,
  fields: Record<string, string>,
): Promise<Tokens> {
  const res = await fetchFn(endpoint, {
    method: 'POST',
    headers: { 'content-type': 'application/x-www-form-urlencoded', accept: 'application/json' },
    body: new URLSearchParams(fields).toString(),
  })
  const body = (await res.json().catch(() => ({}))) as Record<string, unknown>
  if (!res.ok) {
    const code = typeof body.error === 'string' ? body.error : String(res.status)
    throw new Error(`token request failed: ${code}`)
  }
  const idToken = typeof body.id_token === 'string' ? body.id_token : undefined
  return {
    accessToken: String(body.access_token ?? ''),
    refreshToken: String(body.refresh_token ?? ''),
    expiresIn: Number(body.expires_in ?? 0),
    idToken,
  }
}
