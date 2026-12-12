import type { CitationLocator } from './api';

import {
  isYouTubeURL,
  startSecondsFromDeepLink,
  youtubeNocookieEmbed,
  youtubeVideoId,
} from './youtube';

export type CitationPresentation =
  | { kind: 'none' }
  | { kind: 'external'; href: string; label: string }
  | { kind: 'youtube-embed'; embedUrl: string }
  | { kind: 'audio'; src: string; startSec: number }
  | { kind: 'video'; src: string; startSec: number }
  | { kind: 'reader'; href: string }
  | { kind: 'text-only'; sectionPath: string[] };

export { youtubeNocookieEmbed, youtubeVideoId };

const VIDEO_EXTENSIONS = new Set(['mp4', 'm4v', 'webm', 'ogv', 'ogg', 'mov']);

function audioSrcWithoutFragment(deepLink: string): string {
  try {
    const u = new URL(deepLink);
    u.hash = '';
    return u.toString();
  } catch {
    return deepLink;
  }
}

function isBookKind(kind?: string): boolean {
  return kind === 'book' || kind === 'report';
}

function isTimedMediaKind(kind?: string): boolean {
  return kind === 'video' || kind === 'documentary' || kind === 'podcast_episode';
}

function isDirectVideoFile(link: string): boolean {
  try {
    const u = new URL(link);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') {
      return false;
    }
    const segments = u.pathname.split('/').filter((part) => part.length > 0);
    const last = segments[segments.length - 1] ?? '';
    const dot = last.lastIndexOf('.');
    if (dot <= 0 || dot === last.length - 1) {
      return false;
    }
    return VIDEO_EXTENSIONS.has(last.slice(dot + 1).toLowerCase());
  } catch {
    return false;
  }
}

function timedExternalHref(link: string, locator?: CitationLocator): string {
  const seconds = startSecondsFromDeepLink(link, locator);
  if (seconds <= 0) {
    return link;
  }
  try {
    const u = new URL(link);
    u.hash = `t=${seconds}`;
    return u.toString();
  } catch {
    return link;
  }
}

export function citationPresentation(
  kind: string | undefined,
  deepLink: string | undefined,
  locator?: CitationLocator,
): CitationPresentation {
  const link = deepLink?.trim() ?? '';

  if (link === '') {
    if (isBookKind(kind) && locator?.section_path && locator.section_path.length > 0) {
      return { kind: 'text-only', sectionPath: locator.section_path };
    }
    return { kind: 'none' };
  }

  if (link.startsWith('/read/')) {
    return { kind: 'reader', href: link };
  }

  if (isYouTubeURL(link)) {
    const embedUrl = youtubeNocookieEmbed(link, locator);
    if (embedUrl) {
      return { kind: 'youtube-embed', embedUrl };
    }
  }

  if (kind === 'podcast_episode' && !isYouTubeURL(link)) {
    const startSec = startSecondsFromDeepLink(link, locator);
    return {
      kind: 'audio',
      src: audioSrcWithoutFragment(link),
      startSec,
    };
  }

  if ((kind === 'video' || kind === 'documentary') && isDirectVideoFile(link)) {
    return {
      kind: 'video',
      src: audioSrcWithoutFragment(link),
      startSec: startSecondsFromDeepLink(link, locator),
    };
  }

  if (isTimedMediaKind(kind)) {
    return { kind: 'external', href: timedExternalHref(link, locator), label: 'Open video' };
  }

  if (link.startsWith('http://') || link.startsWith('https://')) {
    return { kind: 'external', href: link, label: 'Open passage' };
  }

  if (isBookKind(kind)) {
    return { kind: 'none' };
  }

  return { kind: 'none' };
}
