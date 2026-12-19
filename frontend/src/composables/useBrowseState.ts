import { ref } from 'vue'

import type { BrowseDocument, BrowseSort } from '@/lib/api'

export type BrowseKind = '' | 'article' | 'book'

const kind = ref<BrowseKind>('')
const query = ref('')
const sort = ref<BrowseSort>('date_desc')
const documents = ref<BrowseDocument[]>([])
const total = ref(0)
const page = ref(0)
const scrolled = ref(0)

/** Search/browse state kept across tab switches so results survive leaving the tab. */
export function useBrowseState() {
  return { kind, query, sort, documents, total, page, scrolled }
}
