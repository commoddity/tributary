import { describe, expect, it } from 'vitest';

import { citationPresentation } from './links';

describe('citationPresentation', () => {
  const cases: {
    name: string;
    kind?: string;
    deepLink?: string;
    locator?: { start_ms?: number; section_path?: string[] };
    want: ReturnType<typeof citationPresentation>;
  }[] = [
    {
      name: 'article external URL unchanged',
      kind: 'article',
      deepLink:
        'https://example.com/doc#:~:text=hello%20world',
      want: {
        kind: 'external',
        href: 'https://example.com/doc#:~:text=hello%20world',
        label: 'Open passage',
      },
    },
    {
      name: 'youtube watch to embed',
      kind: 'video',
      deepLink: 'https://www.youtube.com/watch?v=abc123',
      locator: { start_ms: 45_000 },
      want: {
        kind: 'youtube-embed',
        embedUrl: 'https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=45',
      },
    },
    {
      name: 'vimeo external only',
      kind: 'video',
      deepLink: 'https://vimeo.com/12345#t=30',
      want: {
        kind: 'external',
        href: 'https://vimeo.com/12345#t=30',
        label: 'Open video',
      },
    },
    {
      name: 'podcast direct audio',
      kind: 'podcast_episode',
      deepLink: 'https://cdn.example.com/ep.mp3#t=120',
      locator: { start_ms: 120_000 },
      want: {
        kind: 'audio',
        src: 'https://cdn.example.com/ep.mp3',
        startSec: 120,
      },
    },
    {
      name: 'podcast on youtube embed',
      kind: 'podcast_episode',
      deepLink: 'https://www.youtube.com/watch?v=xyz',
      locator: { start_ms: 12_000 },
      want: {
        kind: 'youtube-embed',
        embedUrl: 'https://www.youtube-nocookie.com/embed/xyz?enablejsapi=1&start=12',
      },
    },
    {
      name: 'book reader path',
      kind: 'book',
      deepLink: '/read/7?section=ch1&char_start=10',
      want: {
        kind: 'reader',
        href: '/read/7?section=ch1&char_start=10',
      },
    },
    {
      name: 'book reader path with chunk_id',
      kind: 'book',
      deepLink: '/read/42?chunk_id=5&section=Part+I',
      want: {
        kind: 'reader',
        href: '/read/42?chunk_id=5&section=Part+I',
      },
    },
    {
      name: 'book empty link with section',
      kind: 'book',
      deepLink: '',
      locator: { section_path: ['Part I', 'Chapter 2'] },
      want: {
        kind: 'text-only',
        sectionPath: ['Part I', 'Chapter 2'],
      },
    },
    {
      name: 'direct mp4 video keeps the query',
      kind: 'video',
      deepLink: 'https://cdn.example.com/clip.mp4?token=1#t=12',
      locator: { start_ms: 12_000 },
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.mp4?token=1',
        startSec: 12,
      },
    },
    {
      name: 'podcast start from the t fragment',
      kind: 'podcast_episode',
      deepLink: 'https://cdn.example.com/ep.mp3#t=15',
      want: {
        kind: 'audio',
        src: 'https://cdn.example.com/ep.mp3',
        startSec: 15,
      },
    },
    {
      name: 'podcast start from the start query',
      kind: 'podcast_episode',
      deepLink: 'https://cdn.example.com/ep.mp3?start=9',
      want: {
        kind: 'audio',
        src: 'https://cdn.example.com/ep.mp3?start=9',
        startSec: 9,
      },
    },
    {
      name: 'direct m4v video',
      kind: 'video',
      deepLink: 'https://cdn.example.com/clip.m4v',
      locator: { start_ms: 1000 },
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.m4v',
        startSec: 1,
      },
    },
    {
      name: 'direct ogv documentary',
      kind: 'documentary',
      deepLink: 'https://cdn.example.com/clip.ogv',
      locator: { start_ms: 2000 },
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.ogv',
        startSec: 2,
      },
    },
    {
      name: 'direct ogg video',
      kind: 'video',
      deepLink: 'https://cdn.example.com/clip.ogg',
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.ogg',
        startSec: 0,
      },
    },
    {
      name: 'direct mov video',
      kind: 'video',
      deepLink: 'https://cdn.example.com/clip.mov#t=4',
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.mov',
        startSec: 4,
      },
    },
    {
      name: 'direct webm documentary',
      kind: 'documentary',
      deepLink: 'https://cdn.example.com/clip.webm',
      locator: { start_ms: 4000 },
      want: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.webm',
        startSec: 4,
      },
    },
    {
      name: 'vimeo gains a time hash from start_ms',
      kind: 'video',
      deepLink: 'https://vimeo.com/12345',
      locator: { start_ms: 30_000 },
      want: {
        kind: 'external',
        href: 'https://vimeo.com/12345#t=30',
        label: 'Open video',
      },
    },
    {
      name: 'mp4 directory stays external',
      kind: 'video',
      deepLink: 'https://cdn.example.com/files/clip.mp4/playlist',
      want: {
        kind: 'external',
        href: 'https://cdn.example.com/files/clip.mp4/playlist',
        label: 'Open video',
      },
    },
    {
      name: 'denied empty link',
      kind: 'article',
      deepLink: '',
      want: { kind: 'none' },
    },
  ];

  it.each(cases)('$name', ({ kind, deepLink, locator, want }) => {
    expect(citationPresentation(kind, deepLink, locator)).toEqual(want);
  });
});
