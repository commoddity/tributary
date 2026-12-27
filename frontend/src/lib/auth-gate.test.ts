// @vitest-environment jsdom

import { describe, expect, it } from 'vitest'

import { authGate, type GateInput } from './auth-gate'

function input(overrides: Partial<GateInput> = {}): GateInput {
  return {
    configured: true,
    state: 'signed-out',
    ...overrides,
  }
}

describe('authGate', () => {
  it('redirects to the auth host when the session is signed out', () => {
    expect(authGate(input())).toBe('redirect')
  })

  it('redirects to the auth host when the session expired', () => {
    expect(authGate(input({ state: 'expired' }))).toBe('redirect')
  })

  it('shows the app only when signed in', () => {
    expect(authGate(input({ state: 'signed-in' }))).toBe('app')
  })

  it('shows a no-access state for a valid token without permission', () => {
    expect(authGate(input({ state: 'forbidden' }))).toBe('forbidden')
  })

  it('shows the limit notice when a limit was hit', () => {
    expect(authGate(input({ state: 'limit' }))).toBe('limit')
  })

  it('shows a configuration notice when sign-in is not configured', () => {
    expect(authGate(input({ configured: false }))).toBe('unconfigured')
  })
})

describe('TokenField removal', () => {
  it('is deleted and nothing references it', async () => {
    const files = import.meta.glob('../**/*.{ts,vue}', { query: '?raw', import: 'default', eager: true }) as Record<
      string,
      string
    >
    const offenders = Object.entries(files)
      .filter(([path]) => !path.endsWith('auth-gate.test.ts'))
      .filter(([, text]) => text.includes('TokenField'))
      .map(([path]) => path)
    expect(offenders).toEqual([])
  })
})
