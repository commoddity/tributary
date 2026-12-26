<script setup lang="ts">
import { ref, watch } from 'vue'

import FavouriteStar from '@/components/FavouriteStar.vue'
import ReaderPanel from '@/components/ReaderPanel.vue'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { useFavourites } from '@/composables/useFavourites'
import { readerFullscreenOpen } from '@/composables/useReaderTab'
import { useSourcePane } from '@/composables/useSourcePane'

const emit = defineEmits<{
  navigate: [sectionPath: string[]]
}>()

const { location, close } = useSourcePane()
const { isCurrentFavourite, toggle, busy } = useFavourites()

/** The reader the modal is showing: captured on open, because opening closes the pane. */
const shown = ref<ReturnType<typeof useSourcePane>['location']['value']>(null)

function onToggleRead() {
  const id = shown.value?.documentId ?? null
  if (id === null || busy.value) return
  void toggle(id)
}

watch(readerFullscreenOpen, (open) => {
  if (!open) return
  shown.value = location.value
  close()
})
</script>

<template>
  <Dialog :open="readerFullscreenOpen" @update:open="readerFullscreenOpen = $event">
    <DialogContent
      class="flex h-[calc(100dvh-2rem)] max-h-[calc(100dvh-2rem)] w-[min(100vw-2rem,48rem)] max-w-3xl flex-col gap-0 overflow-hidden rounded-xl border bg-background/70 p-0 backdrop-blur-2xl sm:max-w-3xl"
      overlay-class="bg-background/70 backdrop-blur-2xl"
      data-testid="reader-fullscreen-dialog"
    >
      <DialogTitle class="sr-only">Read passage full screen</DialogTitle>
      <DialogDescription class="sr-only">The cited passage, with its work's details and actions.</DialogDescription>
      <div
        class="flex h-full min-h-0 w-full flex-col px-4 py-4 sm:px-6"
        data-testid="reader-fullscreen-body"
      >
        <ReaderPanel
          :document-id="shown?.documentId ?? null"
          :chunk-id="shown?.chunkId ?? null"
          :section-path="shown?.sectionPath ?? []"
          :char-start="shown?.charStart"
          :char-end="shown?.charEnd"
          :start-ms="shown?.startMs"
          :claim="shown?.claim"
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
