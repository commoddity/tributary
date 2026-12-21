<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import MediaElement from '@/components/MediaElement.vue'
import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import DownloadDialog from '@/components/DownloadDialog.vue'
import YouTubePlayer from '@/components/YouTubePlayer.vue'
import { APIError, getDocument, getDocumentContent, type ContentPage, type DocumentMeta } from '@/lib/api'
import { citationActions, citationDetails, formatAuthors, formatDate, splitSectionPath } from '@/lib/citation-display'
import { splitParagraphs, splitParagraphsWithHighlight, type ParagraphParts } from '@/lib/highlight'
import { kindName, kindBadgeClass } from '@/lib/kind-label'
import { citationPresentation } from '@/lib/links'
import { startSecondsFromDeepLink, youtubeVideoId } from '@/lib/youtube'

const props = defineProps<{
  documentId: number | null
  chunkId: number | null
  sectionPath: string[]
  charStart?: number
  charEnd?: number
  startMs?: number
  /** "external" means a host deep-links on navigate; otherwise the panel loads locally. */
  navigation?: 'external' | 'local'
}>()

const emit = defineEmits<{
  navigate: [sectionPath: string[]]
}>()

const status = ref('')
const error = ref('')
const meta = ref<DocumentMeta | null>(null)
const page = ref<ContentPage | null>(null)
const passage = ref<HTMLElement | null>(null)
const readerBody = ref<HTMLElement | null>(null)
const player = ref<{ seek: (seconds: number) => void } | null>(null)

let loadId = 0

/** The section the reader is currently showing; a contents click changes it. */
const activePath = computed(() => jumpOffset.value ?? props.sectionPath)

/** Section ordinal chosen from the contents list, which stays authoritative
 *  when two chapters share a title path. Cleared on any other navigation. */
const jumpOrdinal = ref<number | null>(null)

const missingId = computed(() => {
  const id = props.documentId
  return id === null || !Number.isFinite(id) || id < 1
})

const hasCitationHighlight = computed(
  () =>
    props.charStart !== undefined &&
    props.charEnd !== undefined &&
    Number.isFinite(props.charStart) &&
    Number.isFinite(props.charEnd) &&
    props.charEnd > props.charStart,
)

