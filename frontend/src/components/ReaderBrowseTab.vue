<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { SearchIcon } from '@lucide/vue'

import ConfirmDialog from '@/components/ConfirmDialog.vue'
import DocumentCard from '@/components/DocumentCard.vue'
import DocumentSortSelect from '@/components/DocumentSortSelect.vue'
import FavouriteRemovePrompt from '@/components/FavouriteRemovePrompt.vue'
import Loader from '@/components/ai-elements/loader/Loader.vue'
import { restoreBrowseState, useBrowseState, type BrowseKind } from '@/composables/useBrowseState'
import { APIError, listDocuments, type BrowseDocument } from '@/lib/api'
import { kindPillActiveClass } from '@/lib/kind-label'

const props = withDefaults(
  defineProps<{
    addTarget?: 'setup' | 'plan' | 'continue' | ''
    addedTitles?: string[]
    excludedTitles?: string[]
    /** relevanceQuery is the context-derived query that seeds relevance search. */
    relevanceQuery?: string
  }>(),
  { addTarget: '', addedTitles: () => [], excludedTitles: () => [], relevanceQuery: '' },
)

const emit = defineEmits<{
  openDocument: [document: BrowseDocument]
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

type KindFilter = BrowseKind

const kindOptions: { key: KindFilter; label: string; activeClass: string }[] = [
  { key: '', label: 'All', activeClass: 'bg-foreground text-background border-foreground' },
  {
    key: 'article',
    label: 'Articles',
    activeClass: kindPillActiveClass('article'),
  },
  {
    key: 'book',
    label: 'Books',
    activeClass: kindPillActiveClass('book'),
  },
]

restoreBrowseState()
const state = useBrowseState()
const browseKind = state.kind
const browseQuery = state.query
const sort = state.sort
const documents = state.documents
const total = state.total
const page = state.page
const relevanceActive = state.relevanceActive
const userClearedRelevance = state.userClearedRelevance
const userEditedQuery = state.userEditedQuery
const resolvedFocus = state.resolvedFocus
const loading = ref(false)
const replacing = ref(false)
const error = ref('')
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

/** visibleAddedDocs are resolved focus-work cards, so staged works keep full metadata. */
const resolvedAddedDocs = computed<BrowseDocument[]>(() => {
  const out: BrowseDocument[] = []
  const seen = new Set<number>()
  for (const title of props.addedTitles ?? []) {
    const key = title.trim().toLowerCase()
    const doc = resolvedFocus.value[key]
    if (doc && !seen.has(doc.id)) {
      seen.add(doc.id)
      out.push(doc)
    }
  }
  return out
})
/** addedDocs are the visible documents already staged as focus works. */
const addedDocs = computed(() => {
  const out = [...resolvedAddedDocs.value]
  const seen = new Set(out.map((doc) => doc.id))
  for (const doc of documents.value) {
    if (isAdded(doc.title) && !seen.has(doc.id)) {
      seen.add(doc.id)
      out.push(doc)
    }
  }
  return out
})
/** offPageAdded are staged focus titles with no corpus document to resolve. */
const offPageAdded = computed(() =>
  (props.addedTitles ?? []).filter(
    (title) =>
      title.trim() !== '' &&
      !addedDocs.value.some((doc) => doc.title.trim().toLowerCase() === title.trim().toLowerCase()),
  ),
)
/** restDocs are the visible documents not yet staged. */
const restDocs = computed(() => documents.value.filter((doc) => !isAdded(doc.title)))

const countLabel = computed(() => {
  const n = total.value ?? 0
  const formatted = n.toLocaleString()
  if (browseKind.value === 'article') {
    return `${formatted} ${n === 1 ? 'article' : 'articles'}`
  }
  if (browseKind.value === 'book') {
    return `${formatted} ${n === 1 ? 'book' : 'books'}`
  }
  return `${formatted} ${n === 1 ? 'item' : 'items'}`
})

async function loadPage(reset: boolean) {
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
    const got = await listDocuments({
      q: browseQuery.value,
      kind: browseKind.value || undefined,
      sort: sort.value,
      page: next,
      limit: 32,
      resolve: reset ? (props.addedTitles ?? []) : undefined,
    })
    if (current !== requestId) return
    const incoming = Array.isArray(got.documents) ? got.documents : []
    if (reset) {
      documents.value = incoming
      if (Array.isArray(got.resolved)) {
        const nextResolved: Record<string, BrowseDocument> = {}
        for (const doc of got.resolved) {
          nextResolved[doc.title.trim().toLowerCase()] = doc
        }
        resolvedFocus.value = nextResolved
      }
    } else {
      const seen = new Set(documents.value.map((doc) => doc.id))
      const fresh = incoming.filter((doc) => !seen.has(doc.id))
      documents.value = [...documents.value, ...fresh]
    }
    total.value = got.total
    page.value = next
  } catch (err) {
    if (current !== requestId) return
    error.value = err instanceof APIError ? err.message : 'Could not load the corpus.'
  } finally {
    if (current === requestId) {
      loading.value = false
      replacing.value = false
    }
  }
}

