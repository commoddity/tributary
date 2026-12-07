// @vitest-environment jsdom

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { resetSession, session } from './session'

const cfg = {
  issuer: 'https://auth.test/',
  client_id: 'spa',
  audience: 'https://api.test',
  redirect_uri: 'http://127.0.0.1:5173/callback',
  logout_redirect_uri: 'http://127.0.0.1:5173/',
}

describe('session singleton', () => {
  beforeEach(() => {
    resetSession()
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(cfg), { status: 200 })))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    resetSession()
  })

  it('returns one instance to concurrent callers', async () => {
    // App and the callback page both call session() on /callback. Two
    // instances would sign in on one and leave the shell signed out.
    const [a, b] = await Promise.all([session(), session()])
    expect(a).toBe(b)
    expect(a).not.toBeNull()
  })

  it('keeps returning the same instance afterwards', async () => {
    const first = await session()
    const second = await session()
    expect(second).toBe(first)
  })

  it('returns null when sign-in is not configured', async () => {
    resetSession()
    vi.stubGlobal('fetch', vi.fn(async () => new Response('{}', { status: 200 })))
    expect(await session()).toBeNull()
  })
})
