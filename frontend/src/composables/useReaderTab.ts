import { ref } from 'vue'

export type ReaderTab = 'read' | 'browse' | 'favourites'

export const READER_TAB_STORAGE_KEY = 'tributary.reader.tab'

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
export function initialReaderTab(): ReaderTab {
  return readTab() ?? READER_DEFAULT_TAB
}

/** Persist an explicit tab selection so the next visit opens on it. */
export function saveReaderTab(tab: ReaderTab): void {
  writeTab(tab)
}

/** Reactive shared tab state for a panel instance. */
export function useReaderTab() {
  const activeTab = ref<ReaderTab>(initialReaderTab())

  function selectTab(tab: ReaderTab) {
    activeTab.value = tab
    saveReaderTab(tab)
  }

  return { activeTab, selectTab }
}
