<script setup lang="ts">
import { ref, watch } from 'vue'
import { BookOpenIcon, Maximize2Icon } from '@lucide/vue'

import ReaderPanel from '@/components/ReaderPanel.vue'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import ReaderBrowseTab from '@/components/ReaderBrowseTab.vue'
import ReaderFavouritesTab from '@/components/ReaderFavouritesTab.vue'
import FavouriteStar from '@/components/FavouriteStar.vue'
import { useFavourites } from '@/composables/useFavourites'
import { readerFullscreenRequest, useReaderTab, type ReaderTab } from '@/composables/useReaderTab'
import type { BrowseDocument } from '@/lib/api'

const props = defineProps<{
  documentId: number | null
  chunkId: number | null
  sectionPath: string[]
  charStart?: number
  charEnd?: number
  startMs?: number
  /** The claim the passage was quoted for, carried in the reader URL. */
  claim?: string
  navigation?: 'external' | 'local'
  /** addTarget names the active context the + button on cards adds a work to. */
  addTarget?: 'setup' | 'plan' | 'continue' | ''
  /** addedTitles are titles already staged in the active context, shown as added. */
  addedTitles?: string[]
  excludedTitles?: string[]
  /** relevanceQuery is the context-derived query that seeds the Browse tab. */
  relevanceQuery?: string
}>()

const emit = defineEmits<{
  navigate: [sectionPath: string[]]
  openDocument: [document: BrowseDocument]
  addWork: [title: string, kind?: string]
  excludeWork: [title: string]
  removeWork: [title: string]
}>()

const tabs: { key: ReaderTab; label: string }[] = [
  { key: 'read', label: 'Read' },
  { key: 'browse', label: 'Search / Browse' },
  { key: 'favourites', label: 'Favourites' },
]

const { activeTab, selectTab } = useReaderTab(props.documentId !== null)

const { busy, error, isCurrentFavourite, toggle, forget } = useFavourites(
  () => props.documentId,
)

/** A citation click with a passage loaded always lands on the Read tab. */
watch(
  () => props.documentId,
  (id, previous) => {
    if (previous === undefined) return
    if (id !== null && previous !== id) {
      selectTab('read')
    }
    if (id === null && activeTab.value === 'read') {
      selectTab('browse')
    }
  },
  { immediate: true },
)

function openDocument(doc: BrowseDocument) {
  emit('openDocument', doc)
  selectTab('read')
}

function onSelectTab(tab: ReaderTab) {
  if (tab === 'read' && props.documentId === null) return
  selectTab(tab)
}

function onRemoved(id: number) {
  forget(id)
}

function onToggleRead() {
  if (props.documentId === null || busy.value) return
  void toggle(props.documentId)
}

const fullscreenOpen = ref(false)
const fullscreenPending = ref(false)

function openFullscreen() {
  if (props.documentId === null) return
  fullscreenOpen.value = true
}

watch(readerFullscreenRequest, () => {
  if (props.documentId === null) {
    fullscreenPending.value = true
    return
  }
  fullscreenOpen.value = true
})

