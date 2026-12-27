<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import ConfirmDialog from '@/components/ConfirmDialog.vue'
import DocumentCard from '@/components/DocumentCard.vue'
import DocumentSortSelect from '@/components/DocumentSortSelect.vue'
import { APIError, listFavourites, type BrowseDocument, type BrowseSort } from '@/lib/api'
import { useFavourites } from '@/composables/useFavourites'
import { kindLabel } from '@/lib/kind-label'

const props = withDefaults(
  defineProps<{
    addTarget?: 'setup' | 'plan' | 'continue' | ''
    addedTitles?: string[]
    excludedTitles?: string[]
  }>(),
  { addTarget: '', addedTitles: () => [], excludedTitles: () => [] },
)

const emit = defineEmits<{
  openDocument: [document: BrowseDocument]
  removed: [documentId: number]
  addWork: [title: string, kind?: string]
  excludeWork: [title: string]
  removeWork: [title: string]
}>()

function isAdded(title: string): boolean {
  const key = title.trim().toLowerCase()
  return (props.addedTitles ?? []).some((t) => t.trim().toLowerCase() === key)
}

function isExcluded(title: string): boolean {
  const key = title.trim().toLowerCase()
  return (props.excludedTitles ?? []).some((t) => t.trim().toLowerCase() === key)
}

const { ids, toggle, refresh, busy: favouriteBusy } = useFavourites()

void refresh()

const documents = ref<BrowseDocument[]>([])
const total = ref(0)
const page = ref(0)
const loading = ref(false)
const replacing = ref(false)
const error = ref('')
const sort = ref<BrowseSort>('date_desc')
const sentinel = ref<HTMLElement | null>(null)

let requestId = 0
let observer: IntersectionObserver | null = null

const hasMore = computed(() => documents.value.length < total.value)

const pendingFocusRemoval = ref('')
function askRemoveFocus(doc: BrowseDocument) {
  pendingFocusRemoval.value = doc.title
}
function confirmRemoveFocus() {
  const title = pendingFocusRemoval.value
  pendingFocusRemoval.value = ''
  if (title !== '') emit('removeWork', title)
}
function onRemoveFocusDialogOpen(open: boolean) {
  if (!open) pendingFocusRemoval.value = ''
}

/** addedDocs are the favourite documents already staged as focus works. */
const addedDocs = computed(() => documents.value.filter((doc) => isAdded(doc.title)))
/** offPageAdded are staged focus titles whose documents are not in favourites. */
const offPageAdded = computed(() =>
  (props.addedTitles ?? [])
    .filter((title) => title.trim() !== '')
    .filter((title) => !documents.value.some((doc) => doc.title.trim().toLowerCase() === title.trim().toLowerCase())),
)
/** restDocs are the favourite documents not yet staged. */
const restDocs = computed(() => documents.value.filter((doc) => !isAdded(doc.title)))

const KIND_ORDER = ['book', 'article']

function kindRank(kind: string | undefined): number {
  const at = KIND_ORDER.indexOf((kind ?? '').trim().toLowerCase())
  return at >= 0 ? at : KIND_ORDER.length
}

/** restGroups lists the favourites by kind, books before articles, then the rest. */
const restGroups = computed(() => {
  const groups = new Map<string, BrowseDocument[]>()
  for (const doc of restDocs.value) {
    const kind = (doc.kind ?? '').trim().toLowerCase()
    const key = kind === '' ? 'other' : kind
    const bucket = groups.get(key)
    if (bucket) {
      bucket.push(doc)
    } else {
      groups.set(key, [doc])
    }
  }
  return [...groups.entries()]
    .map(([kind, docs]) => ({
      kind,
      label: kind === 'other' ? 'Other' : kindLabel(kind),
      docs,
    }))
    .sort((a, b) => kindRank(a.kind) - kindRank(b.kind))
})

const countLabel = computed(() => {
  const n = total.value ?? 0
  return `${n.toLocaleString()} ${n === 1 ? 'favourite' : 'favourites'}`
})

