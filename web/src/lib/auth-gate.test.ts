// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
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
  it('asks for sign-in when the session is signed out', () => {
    expect(authGate(input())).toBe('sign-in')
  })

  it('asks for sign-in again when the session expired', () => {
    expect(authGate(input({ state: 'expired' }))).toBe('sign-in')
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
    // Without web_auth the app cannot authenticate at all; say so instead of
    // offering a button that cannot work.
    expect(authGate(input({ configured: false }))).toBe('unconfigured')
  })
})

describe('TokenField removal', () => {
  it('is deleted and nothing references it', async () => {
    // Read the source files as text: a bundler import of a missing file fails
    // at build time, so this asserts on the strings instead.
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
