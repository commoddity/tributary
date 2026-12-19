import { computed, ref } from 'vue'

import { APIError, addFavourite, listFavourites, removeFavourite } from '@/lib/api'

const ids = ref<Set<number>>(new Set())
const busy = ref(false)
const error = ref('')
/** The document whose removal is waiting for confirmation, shared by every star. */
const pendingRemove = ref<{ id: number; title: string } | null>(null)

let loaded = false

async function refresh() {
  try {
    const page = await listFavourites(1, 64)
    ids.value = new Set(page.documents.map((doc) => doc.id))
    loaded = true
  } catch {
    // A failed read leaves the save control unfavourited; the user can still save.
  }
}

function isFavourite(id: number | null | undefined): boolean {
  return id != null && ids.value.has(id)
}

async function toggle(id: number | null | undefined, title = '') {
  if (id == null || busy.value) return
  if (ids.value.has(id)) {
    pendingRemove.value = { id, title }
    return
  }
  busy.value = true
  error.value = ''
  try {
    await addFavourite(id)
    ids.value.add(id)
    ids.value = new Set(ids.value)
  } catch (err) {
    error.value = err instanceof APIError ? err.message : 'Could not update favourites.'
  } finally {
    busy.value = false
  }
}

async function confirmRemove() {
  const pending = pendingRemove.value
  pendingRemove.value = null
  if (pending == null || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await removeFavourite(pending.id)
    ids.value.delete(pending.id)
    ids.value = new Set(ids.value)
  } catch (err) {
    error.value = err instanceof APIError ? err.message : 'Could not update favourites.'
  } finally {
    busy.value = false
  }
}

function cancelRemove() {
  pendingRemove.value = null
}

/** Drop an id locally after another component already removed it server-side. */
function forget(id: number) {
  ids.value.delete(id)
  ids.value = new Set(ids.value)
}

/** Shared favourites store: every star button reads the same reactive set. */
export function useFavourites(documentId?: () => number | null) {
  if (documentId && !loaded) {
    void refresh()
  }
  const isCurrentFavourite = computed(() =>
    documentId ? isFavourite(documentId()) : false,
  )
  return {
    ids,
    busy,
    error,
    isFavourite,
    isCurrentFavourite,
    toggle,
    refresh,
    forget,
    pendingRemove,
    confirmRemove,
    cancelRemove,
  }
}
