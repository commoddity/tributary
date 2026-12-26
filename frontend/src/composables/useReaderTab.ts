import { ref, watch } from 'vue'

export type ReaderTab = 'read' | 'browse' | 'favourites'

export const READER_TAB_STORAGE_KEY = 'tributary.reader.tab'
export const READER_DOCUMENT_STORAGE_KEY = 'tributary.reader.document'

/** First-open tab when the reader has no saved preference. */
export const READER_DEFAULT_TAB: ReaderTab = 'browse'

function readTab(): ReaderTab | null {
  try {
    const raw = localStorage.getItem(READER_TAB_STORAGE_KEY)
    if (raw === 'read' || raw === 'browse' || raw === 'favourites') {
      return raw
    }
  } catch {
    // Storage can be unavailable (private mode, quota, test stubs).
  }
  return null
}

function writeTab(tab: ReaderTab): void {
  try {
    localStorage.setItem(READER_TAB_STORAGE_KEY, tab)
  } catch {
    // Storage can be unavailable; the selection still holds for this visit.
  }
}

/** Saved tab preference, or the first-open default. */
export function initialReaderTab(documentOpen = true): ReaderTab {
  const saved = readTab()
  if (saved) {
    return documentOpen || saved !== 'read' ? saved : 'browse'
  }
  return documentOpen ? 'read' : READER_DEFAULT_TAB
}

/** Shared tab-switch request, so ChatView can open the panel on Search/Browse. */
export const readerTabRequest = ref<{ tab: ReaderTab; seq: number }>({ tab: 'browse', seq: 0 })

/** Persist an explicit tab selection so the next visit opens on it. */
export function saveReaderTab(tab: ReaderTab): void {
  writeTab(tab)
}

/** Open the reader on a specific tab from outside the panel. */
export function setReaderTab(tab: ReaderTab): void {
  writeTab(tab)
  readerTabRequest.value = { tab, seq: readerTabRequest.value.seq + 1 }
}

/** Shared full-screen request, so a citation popover can open the reader large. */
export const readerFullscreenRequest = ref(0)

/** Ask the reader panel to open its full-screen view. */
export function requestReaderFullscreen(): void {
  readerFullscreenRequest.value += 1
}

/** Reactive shared tab state for a panel instance. */
export function useReaderTab(documentOpen = true) {
  const activeTab = ref<ReaderTab>(initialReaderTab(documentOpen))

  watch(readerTabRequest, (request) => {
    activeTab.value = request.tab
  })

  function selectTab(tab: ReaderTab) {
    activeTab.value = tab
    saveReaderTab(tab)
  }

  return { activeTab, selectTab }
}

/** Persisted document href for the reader, so a reload reopens it. */
export function readSavedReaderHref(): string | null {
  try {
    const raw = localStorage.getItem(READER_DOCUMENT_STORAGE_KEY)
    return raw && raw.startsWith('/read/') ? raw : null
  } catch {
    return null
  }
}

/** Persist the open article/book href; null clears it. */
export function saveReaderHref(href: string | null): void {
  try {
    if (href === null) {
      localStorage.removeItem(READER_DOCUMENT_STORAGE_KEY)
      return
    }
    localStorage.setItem(READER_DOCUMENT_STORAGE_KEY, href)
  } catch {
    // Storage can be unavailable; the selection still holds for this visit.
  }
}
