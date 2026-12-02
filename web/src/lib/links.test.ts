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
        embedUrl: 'https://www.youtube-nocookie.com/embed/abc123?start=45',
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
        embedUrl: 'https://www.youtube-nocookie.com/embed/xyz?start=12',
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