function runSearch() {
  void loadPage(true)
}

function setKind(kind: KindFilter) {
  if (browseKind.value === kind) return
  browseKind.value = kind
  void loadPage(true)
}

watch(sort, () => {
  void loadPage(true)
})

/** relevanceReady is whether the context relevance query is available to seed the panel. */
const relevanceReady = computed(() => (props.relevanceQuery ?? '').trim() !== '')

function applyContextRelevance() {
  const seed = (props.relevanceQuery ?? '').trim()
  if (seed === '') return
  userClearedRelevance.value = false
  userEditedQuery.value = false
  relevanceActive.value = true
  browseQuery.value = seed
  sort.value = 'relevance'
  void loadPage(true)
}

// Seed the panel with context relevance when one exists and the reader has not
// typed a query or explicitly cleared the relevance view.
watch(
  () => props.relevanceQuery,
  (seed) => {
    const clean = (seed ?? '').trim()
    if (clean === '') return
    if (userClearedRelevance.value || userEditedQuery.value) return
    if (browseQuery.value === clean && sort.value === 'relevance') return
    applyContextRelevance()
  },
  { immediate: true },
)

/** clearRelevance removes the context query and returns to the full corpus, newest first. */
function clearRelevance() {
  userClearedRelevance.value = true
  userEditedQuery.value = false
  relevanceActive.value = false
  browseQuery.value = ''
  sort.value = 'date_desc'
  void loadPage(true)
}

function reapplyRelevance() {
  if (!relevanceReady.value) return
  applyContextRelevance()
}

function onRunSearch() {
  userEditedQuery.value = true
  if (browseQuery.value.trim() === '') {
    userClearedRelevance.value = true
    relevanceActive.value = false
    sort.value = 'date_desc'
  }
  runSearch()
}

// Watch added titles so their metadata resolves when the list changes.
watch(
  () => (props.addedTitles ?? []).join('|'),
  () => {
    if (documents.value.length > 0) void loadPage(true)
  },
)

function open(doc: BrowseDocument) {
  emit('openDocument', doc)
}

watch(sentinel, (el) => {
  observer?.disconnect()
  if (!el || typeof IntersectionObserver === 'undefined') return
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting) && hasMore.value && !loading.value) {
        void loadPage(false)
      }
    },
    { rootMargin: '200px' },
  )
  observer.observe(el)
})

// Reuse the stored results when returning to the tab instead of refetching.
if (documents.value.length === 0) {
  if (relevanceReady.value && !userClearedRelevance.value && !userEditedQuery.value) {
    applyContextRelevance()
  } else {
    void loadPage(true)
  }
}