watch(
  () => props.documentId,
  (id) => {
    if (id !== null && fullscreenPending.value) {
      fullscreenPending.value = false
      fullscreenOpen.value = true
    }
  },
)
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <div
      role="tablist"
      aria-label="Source panel"
      class="flex items-center gap-1 border-b px-2"
      data-testid="reader-tabs"
    >
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        role="tab"
        :aria-selected="activeTab === tab.key"
        :disabled="tab.key === 'read' && documentId === null"
        :data-testid="`reader-tab-${tab.key}`"
        class="relative px-2 py-1.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-40"
        :class="
          activeTab === tab.key
            ? 'text-foreground after:absolute after:inset-x-1 after:-bottom-px after:h-0.5 after:rounded-full after:bg-foreground'
            : 'text-muted-foreground hover:text-foreground'
        "
        @click="onSelectTab(tab.key)"
      >
        {{ tab.label }}
      </button>
    </div>

    <!-- Tab 1: Read -->
    <div
      v-if="activeTab === 'read'"
      role="tabpanel"
      aria-label="Read"
      class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-3"
      data-testid="reader-tabpanel-read"
    >
      <div
        v-if="documentId === null"
        class="text-muted-foreground flex flex-1 flex-col items-center justify-center gap-2 py-10 text-center text-xs"
        data-testid="reader-empty"
      >
        <BookOpenIcon aria-hidden="true" class="size-6 opacity-50" />
        <p>Nothing is open yet.</p>
        <button
          type="button"
          class="text-foreground text-xs font-medium underline"
          data-testid="reader-empty-browse"
          @click="selectTab('browse')"
        >
          Search or browse the corpus
        </button>
      </div>
      <template v-else>
        <p v-if="error" role="alert" class="text-xs text-red-600">{{ error }}</p>
        <ReaderPanel
          :document-id="documentId"
          :chunk-id="chunkId"
          :section-path="sectionPath"
          :char-start="charStart"
          :char-end="charEnd"
          :start-ms="startMs"
          :claim="claim"
          :navigation="navigation"
          @navigate="emit('navigate', $event)"
        >
          <template #header-action>
            <span class="flex items-center gap-1">
              <FavouriteStar
                :active="isCurrentFavourite"
                :label="isCurrentFavourite ? 'Remove from favourites' : 'Save to favourites'"
                testid="reader-favourite-toggle"
                @click="onToggleRead"
              />
              <button
                type="button"
                class="hover:bg-muted inline-flex shrink-0 items-center gap-1 rounded-md border px-2 py-1 text-xs font-medium"
                aria-label="Open passage full screen"
                title="Open passage full screen"
                data-testid="reader-fullscreen-toggle"
                @click="openFullscreen"
              >
                <Maximize2Icon aria-hidden="true" class="size-3.5" />
              </button>
            </span>
          </template>
        </ReaderPanel>
      </template>
    </div>

    <!-- Tab 2: Search / Browse -->
    <!-- Kept alive (not unmounted) so the query and results survive a trip to
         Read and back. -->
    <ReaderBrowseTab
      v-else-if="activeTab === 'browse'"
      role="tabpanel"
      aria-label="Search and browse"
      data-testid="reader-tabpanel-browse"
      :add-target="addTarget"
      :added-titles="addedTitles"
      :excluded-titles="excludedTitles"
      :relevance-query="relevanceQuery"
      @open-document="openDocument"
      @add-work="(title, kind) => emit('addWork', title, kind)"
      @exclude-work="emit('excludeWork', $event)"
      @remove-work="emit('removeWork', $event)"
    />

    <!-- Tab 3: Favourites -->
    <ReaderFavouritesTab
      v-if="activeTab === 'favourites'"
      role="tabpanel"
      aria-label="Favourites"
      data-testid="reader-tabpanel-favourites"
      :add-target="addTarget"
      :added-titles="addedTitles"
      :excluded-titles="excludedTitles"
      @open-document="openDocument"
      @add-work="(title, kind) => emit('addWork', title, kind)"
      @exclude-work="emit('excludeWork', $event)"
      @remove-work="emit('removeWork', $event)"
      @removed="onRemoved"
    />
  </div>

  <Dialog :open="fullscreenOpen" @update:open="fullscreenOpen = $event">
    <DialogContent
      class="flex h-dvh max-h-dvh w-screen max-w-none flex-col gap-0 rounded-none p-0 sm:max-w-none"
      overlay-class="bg-background/80 backdrop-blur-md"
      data-testid="reader-fullscreen-dialog"
    >
      <DialogTitle class="sr-only">Read passage full screen</DialogTitle>
      <div
        class="mx-auto flex h-full min-h-0 w-full max-w-3xl flex-col overflow-y-auto px-4 py-4 sm:px-6"
        data-testid="reader-fullscreen-body"
      >
        <div class="mb-2 flex shrink-0 items-center justify-between gap-2">
          <p class="text-muted-foreground text-xs tracking-[0.12em] uppercase">Read</p>
          <button
            type="button"
            class="hover:bg-muted inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium"
            aria-label="Close full screen reader"
            data-testid="reader-fullscreen-close"
            @click="fullscreenOpen = false"
          >
            Close
          </button>
        </div>
        <ReaderPanel
          :document-id="documentId"
          :chunk-id="chunkId"
          :section-path="sectionPath"
          :char-start="charStart"
          :char-end="charEnd"
          :start-ms="startMs"
          :claim="claim"
          :navigation="navigation"
          @navigate="emit('navigate', $event)"
        >
          <template #header-action>
            <FavouriteStar
              :active="isCurrentFavourite"
              :label="isCurrentFavourite ? 'Remove from favourites' : 'Save to favourites'"
              testid="reader-fullscreen-favourite-toggle"
              @click="onToggleRead"
            />
          </template>
        </ReaderPanel>
      </div>
    </DialogContent>
  </Dialog>
</template>
