<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import { APIError, getDocument, getDocumentContent, type ContentPage, type DocumentMeta } from '@/lib/api'
import { highlightRange } from '@/lib/highlight'

const props = defineProps<{
  documentId: number | null
  chunkId: number | null
  sectionPath: string[]
  charStart?: number
  charEnd?: number
}>()

const status = ref('')
const error = ref('')
const meta = ref<DocumentMeta | null>(null)
const page = ref<ContentPage | null>(null)
const passage = ref<HTMLElement | null>(null)

let loadId = 0

const missingId = computed(() => {
  const id = props.documentId
  return id === null || !Number.isFinite(id) || id < 1
})

const parts = computed(() => {
  if (!page.value) {
    return null
  }
  return highlightRange(page.value.text, props.charStart, props.charEnd, page.value.truncated)
})

function externalHref(value: string | undefined): string | null {
  if (value && (value.startsWith('http://') || value.startsWith('https://'))) {
    return value
  }
  return null
}

const original = computed(() => externalHref(page.value?.deep_link) ?? externalHref(meta.value?.canonical_url))

async function load() {
  const current = ++loadId
  error.value = ''
  meta.value = null
  page.value = null
  const id = props.documentId
  if (id === null || !Number.isFinite(id) || id < 1) {
    status.value = ''
    return
  }
  status.value = 'Loading passage'
  try {
    const document = await getDocument(id)
    if (current !== loadId) {
      return
    }
    const content = await getDocumentContent(id, {
      section: props.sectionPath.length ? props.sectionPath : undefined,
      maxChars: 20000,
    })
    if (current !== loadId) {
      return
    }
    meta.value = document
    page.value = content
    status.value = ''
    await nextTick()
    if (current !== loadId) {
      return
    }
    const mark = passage.value?.querySelector('mark')
    if (mark && typeof mark.scrollIntoView === 'function') {
      mark.scrollIntoView({ block: 'nearest' })
    }
  } catch (err) {
    if (current !== loadId) {
      return
    }
    status.value = ''
    meta.value = null
    page.value = null
    error.value = err instanceof APIError ? err.message : 'Could not load this passage.'
  }
}

watch(
  () => [props.documentId, props.sectionPath.join('\u0000'), props.charStart, props.charEnd],
  () => {
    void load()
  },
  { immediate: true },
)
</script>

<template>
  <p v-if="missingId" role="alert">No document id in this URL.</p>
  <p v-else-if="status" role="status">{{ status }}</p>
  <p v-else-if="error" role="alert">{{ error }}</p>
  <template v-else-if="meta && page && parts">
    <h2>{{ meta.title }}</h2>
    <p ref="passage" class="whitespace-pre-wrap">{{ parts.before }}<mark v-if="parts.mark !== ''">{{ parts.mark }}</mark>{{ parts.after }}</p>
    <p v-if="page.truncated">This passage was shortened.</p>
    <a v-if="original" :href="original" target="_blank" rel="noopener noreferrer">Open original</a>
  </template>
</template>
