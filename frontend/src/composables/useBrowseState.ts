import { ref, watch } from 'vue'

import type { BrowseDocument, BrowseSort } from '@/lib/api'

export type BrowseKind = '' | 'article' | 'book'

export const BROWSE_STATE_STORAGE_KEY = 'tributary.reader.browse'

function readKind(): BrowseKind {
  try {
    const raw = localStorage.getItem(`${BROWSE_STATE_STORAGE_KEY}.kind`)
    if (raw === '' || raw === 'article' || raw === 'book') {
      return raw
    }
  } catch {
    // Storage can be unavailable (private mode, quota, test stubs).
  }
  return ''
}

function readQuery(): string {
  try {
    return localStorage.getItem(`${BROWSE_STATE_STORAGE_KEY}.query`) ?? ''
  } catch {
    return ''
  }
}

function write(key: string, value: string): void {
  try {
    localStorage.setItem(`${BROWSE_STATE_STORAGE_KEY}.${key}`, value)
  } catch {
    // Storage can be unavailable; the selection still holds for this visit.
  }
}

const kind = ref<BrowseKind>(readKind())
const query = ref(readQuery())
const sort = ref<BrowseSort>('date_desc')
const documents = ref<BrowseDocument[]>([])
const total = ref(0)
const page = ref(0)
const scrolled = ref(0)

/** contextQuery is the relevance query derived from the active research context. */
const contextQuery = ref('')
/** relevanceActive is true while the browse panel is showing context relevance. */
const relevanceActive = ref(false)
/** userClearedRelevance records that the reader cleared the default relevance query. */
const userClearedRelevance = ref(false)
/** userEditedQuery records that the reader typed their own search query. */
const userEditedQuery = ref(false)
/** resolvedFocus maps focus-work titles to full corpus document cards. */
const resolvedFocus = ref<Record<string, BrowseDocument>>({})

watch(kind, (value) => write('kind', value))
watch(query, (value) => write('query', value))

/** Restore persisted filters into the shared refs; tests and reloads call this. */
export function restoreBrowseState(): void {
  kind.value = readKind()
  query.value = readQuery()
}

/** Search/browse state kept across tab switches so results survive leaving the tab. */
export function useBrowseState() {
  return {
    kind, query, sort, documents, total, page, scrolled,
    contextQuery, relevanceActive, userClearedRelevance, userEditedQuery, resolvedFocus,
  }
}
