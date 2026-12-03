export function shouldAutofillDevToken(hostname: string, token: string): boolean {
  if (token !== '') {
    return false
  }
  return hostname === 'localhost' || hostname === '127.0.0.1'
}
