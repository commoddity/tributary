// The browser session: an in-memory token store with explicit, renderable
// states.
//
// Access tokens are never written to localStorage or sessionStorage. A reload
// therefore requires a new sign-in; the refresh token lives with the auth
// server, not in this module.

import { reactive } from 'vue'

import type { Discovery, OIDCConfig, Tokens } from './oidc'
import { authorizeURL, parseCallback } from './oidc'

/** The states the app shell renders. */
export type AuthState =
  | { kind: 'signed-out' }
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

export function createAuth(deps: AuthDeps) {
  const state = reactive<AuthState>({ kind: 'signed-out' })
  // In-memory only. These never leave this closure.
  let accessToken = ''
  let refreshToken = ''
  let expiresAt = 0
  // The in-flight PKCE pair, valid only between beginSignIn and the callback.
  let verifier = ''
  let expectedState = ''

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
    const discovery = await deps.discover(deps.config.issuer)
    verifier = deps.randomString()
    expectedState = deps.randomString()
    const nonce = deps.randomString()
    const challenge = await deps.challengeFor(verifier)
    deps.navigate(authorizeURL({ config: deps.config, discovery, state: expectedState, nonce, challenge }))
  }

  /** completeSignIn validates the callback and exchanges the code. */
  async function completeSignIn(href: string): Promise<void> {
    let code: string
    try {
      code = parseCallback(href, expectedState).code
    } catch (err) {
      // A rejected callback leaves the user signed out, not half-signed-in.
      setState({ kind: 'signed-out' })
      verifier = ''
      expectedState = ''
      throw err
    }
    const discovery = await deps.discover(deps.config.issuer)
    const tokens = await deps.exchangeCode({
      config: deps.config,
      discovery,
      code,
      verifier,
    })
    onSignInOk(tokens, tokens.expiresIn)
  }

  /** onSignInOk holds a fresh token pair in memory. */
  function onSignInOk(tokens: Tokens, expiresIn: number): void {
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

// subjectOf reads the `sub` claim without verifying the signature: the API
// verifies every token, and this is only for display.
function subjectOf(jwt: string): string {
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
    const claims = JSON.parse(json) as { sub?: string }
    return claims.sub ?? ''
  } catch {
    return ''
  }
}
