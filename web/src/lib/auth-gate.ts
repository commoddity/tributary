// The rule the app shell uses to choose what to render. Keeping it a pure
// function makes every state testable without mounting App.vue.

export type GateInput = {
  /** Whether the API served usable web_auth values. */
  configured: boolean
  /** The session state's kind. */
  state: 'signed-out' | 'signing-in' | 'signed-in' | 'expired' | 'forbidden' | 'limit'
}

export type GateView = 'unconfigured' | 'sign-in' | 'app' | 'forbidden' | 'limit'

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
    default:
      // signed-out, signing-in and expired all lead back to the sign-in view.
      return 'sign-in'
  }
}
