<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import ReaderPanel from '@/components/ReaderPanel.vue'
import { parseReaderLocation } from '@/lib/reader-url'

const route = useRoute()
const parsed = computed(() => parseReaderLocation(route.fullPath))
</script>

<template>
  <main>
    <ReaderPanel
      :document-id="parsed.documentId"
      :chunk-id="parsed.chunkId"
      :section-path="parsed.sectionPath"
      :char-start="parsed.charStart"
      :char-end="parsed.charEnd"
      :start-ms="parsed.startMs"
    />
  </main>
</template>
