/** accountRoleLabel is the badge an Account modal shows for the signed-in user. */
export function accountRoleLabel(permissions: string[]): 'Admin' | 'Beta tester' {
  return permissions.includes('admin:manage') ? 'Admin' : 'Beta tester'
}
