<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { SearchIcon } from '@lucide/vue'

import DocumentCard from '@/components/DocumentCard.vue'
import DocumentSortSelect from '@/components/DocumentSortSelect.vue'
import FavouriteRemovePrompt from '@/components/FavouriteRemovePrompt.vue'
import { restoreBrowseState, useBrowseState, type BrowseKind } from '@/composables/useBrowseState'
import { APIError, listDocuments, type BrowseDocument } from '@/lib/api'
import { kindPillActiveClass } from '@/lib/kind-label'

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
  addWork: [title: string]
  excludeWork: [title: string]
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
const loading = ref(false)
const replacing = ref(false)
const error = ref('')
const sentinel = ref<HTMLElement | null>(null)

let requestId = 0
let observer: IntersectionObserver | null = null

const hasMore = computed(() => documents.value.length < total.value)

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
    })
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
  void loadPage(true)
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
          @click="runSearch"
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
        Search results here are examples of what could be searched. Use the
        <span class="font-semibold">ADD FOCUS</span> tab on the left of a card to add it to the
        current context.
      </p>
      <div
        v-if="addTarget !== ''"
        class="rounded-md border border-emerald-300/70 bg-emerald-50/60 px-2.5 py-2 text-[0.7rem] leading-snug text-emerald-800 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-200"
        data-testid="browse-add-mode-banner"
      >
        <span class="font-medium">Add to focus mode is on.</span>
        Green <span class="font-semibold">ADD FOCUS</span> tabs on the left of cards stage works for
        the active plan, follow-up, or setup; staged works turn green and appear immediately.
      </div>
      <FavouriteRemovePrompt />
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto px-4 py-3" data-testid="browse-scroll">
      <p v-if="error" role="alert" class="text-xs text-red-600">{{ error }}</p>

      <div class="flex flex-col gap-1.5" data-testid="browse-list">
        <DocumentCard
          v-for="doc in documents"
          :key="doc.id"
          :document="doc"
          :can-add="addTarget !== ''"
          :added="isAdded(doc.title)"
          :excluded="isExcluded(doc.title)"
          @open="open"
          @add="(d) => emit('addWork', d.title)"
          @exclude="(d) => emit('excludeWork', d.title)"
        />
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
  </div>
</template>
