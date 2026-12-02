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
  | { kind: 'reader'; href: string }
  | { kind: 'text-only'; sectionPath: string[] };

export { youtubeNocookieEmbed, youtubeVideoId };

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

  if (isTimedMediaKind(kind)) {
    return { kind: 'external', href: link, label: 'Open video' };
  }

  if (link.startsWith('http://') || link.startsWith('https://')) {
    return { kind: 'external', href: link, label: 'Open passage' };
  }

  if (isBookKind(kind)) {
    return { kind: 'none' };
  }

  return { kind: 'none' };
}