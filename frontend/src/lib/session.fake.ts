// A signed-in session for view tests.

import { reactive } from 'vue'

import { installSession, type Auth, type AuthState } from './session'

export type FakeSessionOptions = {
  subject?: string
  email?: string
  permissions?: string[]
}

/** signedInSession returns an Auth that is already signed in. */
export function signedInSession(options: FakeSessionOptions = {}): Auth {
  const subject = options.subject ?? 'user-1'
  const email = options.email ?? 'reader@example.test'
  const permissions = options.permissions ?? ['chat:use', 'research:run']
  const state = reactive<AuthState>({
    kind: 'signed-in',
    subject,
    email,
    permissions,
  })

  return {
    state,
    beginSignIn: async () => {},
    signOut: async () => {},
    refresh: async () => {},
    hasPermission: (perm: string) => {
      const current = state as AuthState
      return current.kind === 'signed-in' && current.permissions.includes(perm)
    },
  }
}

/** signIn installs a signed-in session, so App renders the app not the gate. */
export function signIn(options: FakeSessionOptions = {}): Auth {
  const auth = signedInSession(options)
  installSession(auth)
  return auth
}
