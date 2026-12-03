import { describe, expect, it } from 'vitest'

import { shouldAutofillDevToken } from './dev-token'

describe('shouldAutofillDevToken', () => {
  it('autofills only an empty token on localhost', () => {
    expect(shouldAutofillDevToken('127.0.0.1', '')).toBe(true)
    expect(shouldAutofillDevToken('localhost', '')).toBe(true)
    expect(shouldAutofillDevToken('127.0.0.1', 'other')).toBe(false)
    expect(shouldAutofillDevToken('example.com', '')).toBe(false)
  })
})
