<script setup lang="ts">
import { ref, watch } from 'vue'
import { XIcon } from '@lucide/vue'

import ReaderPanel from '@/components/ReaderPanel.vue'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { useFavourites } from '@/composables/useFavourites'
import { readerFullscreenOpen } from '@/composables/useReaderTab'
import { useSourcePane } from '@/composables/useSourcePane'

const emit = defineEmits<{
  navigate: [sectionPath: string[]]
}>()

const { location, close } = useSourcePane()

/** The reader the modal is showing: captured on open, because opening closes the pane. */
const shown = ref<ReturnType<typeof useSourcePane>['location']['value']>(null)

const { isCurrentFavourite, toggle, busy } = useFavourites(() => shown.value?.documentId ?? null)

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
      :show-close-button="false"
      data-testid="reader-fullscreen-dialog"
    >
      <DialogTitle class="sr-only">Read passage full screen</DialogTitle>
      <DialogDescription class="sr-only">The cited passage, with its work's details and actions.</DialogDescription>
      <div class="bg-popover flex shrink-0 items-center justify-between px-4 py-1.5">
        <span class="font-display text-[0.7rem] tracking-[0.18em] uppercase" data-testid="reader-strip">Reader</span>
        <button
          type="button"
          class="text-muted-foreground hover:bg-background hover:text-foreground -mr-1 inline-flex size-6 items-center justify-center rounded-md transition-colors focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
          aria-label="Close full screen reader"
          data-testid="reader-fullscreen-close"
          @click="readerFullscreenOpen = false"
        >
          <XIcon aria-hidden="true" class="size-3.5" />
        </button>
      </div>
      <div
        class="flex h-full min-h-0 min-w-0 w-full max-w-full flex-col overflow-x-hidden px-4 pt-3 pb-4 sm:px-6"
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
          :quote="shown?.quote"
          :favourite="isCurrentFavourite"
          @navigate="emit('navigate', $event)"
          @favourite="onToggleRead"
        />
      </div>
    </DialogContent>
  </Dialog>
</template>
