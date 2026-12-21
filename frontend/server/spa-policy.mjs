export const pageCSP =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; media-src 'self' https:; frame-src https://www.youtube-nocookie.com";

export function classify(pathname) {
  if (pathname === '/v1' || pathname.startsWith('/v1/') || pathname === '/mcp' || pathname.startsWith('/mcp/')) {
    return 'proxy';
  }
  const last = pathname.slice(pathname.lastIndexOf('/') + 1);
  if (last.includes('.')) return 'file';
  return 'index';
}
