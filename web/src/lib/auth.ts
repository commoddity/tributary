// The browser session: an in-memory token store with explicit, renderable
// states.
//
// Access tokens are never written to localStorage or sessionStorage. A reload
// therefore requires a new sign-in; the refresh token lives with the auth
// server, not in this module.
//
// The transient PKCE challenge is the exception. The auth server redirects the
// browser back to /callback, which reloads this module, so the verifier, state
// and nonce must outlive the reload or the callback can never be validated.

import { reactive } from 'vue'

import type { Discovery, OIDCConfig, Tokens } from './oidc'
import { authorizeURL, parseCallback } from './oidc'

/** The states the app shell renders. */
export type AuthState =
  // message explains a failed sign-in attempt so the view can show it.
  | { kind: 'signed-out'; message?: string }
  | { kind: 'signing-in' }
  | { kind: 'signed-in'; subject: string; expiresAt: number }
  | { kind: 'expired' }
  | { kind: 'forbidden' }
  | { kind: 'limit'; resetsAt: string }

/** The dependencies createAuth takes, so tests can inject fakes. */
export type AuthDeps = {
  config: OIDCConfig
  discover: (issuer: string) => Promise<Discovery>
  exchangeCode: (input: {
    config: OIDCConfig
    discovery: Discovery
    code: string
    verifier: string
  }) => Promise<Tokens>
  refresh: (input: {
    config: OIDCConfig
    discovery: Discovery
    refreshToken: string
  }) => Promise<Tokens>
  navigate: (url: string) => void
  now: () => number
  challengeFor: (verifier: string) => Promise<string>
  randomString: () => string
}

/** Auth is the store the app reads and the views call. */
export type Auth = ReturnType<typeof createAuth>

// pendingKey holds only the PKCE challenge, never a token.
const pendingKey = 'tributary.pkce'

type Pending = { verifier: string; state: string; nonce: string }

function readPending(): Pending {
  try {
    const raw = sessionStorage.getItem(pendingKey)
    if (!raw) {
      return { verifier: '', state: '', nonce: '' }
    }
    const v = JSON.parse(raw) as Partial<Pending>
    return { verifier: v.verifier ?? '', state: v.state ?? '', nonce: v.nonce ?? '' }
  } catch {
    return { verifier: '', state: '', nonce: '' }
  }
}

export function createAuth(deps: AuthDeps) {
  const state = reactive<AuthState>({ kind: 'signed-out' })
  // In-memory only. These never leave this closure.
  let accessToken = ''
  let refreshToken = ''
  let expiresAt = 0
  // The in-flight PKCE challenge, valid only between beginSignIn and the
  // callback. Kept in sessionStorage because the redirect reloads the page.
  let verifier = readPending().verifier
  let expectedState = readPending().state
  let expectedNonce = readPending().nonce

  function savePending(): void {
    try {
      sessionStorage.setItem(
        pendingKey,
        JSON.stringify({ verifier, state: expectedState, nonce: expectedNonce }),
      )
    } catch {
      // Storage can be disabled; the callback then fails with state mismatch,
      // which the view reports rather than hanging.
    }
  }

  function clearPending(): void {
    try {
      sessionStorage.removeItem(pendingKey)
    } catch {
      // Nothing to clean up.
    }
  }

  function token(at: number = deps.now()): string {
    if (state.kind !== 'signed-in') {
      return ''
    }
    if (at >= expiresAt) {
      accessToken = ''
      setState({ kind: 'expired' })
      return ''
    }
    return accessToken
  }

  async function beginSignIn(): Promise<void> {
    setState({ kind: 'signing-in' })
    let discovery: Discovery
    let challenge: string
    try {
      discovery = await deps.discover(deps.config.issuer)
      verifier = deps.randomString()
      expectedState = deps.randomString()
      expectedNonce = deps.randomString()
      challenge = await deps.challengeFor(verifier)
      savePending()
    } catch (err) {
      // Never strand the button on "Signing in…". Name the failing step: a
      // rejected certificate, an offline issuer and a missing secure context
      // all look alike from the outside but need different fixes.
      failSignIn(signInReason(err, deps.config))
      throw err
    }
    deps.navigate(
      authorizeURL({ config: deps.config, discovery, state: expectedState, nonce: expectedNonce, challenge }),
    )
  }

  // failSignIn returns to the signed-out view with a message the view shows.
  function failSignIn(message = 'Sign-in could not start.'): void {
    verifier = ''
    expectedState = ''
    expectedNonce = ''
    clearPending()
    setState({ kind: 'signed-out', message })
  }

  /** completeSignIn validates the callback and exchanges the code. */
  async function completeSignIn(href: string): Promise<void> {
    let code: string
    try {
      code = parseCallback(href, expectedState).code
    } catch (err) {
      // A rejected callback leaves the user signed out, not half-signed-in.
      failSignIn()
      throw err
    }
    const discovery = await deps.discover(deps.config.issuer)
    const tokens = await deps.exchangeCode({
      config: deps.config,
      discovery,
      code,
      verifier,
    })
    if (!nonceMatches(tokens.idToken, expectedNonce)) {
      // A mismatched or missing nonce is a replayed or forged response.
      failSignIn()
      throw new Error('id_token nonce does not match the sign-in request')
    }
    clearPending()
    onSignInOk(tokens, tokens.expiresIn)
  }

  /** onSignInOk holds a fresh token pair in memory. */
  function onSignInOk(tokens: Tokens, expiresIn: number): void {
    // A completed sign-in never needs the challenge again.
    verifier = ''
    expectedState = ''
    expectedNonce = ''
    clearPending()
    accessToken = tokens.accessToken
    refreshToken = tokens.refreshToken
    expiresAt = deps.now() + Math.max(expiresIn, 0) * 1000
    setState({ kind: 'signed-in', subject: subjectOf(tokens.accessToken), expiresAt })
  }

  /** refreshTokens asks the auth server for a new pair. */
  async function refreshTokens(): Promise<boolean> {
    if (!refreshToken) {
      setState({ kind: 'expired' })
      return false
    }
    try {
      const discovery = await deps.discover(deps.config.issuer)
      const tokens = await deps.refresh({ config: deps.config, discovery, refreshToken })
      onSignInOk(tokens, tokens.expiresIn)
      return true
    } catch {
      setState({ kind: 'expired' })
      return false
    }
  }

  /** signOut clears memory and then the auth server session. */
  async function signOut(): Promise<void> {
    accessToken = ''
    refreshToken = ''
    expiresAt = 0
    verifier = ''
    expectedState = ''
    expectedNonce = ''
    clearPending()
    setState({ kind: 'signed-out' })
    try {
      const discovery = await deps.discover(deps.config.issuer)
      if (discovery.end_session_endpoint) {
        const url = new URL(discovery.end_session_endpoint)
        url.searchParams.set('client_id', deps.config.clientId)
        url.searchParams.set('post_logout_redirect_uri', deps.config.logoutRedirectURI)
        deps.navigate(url.toString())
      }
    } catch {
      // Offline sign-out is still a sign-out.
    }
  }

  function markExpired(): void {
    accessToken = ''
    setState({ kind: 'expired' })
  }

  function markForbidden(): void {
    setState({ kind: 'forbidden' })
  }

  function markLimit(resetsAt: string): void {
    setState({ kind: 'limit', resetsAt })
  }

  // setState drops the keys of the previous state, so a render never sees a
  // stale subject or resetsAt from a state it no longer is.
  function setState(next: AuthState): void {
    for (const key of Object.keys(state)) {
      delete (state as Record<string, unknown>)[key]
    }
    Object.assign(state, next)
  }

  return {
    state,
    token,
    hasPermission: (perm: string) => hasPermission({ token }, perm),
    beginSignIn,
    completeSignIn,
    onSignInOk,
    refreshTokens,
    signOut,
    markExpired,
    markForbidden,
    markLimit,
  }
}

