<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import MediaElement from '@/components/MediaElement.vue'
import YouTubePlayer from '@/components/YouTubePlayer.vue'
import { APIError, getDocument, getDocumentContent, type ContentPage, type DocumentMeta } from '@/lib/api'
import { highlightRange } from '@/lib/highlight'
import { citationPresentation } from '@/lib/links'
import { startSecondsFromDeepLink, youtubeVideoId } from '@/lib/youtube'

const props = defineProps<{
  documentId: number | null
  chunkId: number | null
  sectionPath: string[]
  charStart?: number
  charEnd?: number
  startMs?: number
}>()

const status = ref('')
const error = ref('')
const meta = ref<DocumentMeta | null>(null)
const page = ref<ContentPage | null>(null)
const passage = ref<HTMLElement | null>(null)
const player = ref<{ seek: (seconds: number) => void } | null>(null)

let loadId = 0

const missingId = computed(() => {
  const id = props.documentId
  return id === null || !Number.isFinite(id) || id < 1
})

const parts = computed(() => {
  if (!page.value) {
    return null
  }
  const base = page.value.offset
  return highlightRange(page.value.text, relative(props.charStart, base), relative(props.charEnd, base), page.value.truncated)
})

/** Content offsets are absolute; the fetched page starts at page.offset. */
function relative(value: number | undefined, base: number): number | undefined {
  return value === undefined ? undefined : Math.max(0, value - base)
}

const contextLead = 2000

/** Start the page a little before the cited span so it is visible at all. */
function fetchOffset(): number | undefined {
  const start = props.charStart
  if (start === undefined || !Number.isFinite(start)) {
    return undefined
  }
  const offset = Math.max(0, start - contextLead)
  return offset > 0 ? offset : undefined
}

function externalHref(value: string | undefined): string | null {
  if (value && (value.startsWith('http://') || value.startsWith('https://'))) {
    return value
  }
  return null
}

const original = computed(() => externalHref(page.value?.deep_link) ?? externalHref(meta.value?.canonical_url))

const sourceUrl = computed(() => {
  const media = meta.value?.media_url?.trim() ?? ''
  if (media !== '') {
    return media
  }
  return meta.value?.canonical_url?.trim() ?? ''
})

const timeLocator = computed(() => (
  props.startMs === undefined ? undefined : { start_ms: props.startMs }
))

const presentation = computed(() => citationPresentation(
  meta.value?.kind,
  sourceUrl.value,
  timeLocator.value,
))

function allowsPlayback(src: string): boolean {
  try {
    const url = new URL(src, window.location.origin)
    return url.protocol === 'https:' || url.origin === window.location.origin
  } catch {
    return false
  }
}

function isHttp(value: string): boolean {
  return value.startsWith('http://') || value.startsWith('https://')
}

function withTime(src: string, startSec: number): string {
  if (startSec <= 0) {
    return src
  }
  try {
    const url = new URL(src)
    url.hash = `t=${startSec}`
    return url.toString()
  } catch {
    return src
  }
}

const playable = computed(() => {
  const current = presentation.value
  if ((current.kind !== 'audio' && current.kind !== 'video') || !allowsPlayback(current.src)) {
    return null
  }
  return current
})

const openVideoHref = computed(() => {
  const current = presentation.value
  if (current.kind === 'external' && current.label === 'Open video' && isHttp(current.href)) {
    return current.href
  }
  if ((current.kind === 'audio' || current.kind === 'video') && !allowsPlayback(current.src) && isHttp(current.src)) {
    return withTime(current.src, current.startSec)
  }
  return null
})

const videoId = computed(() => (
  presentation.value.kind === 'youtube-embed' ? youtubeVideoId(sourceUrl.value) : ''
))

const seconds = computed(() => {
  const current = presentation.value
  if (current.kind === 'audio' || current.kind === 'video') {
    return current.startSec
  }
  if (current.kind === 'youtube-embed') {
    return startSecondsFromDeepLink(sourceUrl.value, timeLocator.value)
  }
  return 0
})

const showPlayer = computed(() => playable.value !== null || videoId.value !== '')

const showOriginal = computed(() => Boolean(original.value) && !showPlayer.value && openVideoHref.value === null)

function playFromHere() {
  player.value?.seek(seconds.value)
}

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
      offset: fetchOffset(),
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
)</script>

<template>
  <p v-if="missingId" role="alert">No document id in this URL.</p>
  <p v-else-if="status" role="status">{{ status }}</p>
  <p v-else-if="error" role="alert">{{ error }}</p>
  <template v-else-if="meta && page && parts">
    <h2 class="mb-2 text-base font-semibold">{{ meta.title }}</h2>
    <MediaElement
      v-if="playable"
      ref="player"
      :key="`${playable.kind}:${playable.src}`"
      :kind="playable.kind"
      :src="playable.src"
      :start-sec="playable.startSec"
    />
    <YouTubePlayer
      v-else-if="videoId"
      ref="player"
      :key="'yt:' + videoId"
      :video-id="videoId"
      :start-sec="seconds"
    />
    <a
      v-else-if="openVideoHref"
      :href="openVideoHref"
      target="_blank"
      rel="noopener noreferrer"
      class="text-sm underline"
    >Open video</a>
    <p ref="passage" class="text-sm leading-relaxed whitespace-pre-wrap">{{ parts.before }}<mark v-if="parts.mark !== ''" class="rounded bg-yellow-200/70 px-0.5 text-foreground dark:bg-yellow-500/30">{{ parts.mark }}</mark>{{ parts.after }}</p>
    <p v-if="page.truncated" class="text-muted-foreground text-xs">This passage was shortened.</p>
    <a v-if="showOriginal" :href="original!" target="_blank" rel="noopener noreferrer" class="text-sm underline">Open original</a>
    <button v-if="showPlayer" type="button" class="text-sm underline" @click="playFromHere">Play from here</button>
  </template>
</template>