async function load(reset: boolean) {
  const current = ++requestId
  if (reset) {
    page.value = 0
    replacing.value = true
  }
  if (loading.value && !reset) return
  loading.value = true
  error.value = ''
  const next = page.value + 1
  try {
    const got = await listFavourites(next, 32, sort.value)
    if (current !== requestId) return
    const incoming = Array.isArray(got.documents) ? got.documents : []
    if (reset) {
      documents.value = incoming
    } else {
      const seen = new Set(documents.value.map((doc) => doc.id))
      const fresh = incoming.filter((doc) => !seen.has(doc.id))
      documents.value = [...documents.value, ...fresh]
    }
    total.value = got.total
    page.value = next
  } catch (err) {
    if (current !== requestId) return
    error.value = err instanceof APIError ? err.message : 'Could not load your favourites.'
  } finally {
    if (current === requestId) {
      loading.value = false
      replacing.value = false
    }
  }
}

function askRemove(doc: BrowseDocument) {
  if (favouriteBusy.value) return
  void toggle(doc.id, doc.title)
}

/** Keep the visible list in step with the shared favourites set. */
watch(ids, (next) => {
  const before = documents.value.length
  documents.value = documents.value.filter((doc) => next.has(doc.id))
  if (documents.value.length !== before) {
    total.value = Math.max(0, total.value - (before - documents.value.length))
  }
})

watch(sort, () => {
  void load(true)
})

function open(doc: BrowseDocument) {
  emit('openDocument', doc)
}

watch(sentinel, (el) => {
  observer?.disconnect()
  if (!el || typeof IntersectionObserver === 'undefined') return
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting) && hasMore.value && !loading.value) {
        void load(false)
      }
    },
    { rootMargin: '200px' },
  )
  observer.observe(el)
})

void load(true)

onBeforeUnmount(() => {
  observer?.disconnect()
})
</script>

