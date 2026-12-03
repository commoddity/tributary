// The app-wide auth instance, built once from the public config the API
// serves. A view imports session only when it needs to act on the session; the
// components stay prop-driven so tests never depend on this singleton.

import { watch } from 'vue'

import { createAuth, type Auth } from './auth'
import { setAuthStatusHandler, setToken } from './api'
import { discover, exchangeCode, refresh } from './oidc'

export type PublicConfig = {
  issuer: string
  client_id: string
  audience: string
  redirect_uri: string
  logout_redirect_uri: string
}

let instance: Auth | null = null
let config: PublicConfig | null = null
// The in-flight build. App and the callback page both call session() on the
// same page load; caching the promise keeps them on ONE auth instance. Without
// this they each build their own, and the callback signs in on the instance
// the shell never sees.
let building: Promise<Auth | null> | null = null

/** loadConfig fetches the public browser auth config from the API. */
export async function loadConfig(): Promise<PublicConfig | null> {
  if (config) {
    return config
  }
  try {
    const res = await fetch('/v1/auth/config', { headers: { accept: 'application/json' } })
    if (!res.ok) {
      return null
    }
    const body = (await res.json()) as PublicConfig
    config = body
    return body
  } catch {
    return null
  }
}

/** session returns the app auth instance, or null when sign-in is not configured. */
export async function session(): Promise<Auth | null> {
  if (instance) {
    return instance
  }
  if (building) {
    return building
  }
  building = build()
  try {
    return await building
  } finally {
    building = null
  }
}

async function build(): Promise<Auth | null> {
  const cfg = await loadConfig()
  if (!cfg || !cfg.issuer || !cfg.client_id) {
    return null
  }
  const auth = createAuth({
    config: {
      issuer: cfg.issuer,
      clientId: cfg.client_id,
      audience: cfg.audience,
      redirectURI: cfg.redirect_uri,
      logoutRedirectURI: cfg.logout_redirect_uri,
    },
    discover,
    exchangeCode: (input) => exchangeCode(input),
    refresh: (input) => refresh(input),
    navigate: (url) => {
      window.location.assign(url)
    },
    now: () => Date.now(),
    challengeFor: async (verifier) => {
      const { challengeFor } = await import('./oidc')
      return challengeFor(verifier)
    },
    randomString: () => {
      const buf = new Uint8Array(32)
      crypto.getRandomValues(buf)
      return Array.from(buf, (b) => b.toString(16).padStart(2, '0')).join('')
    },
  })
  instance = auth

  // Keep api.ts's bearer token in step with the session. Without this, every
  // request goes out unauthenticated, answers 401, and the session is marked
  // expired immediately after a successful sign-in. A watcher, not one call:
  // the token appears only when the callback completes.
  watch(() => auth.state.kind, () => syncToken(auth), { immediate: true })

  // Route the API's auth outcomes into the session states the shell renders.
  setAuthStatusHandler((status, body) => {
    if (!instance) {
      return
    }
    if (status === 401) {
      instance.markExpired()
      syncToken(instance)
    } else if (status === 403) {
      instance.markForbidden()
    } else if (status === 429 && body.code === 'limit_reached') {
      instance.markLimit(String(body.resets_at ?? ''))
    }
  })
  return instance
}

// syncToken copies the session's access token into the API client.
function syncToken(auth: Auth): void {
  setToken(auth.token())
}

/** resetSession clears the singleton. Tests use it. */
export function resetSession(): void {
  instance = null
  config = null
  building = null
  setToken('')
}

/** installSession replaces the singleton with a ready session. Tests use it to
 * mount the app in a signed-in state without an auth server. */
export function installSession(auth: Auth): void {
  instance = auth
  config = { issuer: 'test', client_id: 'test', audience: '', redirect_uri: '', logout_redirect_uri: '' }
}