// signInReason turns a failed sign-in start into one actionable sentence. The
// browser hides the reason for a rejected certificate behind a bare TypeError,
// so the message names the likely cause and the check to run.
function signInReason(err: unknown, config: { issuer: string }): string {
  const text = err instanceof Error ? err.message : String(err)
  if (/subtle|secure context/i.test(text) || typeof crypto === 'undefined' || !crypto.subtle) {
    return 'Sign-in needs a secure context. Open the app at http://127.0.0.1:5173/ or http://localhost:5173/, not a LAN address.'
  }
  return `Could not reach the auth server at ${config.issuer}. If the certificate is not trusted the browser refuses silently: open that address in a new tab and confirm there is no security warning.`
}

// HasPermission reports whether the current access token carries perm. It is for
// rendering only: the API is the authority and enforces every route.
function hasPermission(auth: { token: () => string }, perm: string): boolean {
  const token = auth.token()
  if (!token) {
    return false
  }
  const claims = claimsOf(token)
  const permissions = claims["permissions"]
  if (Array.isArray(permissions)) {
    return permissions.includes(perm)
  }
  const scope = claims["scope"]
  return typeof scope === "string" && scope.split(" ").includes(perm)
}

// nonceMatches reports whether the id_token carries the nonce this sign-in
// sent. The signature is not checked here: the API validates the access token,
// and the id_token is only used to bind the response to this request.
function nonceMatches(idToken: string | undefined, want: string): boolean {
  if (!idToken || !want) {
    return false
  }
  return claimOf(idToken, 'nonce') === want
}

// claimsOf decodes a JWT payload without verifying the signature. The API
// verifies every token it receives; this is for rendering only.
function claimsOf(jwt: string): Record<string, unknown> {
  const part = jwt.split(".")[1]
  if (!part) {
    return {}
  }
  try {
    const padded = part.replaceAll("-", "+").replaceAll("_", "/")
    const json = decodeURIComponent(
      atob(padded)
        .split("")
        .map((c) => `%${c.charCodeAt(0).toString(16).padStart(2, "0")}`)
        .join(""),
    )
    return JSON.parse(json) as Record<string, unknown>
  } catch {
    return {}
  }
}

// claimOf decodes one claim from a JWT payload without verifying the
// signature. The API verifies every token it receives.
function claimOf(jwt: string, name: string): string {
  const part = jwt.split('.')[1]
  if (!part) {
    return ''
  }
  try {
    const padded = part.replaceAll('-', '+').replaceAll('_', '/')
    const json = decodeURIComponent(
      atob(padded)
        .split('')
        .map((c) => `%${c.charCodeAt(0).toString(16).padStart(2, '0')}`)
        .join(''),
    )
    const claims = JSON.parse(json) as Record<string, unknown>
    const value = claims[name]
    return typeof value === 'string' ? value : ''
  } catch {
    return ''
  }
}

function subjectOf(jwt: string): string {
  return claimOf(jwt, 'sub')
}