<template>
  <div class="flex min-h-0 min-w-0 max-w-full flex-1 flex-col overflow-x-hidden" data-testid="favourites-panel">
    <div
      class="bg-background sticky top-0 z-10 flex shrink-0 flex-col gap-2 border-b px-4 pt-3 pb-2 shadow-[0_4px_8px_-6px_rgba(0,0,0,0.35)]"
      data-testid="favourites-filters"
    >
      <div class="flex items-center justify-between gap-2">
        <p class="text-muted-foreground text-xs" data-testid="favourites-count">{{ countLabel }}</p>
        <DocumentSortSelect v-model="sort" />
      </div>
      <div
        v-if="addTarget !== ''"
        class="rounded-md border px-2.5 py-2 text-[0.7rem] leading-snug"
        :class="
          addTarget === 'setup'
            ? 'border-blue-300/70 bg-blue-50/60 text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/40 dark:text-blue-200'
            : 'border-emerald-300/70 bg-emerald-50/60 text-emerald-800 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-200'
        "
        data-testid="favourites-add-mode-banner"
      >
        <template v-if="addTarget === 'setup'">
          <span class="font-medium">Including specific sources mode is on.</span>
          Use the <span class="font-semibold">+ Include</span> button on a card to stage sources
          for research setup; staged sources turn blue and appear immediately.
        </template>
        <template v-else>
          <span class="font-medium">Add to focus mode is on.</span>
          Use the <span class="font-semibold">+ Focus</span> button on a card to stage works for
          the active plan, follow-up, or setup; staged works turn green and appear immediately.
        </template>
      </div>
    </div>

    <div class="min-h-0 min-w-0 max-w-full flex-1 overflow-x-hidden overflow-y-auto px-4 py-3" data-testid="favourites-scroll">
      <p v-if="error" role="alert" class="text-xs text-red-600">{{ error }}</p>

      <div class="flex flex-col gap-3" data-testid="favourites-list">
        <section
          v-if="addedDocs.length > 0 || offPageAdded.length > 0"
          class="flex flex-col gap-1.5"
          data-testid="favourites-added-focus-section"
        >
          <span class="text-muted-foreground text-[0.65rem] font-medium tracking-[0.1em] uppercase">
            {{ addTarget === 'setup' ? 'Including specific sources' : 'Focus works added' }}
          </span>
          <div class="flex flex-col gap-1.5" data-testid="favourites-added-focus-list">
            <DocumentCard
              v-for="doc in addedDocs"
              :key="'added-' + doc.id"
              :document="doc"
              removable
              :can-add="addTarget !== ''"
              :added="true"
              :excluded="isExcluded(doc.title)"
              :include-mode="addTarget === 'setup'"
              :hide-exclude="addTarget === 'setup'"
              can-remove-focus
              @open="open"
              @remove="askRemove"
              @add="(d) => emit('addWork', d.title, d.kind)"
              @exclude="(d) => emit('excludeWork', d.title)"
              @remove-focus="askRemoveFocus"
            />
            <div
              v-for="title in offPageAdded"
              :key="'offpage-' + title"
              class="border-border bg-card relative flex items-center justify-between gap-2 rounded-lg border py-2 pr-3 pl-11"
              data-testid="favourites-added-focus-offpage"
            >
              <span
                aria-hidden="true"
                class="absolute top-0 bottom-0 left-0 flex w-9 items-center justify-center rounded-l-lg border-r text-[0.8rem]"
                :class="
                  addTarget === 'setup'
                    ? 'border-blue-200/70 bg-blue-50/60 text-blue-700/80 dark:border-blue-900/40 dark:bg-blue-950/40 dark:text-blue-300/80'
                    : 'border-emerald-200/70 bg-emerald-50/60 text-emerald-700/80 dark:border-emerald-900/40 dark:bg-emerald-950/40 dark:text-emerald-300/80'
                "
              >
                ✓
              </span>
              <span class="min-w-0 flex-1">
                <span class="block truncate text-sm font-medium">{{ title }}</span>
                <span class="text-muted-foreground text-xs">Not in your favourites</span>
              </span>
              <button
                type="button"
                class="text-muted-foreground hover:text-destructive inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[0.7rem] leading-none transition-colors"
                :title="`Remove ${title} from focus works`"
                :aria-label="`Remove ${title} from focus works`"
                data-testid="favourites-added-focus-remove"
                @click="emit('removeWork', title)"
              >
                Remove
              </button>
            </div>
          </div>
        </section>
        <div class="flex flex-col gap-1.5" data-testid="favourites-results-list">
          <section
            v-for="group in restGroups"
            :key="group.kind"
            class="flex flex-col gap-1.5"
            :data-kind="group.kind"
            data-testid="favourites-kind-group"
          >
            <span
              class="text-muted-foreground text-[0.65rem] font-medium tracking-[0.1em] uppercase"
              data-testid="favourites-kind-heading"
            >
              {{ group.label }}
            </span>
            <DocumentCard
              v-for="doc in group.docs"
              :key="doc.id"
              :document="doc"
              removable
              :can-add="addTarget !== ''"
              :added="false"
              :excluded="isExcluded(doc.title)"
              :include-mode="addTarget === 'setup'"
              :hide-exclude="addTarget === 'setup'"
              @open="open"
              @remove="askRemove"
              @add="(d) => emit('addWork', d.title, d.kind)"
              @exclude="(d) => emit('excludeWork', d.title)"
            />
          </section>
        </div>
      </div>

      <p
        v-if="!loading && documents.length === 0 && !error"
        class="text-muted-foreground py-6 text-center text-xs"
        data-testid="favourites-empty"
      >
        No favourites yet. Save a document from the Read tab.
      </p>

      <div ref="sentinel" aria-hidden="true" class="h-1" data-testid="favourites-sentinel" />
      <p
        v-if="loading && !replacing"
        class="text-muted-foreground text-center text-xs"
        data-testid="favourites-loading"
      >
        Loading…
      </p>
    </div>
    <ConfirmDialog
      :open="pendingFocusRemoval !== ''"
      title="Remove this work from the plan?"
      :description="`${pendingFocusRemoval} will be removed from the focus works for this research.`"
      confirm-label="Remove work"
      cancel-label="Keep work"
      destructive
      testid="sidebar-focus-remove-confirm"
      @update:open="onRemoveFocusDialogOpen"
      @confirm="confirmRemoveFocus"
    />
  </div>
</template>
