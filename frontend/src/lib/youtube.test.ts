import { describe, expect, it } from 'vitest';

import {
  isYouTubeURL,
  startSecondsFromDeepLink,
  youtubeNocookieEmbed,
  youtubeVideoId,
} from './youtube';

describe('isYouTubeURL', () => {
  it('matches watch URLs', () => {
    expect(isYouTubeURL('https://www.youtube.com/watch?v=abc')).toBe(true);
  });

  it('rejects non-YouTube hosts', () => {
    expect(isYouTubeURL('https://vimeo.com/12345')).toBe(false);
  });
});

describe('youtube helpers', () => {
  it('extracts watch id', () => {
    expect(youtubeVideoId('https://www.youtube.com/watch?v=abc123')).toBe('abc123');
  });

  it('builds nocookie embed with start', () => {
    expect(
      youtubeNocookieEmbed('https://youtu.be/abc123?t=90', { start_ms: 90_000 }),
    ).toBe('https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=90');
  });

  it('omits start when the second is zero', () => {
    expect(youtubeNocookieEmbed('https://www.youtube.com/watch?v=abc123')).toBe(
      'https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1',
    );
  });

  it('treats music.youtube.com as YouTube', () => {
    expect(isYouTubeURL('https://music.youtube.com/watch?v=abc123')).toBe(true);
    expect(
      youtubeNocookieEmbed('https://music.youtube.com/watch?v=abc123', { start_ms: 1000 }),
    ).toBe('https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=1');
  });

  it('prefers locator start_ms', () => {
    expect(
      startSecondsFromDeepLink('https://example.com/vid#t=10', { start_ms: 5000 }),
    ).toBe(5);
  });
});
