// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'

import {
  CHAT_SCROLL_STORAGE_KEY,
  readChatScroll,
  saveChatScroll,
} from './chat-scroll'

describe('chat-scroll', () => {
  beforeEach(() => localStorage.clear())

  it('round-trips a saved position per thread', () => {
    saveChatScroll('c1', { atBottom: true, scrollTop: 0 })
    saveChatScroll('c2', { atBottom: false, scrollTop: 480 })
    expect(readChatScroll('c1')).toEqual({ atBottom: true, scrollTop: 0 })
    expect(readChatScroll('c2')).toEqual({ atBottom: false, scrollTop: 480 })
  })

  it('returns null for an unsaved thread or an empty id', () => {
    saveChatScroll('', { atBottom: true, scrollTop: 0 })
    expect(readChatScroll('')).toBeNull()
    expect(readChatScroll('c1')).toBeNull()
  })

  it('ignores corrupted storage', () => {
    localStorage.setItem(CHAT_SCROLL_STORAGE_KEY, 'not json')
    expect(readChatScroll('c1')).toBeNull()
    localStorage.setItem(CHAT_SCROLL_STORAGE_KEY, JSON.stringify({ c1: { atBottom: 'yes' } }))
    expect(readChatScroll('c1')).toBeNull()
  })

  it('clamps a negative scrollTop to zero', () => {
    saveChatScroll('c1', { atBottom: false, scrollTop: -20 })
    expect(readChatScroll('c1')).toEqual({ atBottom: false, scrollTop: 0 })
  })
})
