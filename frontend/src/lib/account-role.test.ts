import { describe, expect, it } from 'vitest'

import { accountRoleLabel } from './account-role'

describe('accountRoleLabel', () => {
  it('names an administrator Admin', () => {
    expect(accountRoleLabel(['chat:use', 'research:run', 'admin:manage'])).toBe('Admin')
  })

  it('names every other signed-in user a Beta tester', () => {
    expect(accountRoleLabel(['chat:use', 'research:run'])).toBe('Beta tester')
    expect(accountRoleLabel(['chat:use'])).toBe('Beta tester')
    expect(accountRoleLabel([])).toBe('Beta tester')
  })
})
