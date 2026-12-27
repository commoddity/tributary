// The browser's session, as this app sees it.

import { reactive } from 'vue'

import { setToken } from './api'

/** The states the app shell renders. */
export type AuthState =
  // message explains a failed sign-in attempt so the view can show it.
  | { kind: 'signed-out'; message?: string }
  | { kind: 'signing-in' }
  | {
      kind: 'signed-in'
      subject: string
      email: string
      permissions: string[]
      /** The conversation the browser should land on, when the server knows one. */
      conversationID?: string
    }
  | { kind: 'expired' }
  | { kind: 'forbidden' }
  | { kind: 'limit'; resetsAt: string }

export type PublicConfig = {
  issuer: string
  client_id: string
  audience: string
  redirect_uri: string
  logout_redirect_uri: string
}

export type Auth = {
  readonly state: AuthState
  beginSignIn: () => Promise<void>
  signOut: () => Promise<void>
  refresh: () => Promise<void>
  hasPermission: (perm: string) => boolean
}

let instance: Auth | null = null
let config: PublicConfig | null = null
// The in-flight build. App mounts once, but tests and a remount can ask twice;
// caching the promise keeps them on one instance.
let building: Promise<Auth | null> | null = null

function navigate(url: string): void {
  window.location.assign(url)
}

export function createSessionAuth(deps: {
  fetch: typeof fetch
  navigate: (url: string) => void
  path: () => string
}): Auth {
  const state = reactive<AuthState>({ kind: 'signed-out' })
  let permissions: string[] = []

  function setState(next: AuthState): void {
    for (const key of Object.keys(state)) {
      delete (state as Record<string, unknown>)[key]
    }
    Object.assign(state, next)
  }

  // refresh asks the API who the cookie belongs to. A 401 is simply signed out:
  // it is the normal state on a first visit, not an error to report.
  async function refresh(): Promise<void> {
    try {
      const res = await deps.fetch('/v1/auth/session', { headers: { accept: 'application/json' } })
      if (res.ok) {
        const body = (await res.json()) as {
          subject?: string
          email?: string
          permissions?: string[]
          conversation_id?: string
        }
        permissions = body.permissions ?? []
        setState({
          kind: 'signed-in',
          subject: body.subject ?? '',
          email: body.email ?? '',
          permissions,
          conversationID: body.conversation_id,
        })
        return
      }
      permissions = []
      if (res.status === 403) {
        setState({ kind: 'forbidden' })
        return
      }
      setState({ kind: 'signed-out' })
    } catch {
      permissions = []
      setState({ kind: 'signed-out', message: 'The API could not be reached.' })
    }
  }

  async function beginSignIn(): Promise<void> {
    setState({ kind: 'signing-in' })
    // The API starts the flow, so the PKCE verifier and the client secret never
    // exist in this process. return_to is a path, never a URL.
    deps.navigate(`/v1/auth/login?return_to=${encodeURIComponent(deps.path())}`)
  }

  async function signOut(): Promise<void> {
    permissions = []
    setState({ kind: 'signed-out' })
    // The API drops the session and, when the server publishes one, redirects to
    // the auth server's end-session endpoint.
    deps.navigate('/v1/auth/logout')
  }

  return {
    state,
    beginSignIn,
    signOut,
    refresh,
    hasPermission: (perm: string) => permissions.includes(perm),
  }
}

/** loadConfig fetches the browser auth config, or null when it is not set up. */
export async function loadConfig(): Promise<PublicConfig | null> {
  if (config) {
    return config
  }
  try {
    const res = await fetch('/v1/auth/config', { headers: { accept: 'application/json' } })
    if (!res.ok) {
      return null
    }
    config = (await res.json()) as PublicConfig
    return config
  } catch {
    return null
  }
}

/** session returns the app session, or null when sign-in is not configured. */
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
  // The cookie carries the credential, so the API client never sets an
  // Authorization header for the browser app.
  setToken('')
  const auth = createSessionAuth({
    fetch: (...args) => fetch(...args),
    navigate,
    path: () => window.location.pathname + window.location.search,
  })
  // A message from a refused callback arrives as a query parameter, because the
  // API redirected rather than rendering an error page.
  const refusal = new URLSearchParams(window.location.search).get('auth_error')
  if (refusal) {
    await Promise.resolve()
    Object.assign(auth.state, { kind: 'signed-out', message: refusal })
  } else {
    await auth.refresh()
  }
  instance = auth
  return auth
}

/** resetSession clears the singleton. Tests use it. */
export function resetSession(): void {
  instance = null
  config = null
  building = null
  setToken('')
}

/** installSession replaces the singleton with a ready session. Tests use it to
 * mount the app in a signed-in state without an API. */
export function installSession(auth: Auth): void {
  instance = auth
  config = { issuer: 'test', client_id: 'test', audience: '', redirect_uri: '', logout_redirect_uri: '' }
}