onBeforeUnmount(() => {
  observer?.disconnect()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col" data-testid="browse-panel">
    <!-- Sticky filter header: only the card list scrolls beneath it. -->
    <div
      class="bg-background sticky top-0 z-10 flex shrink-0 flex-col gap-2 border-b px-4 pt-3 pb-2 shadow-[0_4px_8px_-6px_rgba(0,0,0,0.35)]"
      data-testid="browse-filters"
    >
      <div class="flex items-center gap-1.5">
        <div class="relative flex-1">
          <SearchIcon
            aria-hidden="true"
            class="text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2"
          />
          <input
            v-model="browseQuery"
            type="search"
            class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent py-1.5 pr-2 pl-8 text-xs"
            placeholder="Search the corpus…"
            aria-label="Search the corpus"
            data-testid="browse-search-input"
            @keydown.enter.prevent="runSearch"
          />
        </div>
        <button
          type="button"
          class="hover:bg-muted rounded-md border px-2.5 py-1.5 text-xs font-medium disabled:opacity-40"
          :disabled="loading"
          data-testid="browse-search-button"
          @click="onRunSearch"
        >
          Search
        </button>
      </div>

      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-1" data-testid="browse-kind-filter">
          <button
            v-for="option in kindOptions"
            :key="option.key"
            type="button"
            class="rounded-full border px-2 py-0.5 text-[0.7rem] transition-colors"
            :class="
              browseKind === option.key
                ? option.activeClass
                : 'bg-muted border-border hover:bg-muted/70'
            "
            :aria-pressed="browseKind === option.key"
            :data-testid="`browse-kind-${option.key || 'all'}`"
            @click="setKind(option.key)"
          >
            {{ option.label }}
          </button>
        </div>
        <DocumentSortSelect v-model="sort" />
      </div>

      <p class="text-muted-foreground text-xs" data-testid="browse-count">{{ countLabel }}</p>
      <p
        v-if="addTarget !== ''"
        class="text-muted-foreground text-[0.7rem] leading-snug"
        data-testid="browse-add-hint"
      >
        <template v-if="addTarget === 'setup'">
          Search results here are examples of what could be searched. Use the
          <span class="font-semibold">+ Include</span> button on a card to include a source for
          research setup.
        </template>
        <template v-else>
          Search results here are examples of what could be searched. Use the
          <span class="font-semibold">+ Focus</span> button on a card to add it to the
          current context.
        </template>
      </p>
      <div
        v-if="relevanceActive && relevanceReady"
        class="flex items-center justify-between gap-2 rounded-md border border-sky-300/70 bg-sky-50/60 px-2.5 py-1.5 text-[0.7rem] leading-snug text-sky-900 dark:border-sky-800/60 dark:bg-sky-950/40 dark:text-sky-100"
        data-testid="browse-relevance-banner"
      >
        <span>Showing results relevant to your research question.</span>
        <button
          type="button"
          class="hover:bg-sky-200/60 shrink-0 rounded border border-sky-400/60 px-1.5 py-0.5 text-[0.68rem] leading-none transition-colors"
          data-testid="browse-clear-relevance"
          @click="clearRelevance"
        >
          Browse all
        </button>
      </div>
      <button
        v-if="!relevanceActive && relevanceReady && userClearedRelevance"
        type="button"
        class="hover:bg-muted self-start rounded-md border px-2 py-1 text-[0.7rem] font-medium"
        data-testid="browse-reapply-relevance"
        @click="reapplyRelevance"
      >
        Show results relevant to your question
      </button>
      <div
        v-if="addTarget !== ''"
        class="rounded-md border px-2.5 py-2 text-[0.7rem] leading-snug"
        :class="
          addTarget === 'setup'
            ? 'border-blue-300/70 bg-blue-50/60 text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/40 dark:text-blue-200'
            : 'border-emerald-300/70 bg-emerald-50/60 text-emerald-800 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-200'
        "
        data-testid="browse-add-mode-banner"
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
      <FavouriteRemovePrompt />
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto px-4 py-3" data-testid="browse-scroll">
      <p v-if="error" role="alert" class="text-xs text-red-600">{{ error }}</p>

      <div class="flex flex-col gap-3" data-testid="browse-list">
        <section
          v-if="addedDocs.length > 0 || offPageAdded.length > 0"
          class="flex flex-col gap-1.5"
          data-testid="browse-added-focus-section"
        >
          <span class="text-muted-foreground text-[0.65rem] font-medium tracking-[0.1em] uppercase">
            {{ addTarget === 'setup' ? 'Including specific sources' : 'Focus works added' }}
          </span>
          <div class="flex flex-col gap-1.5" data-testid="browse-added-focus-list">
            <DocumentCard
              v-for="doc in addedDocs"
              :key="'added-' + doc.id"
              :document="doc"
              :can-add="addTarget !== ''"
              :added="true"
              :excluded="isExcluded(doc.title)"
              :include-mode="addTarget === 'setup'"
              :hide-exclude="addTarget === 'setup'"
              can-remove-focus
              @open="open"
              @add="(d) => emit('addWork', d.title, d.kind)"
              @exclude="(d) => emit('excludeWork', d.title)"
              @remove-focus="askRemoveFocus"
            />
            <div
              v-for="title in offPageAdded"
              :key="'offpage-' + title"
              class="border-border bg-card relative flex items-center justify-between gap-2 rounded-lg border py-2 pr-3 pl-11"
              data-testid="browse-added-focus-offpage"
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
                <span class="text-muted-foreground text-xs">Not in the corpus</span>
              </span>
              <button
                type="button"
                class="text-muted-foreground hover:text-destructive inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[0.7rem] leading-none transition-colors"
                :title="`Remove ${title} from focus works`"
                :aria-label="`Remove ${title} from focus works`"
                data-testid="browse-added-focus-remove"
                @click="emit('removeWork', title)"
              >
                Remove
              </button>
            </div>
          </div>
        </section>
        <div class="flex flex-col gap-1.5" data-testid="browse-results-list">
          <span
            v-if="addedDocs.length > 0 || offPageAdded.length > 0"
            class="text-muted-foreground text-[0.65rem] font-medium tracking-[0.1em] uppercase"
          >
            Search results
          </span>
          <DocumentCard
            v-for="doc in restDocs"
            :key="doc.id"
            :document="doc"
            :can-add="addTarget !== ''"
            :added="false"
            :excluded="isExcluded(doc.title)"
            :include-mode="addTarget === 'setup'"
            :hide-exclude="addTarget === 'setup'"
            @open="open"
            @add="(d) => emit('addWork', d.title, d.kind)"
            @exclude="(d) => emit('excludeWork', d.title)"
          />
        </div>
      </div>

      <div v-if="loading && documents.length === 0" class="flex flex-col items-center gap-2 py-6" data-testid="browse-loading-initial">
        <Loader :size="18" class="text-muted-foreground" />
        <p class="text-muted-foreground text-xs">Searching the corpus…</p>
      </div>
      <p
        v-if="!loading && documents.length === 0 && !error"
        class="text-muted-foreground py-6 text-center text-xs"
        data-testid="browse-empty"
      >
        No documents match your search.
      </p>

      <div ref="sentinel" aria-hidden="true" class="h-1" data-testid="browse-sentinel" />
      <p
        v-if="loading && !replacing"
        class="text-muted-foreground text-center text-xs"
        data-testid="browse-loading"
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
