<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import ReaderPanel from '@/components/ReaderPanel.vue'
import { parseReaderLocation } from '@/lib/reader-url'

const route = useRoute()
const router = useRouter()
const parsed = computed(() => parseReaderLocation(route.fullPath))

function navigate(sectionPath: string[]) {
  const id = parsed.value.documentId
  if (id === null) return
  const url = new URL(`/read/${id}`, 'http://local')
  for (const part of sectionPath) {
    url.searchParams.append('section', part)
  }
  void router.push(url.pathname + url.search)
}
</script>

<template>
  <main class="min-w-0 max-w-full overflow-x-hidden">
    <ReaderPanel
      :document-id="parsed.documentId"
      :chunk-id="parsed.chunkId"
      :section-path="parsed.sectionPath"
      :char-start="parsed.charStart"
      :char-end="parsed.charEnd"
      :start-ms="parsed.startMs"
      :claim="parsed.claim"
      :quote="parsed.quote"
      navigation="external"
      @navigate="navigate"
    />
  </main>
</template>
