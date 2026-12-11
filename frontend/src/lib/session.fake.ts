// A signed-in session for view tests.
//
// The real session asks the API who the cookie belongs to, so a test that only
// needs the app shell to render past the sign-in gate installs this instead of
// standing up a fake auth server. Kept beside the module rather than in a test
// file so the three view specs that need it share one definition.

import { reactive } from 'vue'

import { installSession, type Auth, type AuthState } from './session'

export type FakeSessionOptions = {
  subject?: string
  permissions?: string[]
}

/** signedInSession returns an Auth that is already signed in. */
export function signedInSession(options: FakeSessionOptions = {}): Auth {
  const subject = options.subject ?? 'user-1'
  const permissions = options.permissions ?? ['chat:use', 'research:run']
  const state = reactive<AuthState>({
    kind: 'signed-in',
    subject,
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
