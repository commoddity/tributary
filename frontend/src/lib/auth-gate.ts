// The rule the app shell uses to choose what to render. Keeping it a pure
// function makes every state testable without mounting App.vue.

export type GateInput = {
  /** Whether the API served usable web_auth values. */
  configured: boolean
  /** The session state's kind. */
  state: 'signed-out' | 'signing-in' | 'signed-in' | 'expired' | 'forbidden' | 'limit'
  /** Whether the API could be reached at all. An unreachable API is not a
   *  signed-out browser: redirecting to the auth host cannot help, so it stays
   *  on the sign-in view and reports the failure instead of looping. */
  unreachable?: boolean
}

export type GateView = 'unconfigured' | 'redirect' | 'sign-in' | 'app' | 'forbidden' | 'limit'

/** authGate names the view the shell should render. */
export function authGate(input: GateInput): GateView {
  if (!input.configured) {
    return 'unconfigured'
  }
  switch (input.state) {
    case 'signed-in':
      return 'app'
    case 'forbidden':
      return 'forbidden'
    case 'limit':
      return 'limit'
    case 'signing-in':
      // The browser is already on its way to the auth host.
      return 'sign-in'
    default:
      // A reachable API that reports no session means the browser has no valid
      // cookie, so the shell sends it to the auth host rather than showing a
      // sign-in page of its own.
      return input.unreachable ? 'sign-in' : 'redirect'
  }
}
