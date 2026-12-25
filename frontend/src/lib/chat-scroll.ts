/** chat-scroll stores where each thread's transcript was scrolled, so a reload opens there. */
export type ChatScrollPosition = {
  /** atBottom means the reader was at the newest line; scrollTop then is ignored. */
  atBottom: boolean
  scrollTop: number
}

export const CHAT_SCROLL_STORAGE_KEY = 'tributary.chat.scroll'

type ChatScrollMap = Record<string, ChatScrollPosition>

function readMap(): ChatScrollMap {
  try {
    const raw = localStorage.getItem(CHAT_SCROLL_STORAGE_KEY)
    if (!raw) return {}
    const parsed = JSON.parse(raw) as unknown
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    return parsed as ChatScrollMap
  } catch {
    return {}
  }
}

function writeMap(map: ChatScrollMap): void {
  try {
    localStorage.setItem(CHAT_SCROLL_STORAGE_KEY, JSON.stringify(map))
  } catch {
    // Storage can be unavailable (private mode, quota, test stubs).
  }
}

/** Saved position for a thread, or null when the reader has not scrolled it yet. */
export function readChatScroll(id: string): ChatScrollPosition | null {
  if (id === '') return null
  const saved = readMap()[id]
  if (!saved || typeof saved !== 'object') return null
  if (typeof saved.atBottom !== 'boolean' || typeof saved.scrollTop !== 'number' || !Number.isFinite(saved.scrollTop)) {
    return null
  }
  return { atBottom: saved.atBottom, scrollTop: Math.max(0, saved.scrollTop) }
}

/** Save a thread's position; a missing thread id is ignored. */
export function saveChatScroll(id: string, position: ChatScrollPosition): void {
  if (id === '') return
  const map = readMap()
  map[id] = { atBottom: position.atBottom, scrollTop: Math.max(0, position.scrollTop) }
  writeMap(map)
}
