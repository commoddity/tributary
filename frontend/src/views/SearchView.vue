<script setup lang="ts">
import { onMounted, ref } from 'vue'

import ChatFilters from '@/components/ChatFilters.vue'
import ReaderPanel from '@/components/ReaderPanelTabs.vue'
import { useSourcePane } from '@/composables/useSourcePane'
import {
  APIError,
  listFacets,
  postSearch,
  type FacetsResponse,
  type SearchHit,
} from '@/lib/api'
import { sourceHref } from '@/lib/reader-url'
import { hitToCitation } from '@/lib/search-hit'

const { location, open, close } = useSourcePane()

const facetKinds = ref<FacetsResponse['kinds']>([])
const facetSources = ref<FacetsResponse['sources']>([])
const selectedKinds = ref<string[]>([])
const selectedSources = ref<string[]>([])
const filtersError = ref('')
const query = ref('')
const status = ref<'idle' | 'loading' | 'error' | 'done'>('idle')
const searchAlert = ref('')
const results = ref<SearchHit[]>([])

onMounted(() => {
  void loadFacets()
})

async function loadFacets() {
  try {
    const facets = await listFacets()
    facetKinds.value = facets.kinds
    facetSources.value = facets.sources
    filtersError.value = ''
  } catch {
    filtersError.value = 'Could not load filters'
  }
}

function toggleValue(list: string[], value: string) {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
}

function toggleKind(kind: string) {
  selectedKinds.value = toggleValue(selectedKinds.value, kind)
}

function toggleSource(id: string) {
  selectedSources.value = toggleValue(selectedSources.value, id)
}

function openBrowsedDocument(doc: { id: number }) {
  open(`/read/${doc.id}`)
}

function onSubmit() {
  void runSearch()
}

async function runSearch() {
  const q = query.value.trim()
  if (q === '') {
    status.value = 'error'
    searchAlert.value = 'Enter a query.'
    return
  }
  status.value = 'loading'
  searchAlert.value = ''
  results.value = []
  try {
    const response = await postSearch({
      q,
      kinds: selectedKinds.value,
      sources: selectedSources.value,
    })
    results.value = response.results
    status.value = 'done'
  } catch (err) {
    status.value = 'error'
    searchAlert.value = err instanceof APIError ? err.message : 'Search failed'
  }
}

function openHit(hit: SearchHit) {
  const href = sourceHref(hitToCitation(hit))
  if (href !== null) {
    open(href)
  }
}
</script>

<template>
  <div class="flex min-h-0 flex-1">
    <main class="flex min-w-0 flex-1 flex-col gap-3 p-3">
      <form @submit.prevent="onSubmit">
        <label for="search-query">Query</label>
        <input id="search-query" v-model="query">
        <button type="submit">
          Search
        </button>
      </form>
      <p v-if="filtersError" role="alert">
        {{ filtersError }}
      </p>
      <ChatFilters
        v-else
        :kinds="facetKinds"
        :sources="facetSources"
        :selected-kinds="selectedKinds"
        :selected-sources="selectedSources"
        @toggle-kind="toggleKind"
        @toggle-source="toggleSource"
      />
      <p v-if="status === 'loading'">
        Searching
      </p>
      <p v-if="searchAlert" role="alert">
        {{ searchAlert }}
      </p>
      <p v-if="status === 'done' && results.length === 0">
        No results.
      </p>
      <button
        v-for="hit in results"
        :key="hit.chunk_id"
        type="button"
        @click="openHit(hit)"
      >
        {{ hit.title }}
        {{ hit.kind }}
        {{ hit.source }}
        {{ hit.snippet }}
      </button>
    </main>
    <aside
      v-if="location"
      aria-label="Source"
      class="fixed inset-0 z-40 flex min-h-0 flex-col bg-background lg:static lg:inset-auto lg:z-auto lg:w-96 lg:shrink-0 lg:border-l"
    >
      <div class="flex items-center justify-end border-b px-2 py-1">
        <button type="button" class="text-xs underline" @click="close()">Close</button>
      </div>
      <ReaderPanel
        :document-id="location.documentId"
        :chunk-id="location.chunkId"
        :section-path="location.sectionPath"
        :char-start="location.charStart"
        :char-end="location.charEnd"
        :start-ms="location.startMs"
        @open-document="openBrowsedDocument"
      />
    </aside>
  </div>
</template>
