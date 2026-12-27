// The signed-in check the shell makes before it serves any HTML: a browser with
// no session cookie is redirected to the auth host, so it never downloads the
// bundle or waits for a round trip to decide.

export const sessionCookie = 'session';

/** hasSession reports whether the request carries a non-empty session cookie. */
export function hasSession(cookieHeader) {
  if (typeof cookieHeader !== 'string' || cookieHeader === '') return false;
  for (const part of cookieHeader.split(';')) {
    const eq = part.indexOf('=');
    if (eq < 0) continue;
    if (part.slice(0, eq).trim() !== sessionCookie) continue;
    return part.slice(eq + 1).trim() !== '';
  }
  return false;
}

/** loginPath is where the API starts the authorization code flow. */
export function loginPath(returnTo) {
  return `/v1/auth/login?return_to=${encodeURIComponent(returnTo)}`;
}

/** returnToFor is the path a signed-in browser comes back to. */
export function returnToFor(url) {
  try {
    const parsed = new URL(url || '/', 'http://127.0.0.1');
    return parsed.pathname + parsed.search;
  } catch {
    return '/';
  }
}
