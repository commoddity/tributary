import type { CitationLocator } from './api';

const YOUTUBE_HOSTS = new Set([
  'youtube.com',
  'www.youtube.com',
  'm.youtube.com',
  'youtu.be',
  'youtube-nocookie.com',
  'www.youtube-nocookie.com',
  'music.youtube.com',
]);

function normalizeHost(host: string): string {
  return host.toLowerCase().replace(/\.$/, '');
}

export function isYouTubeURL(deepLink: string): boolean {
  try {
    const u = new URL(deepLink);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') {
      return false;
    }
    return YOUTUBE_HOSTS.has(normalizeHost(u.hostname));
  } catch {
    return false;
  }
}

export function youtubeVideoId(deepLink: string): string {
  try {
    const u = new URL(deepLink);
    const host = normalizeHost(u.hostname);
    if (host === 'youtu.be') {
      const id = u.pathname.replace(/^\//, '').split('/')[0] ?? '';
      return id.length > 0 ? id : '';
    }
    if (YOUTUBE_HOSTS.has(host)) {
      const v = u.searchParams.get('v');
      if (v) {
        return v;
      }
      const parts = u.pathname.split('/').filter(Boolean);
      const embedIdx = parts.indexOf('embed');
      if (embedIdx >= 0 && parts[embedIdx + 1]) {
        return parts[embedIdx + 1]!;
      }
      const shortIdx = parts.indexOf('shorts');
      if (shortIdx >= 0 && parts[shortIdx + 1]) {
        return parts[shortIdx + 1]!;
      }
    }
  } catch {
    return '';
  }
  return '';
}

function parseTimeParam(raw: string): number | null {
  if (/^\d+$/.test(raw)) {
    return Math.max(0, parseInt(raw, 10));
  }
  const m = /^(\d+)s$/i.exec(raw);
  if (m) {
    return Math.max(0, parseInt(m[1]!, 10));
  }
  return null;
}

export function startSecondsFromDeepLink(
  deepLink: string | undefined,
  locator?: CitationLocator,
): number {
  if (locator?.start_ms != null && locator.start_ms >= 0) {
    return Math.floor(locator.start_ms / 1000);
  }
  if (!deepLink) {
    return 0;
  }
  try {
    const u = new URL(deepLink);
    for (const key of ['t', 'start']) {
      const raw = u.searchParams.get(key);
      if (raw != null && raw !== '') {
        const n = parseTimeParam(raw);
        if (n != null) {
          return n;
        }
      }
    }
    const frag = u.hash.replace(/^#/, '');
    const match = /^t=([0-9smh]+)$/i.exec(frag);
    if (match) {
      const n = parseTimeParam(match[1]!);
      if (n != null) {
        return n;
      }
    }
  } catch {
    return 0;
  }
  return 0;
}

export function youtubeNocookieEmbed(deepLink: string, locator?: CitationLocator): string {
  const id = youtubeVideoId(deepLink);
  if (!id) {
    return '';
  }
  const start = startSecondsFromDeepLink(deepLink, locator);
  const u = new URL(`https://www.youtube-nocookie.com/embed/${encodeURIComponent(id)}`);
  u.searchParams.set('enablejsapi', '1');
  if (start > 0) {
    u.searchParams.set('start', String(start));
  }
  return u.toString();
}