const parts = computed<ParagraphParts[] | null>(() => {
  if (!page.value) {
    return null
  }
  if (!hasCitationHighlight.value) {
    return splitParagraphs(page.value.text, page.value.paragraph_starts, page.value.heading_starts)
  }
  const base = page.value.offset
  return splitParagraphsWithHighlight(
    page.value.text,
    page.value.paragraph_starts,
    relative(props.charStart, base),
    relative(props.charEnd, base),
    page.value.truncated,
    page.value.heading_starts,
  )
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

const maxLoadPages = 40

/** Combine consecutive pages of one section or article into a single content page. */
function mergePages(pages: ContentPage[]): ContentPage {
  const first = pages[0]!
  if (pages.length === 1) return first
  let text = ''
  const starts: number[] = []
  const headings: number[] = []
  for (const current of pages) {
    const runeBase = Array.from(text).length
    if (current.paragraph_starts) {
      for (const start of current.paragraph_starts) {
        if (start > 0 || runeBase === 0) {
          starts.push(runeBase + start)
        }
      }
    }
    if (current.heading_starts) {
      for (const start of current.heading_starts) {
        headings.push(runeBase + start)
      }
    }
    text += current.text
  }
  const last = pages[pages.length - 1]!
  return {
    ...first,
    text,
    paragraph_starts: starts.length > 1 ? starts : undefined,
    heading_starts: headings.length > 0 ? headings : undefined,
    offset: first.offset,
    next_offset: last.next_offset,
    truncated: last.truncated,
  }
}

/** Fetch every page of the current section or article, so the whole work is shown. */
async function loadAllPages(
  id: number,
  path: string[],
  current: number,
  ordinal?: number,
): Promise<ContentPage | null> {
  const pages: ContentPage[] = []
  let offset = fetchOffset()
  for (let i = 0; i < maxLoadPages; i++) {
    const content = await getDocumentContent(id, {
      section: ordinal === undefined && path.length ? path : undefined,
      sectionOrdinal: ordinal,
      offset,
      maxChars: 20000,
    })
    if (current !== loadId) return null
    pages.push(content)
    if (content.next_offset === undefined || content.next_offset === null) break
    if (content.next_offset <= (offset ?? 0)) break
    offset = content.next_offset
  }
  return mergePages(pages)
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

/** Authors for the panel header; empty when the document has none. */
const byline = computed(() => formatAuthors(meta.value?.authors))

/**
 * Kind, publication, and date on one quiet line. Each piece is optional so a
 * sparse document still reads cleanly.
 */
const metaLine = computed(() => {
  const current = meta.value
  if (!current) return ''
  const parts = [
    current.kind.trim(),
    (current.source?.name ?? '').trim(),
    formatDate(current.published_at),
  ].filter((part) => part !== '')
  return parts.join(' · ')
})

/** Chapter/section path when the citation landed inside one. */
const sectionPathParts = computed(() => splitSectionPath(activePath.value))

/** The reader-facing media type, e.g. "Article" or "Book". */
const kindBadge = computed(() => (meta.value ? kindName(meta.value.kind) : ''))

/** Contents list for a book: section headings without any passage text. */
const contents = computed(() => meta.value?.sections ?? [])

const isBook = computed(() => meta.value?.kind === 'book' && contents.value.length > 0)

const activeSectionIndex = computed(() => {
  if (jumpOrdinal.value !== null) {
    const byOrdinal = contents.value.findIndex((section) => section.ordinal === jumpOrdinal.value)
    if (byOrdinal >= 0) return byOrdinal
  }
  const path = activePath.value
  if (path.length === 0) {
    return 0
  }
  const key = path.join('\u0000')
  const found = contents.value.findIndex((section) => section.path.join('\u0000') === key)
  return found >= 0 ? found : 0
})

const activeSection = computed(() => contents.value[activeSectionIndex.value])

const chapterPosition = computed(() => {
  if (!isBook.value) return ''
  return `${activeSectionIndex.value + 1} of ${contents.value.length}`
})

const chapterSelectOpen = ref(false)
const chapterTransition = ref(0)

function selectChapter(event: Event) {
  const target = event.target as HTMLSelectElement
  const index = Number(target.value)
  const section = contents.value[index]
  chapterSelectOpen.value = false
  if (!section) return
  jumpToSection(section.path, section.ordinal)
}

function stepChapter(delta: -1 | 1) {
  const next = activeSectionIndex.value + delta
  const section = contents.value[next]
  if (!section || next < 0 || next >= contents.value.length) return
  jumpToSection(section.path, section.ordinal)
}

const contentsOpen = ref(false)

function contentsLabel(path: string[], title: string): string {
  const parts = splitSectionPath(path)
  return parts.length ? parts.join(' › ') : title
}

/** The name of the article or the book's current chapter. */
const readingLabel = computed(() => {
  const current = meta.value
  if (!current) return ''
  if (current.kind === 'book') {
    const section = activeSection.value
    if (!section) return sectionPathParts.value.join(' › ')
    return contentsLabel(section.path, section.title)
  }
  return current.title
})

/** Jump to a section: the host updates the deep link, or the panel reloads locally. */
const jumpOffset = ref<string[] | null>(null)

function jumpToSection(path: string[], ordinal?: number) {
  emit('navigate', path)
  if (props.navigation === 'external') {
    return
  }
  void loadSection(path, ordinal)
}

/**
 * The panel's own actions, derived from the same rules the citation popover
 * uses so the two never disagree about whether a source is a file.
 */
const panelActions = computed(() => {
  const current = meta.value
  if (!current) return []
  const details = citationDetails({
    n: 0,
    quote: '',
    kind: current.kind,
    source_link: original.value ?? current.canonical_url ?? '',
    source_url: current.source?.url,
  })
  return citationActions(details)
})

/** The downloadable file, when the document's link is an EPUB or PDF. */
const downloadUrl = computed(() => {
  const current = meta.value
  if (!current) return ''
  const link = (original.value ?? current.canonical_url ?? '').trim()
  return citationDetails({ n: 0, quote: '', kind: current.kind, source_link: link }).downloadUrl
})

/** The outbound page for the footer, when it is not the file itself. */
const articleUrl = computed(() => {
  const current = meta.value
  if (!current) return ''
  const link = (original.value ?? current.canonical_url ?? '').trim()
  return citationDetails({
    n: 0,
    quote: '',
    kind: current.kind,
    source_link: link,
    source_url: current.source?.url,
  }).externalUrl
})

const confirmDownload = ref(false)

function downloadFile(url: string) {
  const a = document.createElement('a')
  a.href = url
  a.rel = 'noopener noreferrer'
  a.download = ''
  a.click()
}

function playFromHere() {
  player.value?.seek(seconds.value)
}

async function load(resetJump = true) {
  if (resetJump) {
    jumpOffset.value = null
    jumpOrdinal.value = null
  }  const current = ++loadId
  error.value = ''
  const id = props.documentId
  if (id === null || !Number.isFinite(id) || id < 1) {
    meta.value = null
    page.value = null
    status.value = ''
    return
  }
  // A chapter change keeps the current work and page on screen until the new
  // one arrives: only a first load (nothing rendered yet) shows the status line.
  if (!meta.value || meta.value.id !== id) {
    meta.value = null
    page.value = null
    status.value = 'Loading passage'
  }
  try {
    const document = await getDocument(id)
    if (current !== loadId) {
      return
    }
    const path = activePath.value
    const content = await loadAllPages(id, path, current, jumpOrdinal.value ?? undefined)
    if (content === null || current !== loadId) {
      return
    }
    meta.value = document
    page.value = content
    status.value = ''
    chapterTransition.value += 1
    await nextTick()
    if (current !== loadId) {
      return
    }
    const mark = passage.value?.querySelector('mark')
    if (mark && typeof mark.scrollIntoView === 'function') {
      mark.scrollIntoView({ block: 'nearest' })
    } else if (readerBody.value) {
      readerBody.value.scrollTop = 0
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

async function loadSection(path: string[], ordinal?: number) {
  jumpOffset.value = path
  jumpOrdinal.value = ordinal ?? null
  await load(false)
}

watch(
  () => [props.documentId, props.sectionPath.join('\u0000'), props.charStart, props.charEnd],
  () => {
    void load()
  },
  { immediate: true },
)</script>

<template>
  <div v-if="missingId" role="alert">No document id in this URL.</div>
  <p v-else-if="status" role="status">{{ status }}</p>
  <p v-else-if="error" role="alert">{{ error }}</p>
  <div v-else-if="meta && page && parts" class="flex min-h-0 flex-1 flex-col">
    <!-- Sticky: the reader scrolls a long passage and must still know what
         they are reading. -->
    <header class="bg-background sticky top-0 z-10 -mx-4 flex flex-col gap-1 border-b px-4 pt-1 pb-3">
      <div class="flex items-start gap-2">
        <h2 class="min-w-0 flex-1 text-base leading-snug font-semibold">{{ meta.title }}</h2>
        <div class="flex flex-col items-end gap-1">
          <span
            v-if="kindBadge"
            class="mt-0.5 inline-flex shrink-0 items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium"
            :class="kindBadgeClass(meta.kind)"
            data-testid="reader-kind-badge"
          >
            {{ kindBadge }}
          </span>
          <slot name="header-action" />
        </div>
      </div>
      <p v-if="byline" class="text-sm">{{ byline }}</p>
      <p v-if="metaLine" class="text-muted-foreground text-xs">{{ metaLine }}</p>
      <div
        v-if="isBook"
        class="mt-1 flex items-center gap-1"
        data-testid="reader-chapter-nav"
      >
        <button
          type="button"
          class="hover:bg-muted rounded-md border px-2 py-1 text-xs leading-none disabled:opacity-40"
          aria-label="Previous chapter"
          :disabled="activeSectionIndex === 0"
          data-testid="reader-chapter-prev"
          @click="stepChapter(-1)"
        >
          &#8592;
        </button>
        <select
          class="bg-background min-w-0 flex-1 rounded-md border px-2 py-1 text-xs"
          aria-label="Chapter"
          data-testid="reader-chapter-select"
          :value="String(activeSectionIndex)"
          @change="selectChapter($event)"
        >
          <option v-for="(section, index) in contents" :key="section.ordinal" :value="String(index)">
            {{ contentsLabel(section.path, section.title) }}
          </option>
        </select>
        <span class="text-muted-foreground shrink-0 text-xs tabular-nums" data-testid="reader-chapter-position">
          {{ chapterPosition }}
        </span>
        <button
          type="button"
          class="hover:bg-muted rounded-md border px-2 py-1 text-xs leading-none disabled:opacity-40"
          aria-label="Next chapter"
          :disabled="activeSectionIndex >= contents.length - 1"
          data-testid="reader-chapter-next"
          @click="stepChapter(1)"
        >
          &#8594;
        </button>
      </div>
      <p
        v-else-if="readingLabel"
        class="text-muted-foreground text-xs"
        data-testid="reader-work-name"
      >
        {{ readingLabel }}
      </p>
      <p v-if="!isBook && sectionPathParts.length > 0" class="text-muted-foreground flex flex-wrap items-center gap-1 text-xs">
        <template v-for="(part, index) in sectionPathParts" :key="index">
          <span v-if="index > 0" aria-hidden="true">›</span>
          <span>{{ part }}</span>
        </template>
      </p>
      <div v-if="contents.length > 0" class="mt-1" data-testid="reader-contents">
        <button
          type="button"
          class="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 text-xs font-medium"
          :aria-expanded="contentsOpen"
          aria-controls="reader-contents-list"
          @click="contentsOpen = !contentsOpen"
        >
          Contents
        </button>
        <ol
          v-if="contentsOpen"
          id="reader-contents-list"
          class="mt-1 max-h-48 list-none overflow-y-auto rounded-md border p-1 text-xs"
        >
          <li v-for="section in contents" :key="section.ordinal">
            <button
              type="button"
              class="hover:bg-muted w-full rounded px-2 py-1 text-left"
              :aria-current="section.ordinal === activeSection?.ordinal ? 'true' : undefined"
              @click="jumpToSection(section.path, section.ordinal)"
            >
              {{ contentsLabel(section.path, section.title) }}
            </button>
          </li>
        </ol>
      </div>
    </header>
    <div ref="readerBody" class="min-h-0 flex-1 overflow-y-auto pt-3"><div class="flex flex-col gap-2">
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
      <ExternalLinkButton
        v-else-if="openVideoHref"
        :href="openVideoHref"
        label="Open video"
      />
      <div v-if="parts.length > 1" :key="chapterTransition" ref="passage" class="reader-fade space-y-3">
        <p
          v-for="(part, index) in parts"
          :key="index"
          :class="part.heading
            ? 'reader-heading pt-2 whitespace-pre-wrap'
            : 'text-sm leading-relaxed whitespace-pre-wrap'"
          :data-heading="part.heading ? 'true' : undefined"
        >{{ part.before }}<mark v-if="part.mark !== ''" class="rounded bg-yellow-200/70 px-0.5 text-foreground dark:bg-yellow-500/30">{{ part.mark }}</mark>{{ part.after }}</p>
      </div>
      <p
        v-else
        :key="chapterTransition"
        ref="passage"
        class="reader-fade"
        :class="parts[0].heading
          ? 'reader-heading pt-2 whitespace-pre-wrap'
          : 'text-sm leading-relaxed whitespace-pre-wrap'"
        :data-heading="parts[0].heading ? 'true' : undefined"
      >{{ parts[0].before }}<mark v-if="parts[0].mark !== ''" class="rounded bg-yellow-200/70 px-0.5 text-foreground dark:bg-yellow-500/30">{{ parts[0].mark }}</mark>{{ parts[0].after }}</p>
      <p v-if="page.truncated" class="text-muted-foreground text-xs">This passage was shortened.</p>      <button v-if="showPlayer" type="button" class="self-start text-sm underline" @click="playFromHere">Play from here</button>
    </div></div>
    <!-- Sticky: the way out of the passage stays reachable however far the
         reader has scrolled. -->
    <footer
      v-if="downloadUrl || articleUrl"
      class="bg-background sticky bottom-0 z-10 -mx-4 mt-auto flex items-center gap-2 border-t px-4 py-2"
    >
      <button
        v-if="downloadUrl"
        type="button"
        class="hover:bg-muted rounded-md border px-3 py-1.5 text-sm font-medium"
        @click="confirmDownload = true"
      >
        Download {{ panelActions.includes('download') ? 'book' : 'file' }}
      </button>
      <ExternalLinkButton
        v-if="articleUrl"
        :href="articleUrl"
        :label="downloadUrl ? 'Publisher page' : 'Open the full article'"
      />
    </footer>

    <DownloadDialog
      :open="confirmDownload"
      :title="meta.title"
      :authors="byline"
      :url="downloadUrl"
      @update:open="confirmDownload = $event"
      @confirm="confirmDownload = false; downloadFile(downloadUrl)"
    />
  </div>
</template>
