<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import MediaElement from '@/components/MediaElement.vue'
import { ChevronDownIcon, DownloadIcon, ExternalLinkIcon } from '@lucide/vue'

import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import DownloadDialog from '@/components/DownloadDialog.vue'
import ItemHeader from '@/components/ItemHeader.vue'
import YouTubePlayer from '@/components/YouTubePlayer.vue'
import { APIError, getDocument, getDocumentContent, type ContentPage, type DocumentMeta } from '@/lib/api'
import { citationDetails, downloadActionLabel, formatAuthors, formatDate } from '@/lib/citation-display'
import { locate } from '@/lib/excerpt'
import { splitParagraphs, splitParagraphsWithHighlight, type ParagraphParts } from '@/lib/highlight'
import { citationPresentation } from '@/lib/links'
import { startSecondsFromDeepLink, youtubeVideoId } from '@/lib/youtube'

const props = defineProps<{
  documentId: number | null
  chunkId: number | null
  sectionPath: string[]
  charStart?: number
  charEnd?: number
  startMs?: number
  /** The claim the passage was quoted for, carried in the reader URL. */
  claim?: string
  /** quote is the span the citation popover highlighted, carried in the reader URL. */
  quote?: string
  /** "external" means a host deep-links on navigate; otherwise the panel loads locally. */
  navigation?: 'external' | 'local'
  /** favourite is the work's saved state, rendered beside its type badge. */
  favourite?: boolean
}>()

const emit = defineEmits<{
  navigate: [sectionPath: string[]]
  favourite: []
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

const quoteSpan = computed(() => {
  if (!page.value) return null
  const quote = (props.quote ?? '').trim()
  if (quote === '') return null
  const text = page.value.text
  const base = page.value.offset
  if (hasCitationHighlight.value) {
    const from = relative(props.charStart, base) ?? 0
    const to = relative(props.charEnd, base) ?? text.length
    const span = locate(text.slice(from, to), quote)
    if (span !== null) return { start: from + span.start, end: from + span.end }
  }
  return locate(text, quote)
})

const parts = computed<ParagraphParts[] | null>(() => {
  if (!page.value) {
    return null
  }
  if (quoteSpan.value !== null) {
    return splitParagraphsWithHighlight(
      page.value.text,
      page.value.paragraph_starts,
      quoteSpan.value.start,
      quoteSpan.value.end,
      false,
      page.value.heading_starts,
    )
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

/** Load the work from its start, so the reader never opens on a truncated opening. */
function fetchOffset(): number | undefined {
  return undefined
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

/** Jump to a section: the host updates the deep link, or the panel reloads locally. */
const jumpOffset = ref<string[] | null>(null)

function jumpToSection(path: string[], ordinal?: number) {
  emit('navigate', path)
  if (props.navigation === 'external') {
    return
  }
  void loadSection(path, ordinal)
}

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
      mark.scrollIntoView({ block: 'center' })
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
  <div
    v-else-if="meta && page && parts"
    class="flex min-h-0 min-w-0 max-w-full flex-1 flex-col overflow-x-hidden"
    data-testid="reader-panel"
  >
    <ItemHeader
      :title="meta.title"
      :kind="meta.kind"
      :publication="meta.source?.name ?? ''"
      :authors="byline"
      :date="formatDate(meta.published_at)"
      :cited-for="(claim ?? '').trim()"
      :favourite="favourite ?? false"
      class="sticky top-0 z-10 -mx-4 px-4 pt-1 pb-3"
      @favourite="emit('favourite')"
    >
      <template #subheader>
        <div
          v-if="isBook"
          class="flex items-center gap-1"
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
          <div class="relative min-w-0 flex-1">
            <select
              class="bg-background w-full appearance-none rounded-md border py-1 pr-8 pl-2 text-xs"
              aria-label="Chapter"
              data-testid="reader-chapter-select"
              :value="String(activeSectionIndex)"
              @change="selectChapter($event)"
            >
              <option v-for="(section, index) in contents" :key="section.ordinal" :value="String(index)">
                {{ section.path.length ? section.path.join(' › ') : section.title }}
              </option>
            </select>
            <ChevronDownIcon
              aria-hidden="true"
              class="text-muted-foreground pointer-events-none absolute top-1/2 right-3 size-3.5 -translate-y-1/2"
              data-testid="reader-chapter-chevron"
            />
          </div>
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
      </template>
      <template #actions>
        <span class="flex min-w-0 flex-wrap items-center gap-1">
          <slot name="header-action" />
          <button
            v-if="downloadUrl"
            type="button"
            class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
            :aria-label="downloadActionLabel(meta.kind)"
            data-testid="reader-download"
            @click="confirmDownload = true"
          >
            <DownloadIcon aria-hidden="true" class="size-3.5" />
            <span>Download</span>
          </button>
          <a
            v-if="articleUrl"
            :href="articleUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
            aria-label="Open the original page"
            data-testid="reader-original"
          >
            <ExternalLinkIcon aria-hidden="true" class="size-3.5" />
            <span>Show Original</span>
          </a>
        </span>
      </template>
    </ItemHeader>
    <div
      ref="readerBody"
      class="min-h-0 min-w-0 max-w-full flex-1 overflow-x-hidden overflow-y-auto pt-3"
      data-testid="reader-body"
    ><div class="flex min-w-0 max-w-full flex-col gap-2">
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
      <div
        v-if="parts.length > 1"
        :key="chapterTransition"
        ref="passage"
        class="reader-fade min-w-0 max-w-full space-y-3 break-words"
        data-testid="reader-passage"
      >
        <p
          v-for="(part, index) in parts"
          :key="index"
          :class="part.heading
            ? 'reader-heading min-w-0 max-w-full pt-2 break-words whitespace-pre-wrap'
            : 'min-w-0 max-w-full text-sm leading-relaxed break-words whitespace-pre-wrap'"
          :data-heading="part.heading ? 'true' : undefined"
        >{{ part.before }}<mark v-if="part.mark !== ''" class="rounded bg-yellow-200/70 px-0.5 break-words text-foreground dark:bg-yellow-500/30">{{ part.mark }}</mark>{{ part.after }}</p>
      </div>
      <p
        v-else
        :key="chapterTransition"
        ref="passage"
        class="reader-fade min-w-0 max-w-full break-words"
        data-testid="reader-passage"
        :class="parts[0].heading
          ? 'reader-heading pt-2 whitespace-pre-wrap'
          : 'text-sm leading-relaxed whitespace-pre-wrap'"
        :data-heading="parts[0].heading ? 'true' : undefined"
      >{{ parts[0].before }}<mark v-if="parts[0].mark !== ''" class="rounded bg-yellow-200/70 px-0.5 break-words text-foreground dark:bg-yellow-500/30">{{ parts[0].mark }}</mark>{{ parts[0].after }}</p>
      <p v-if="page.truncated" class="text-muted-foreground text-xs">This passage was shortened.</p>      <button v-if="showPlayer" type="button" class="self-start text-sm underline" @click="playFromHere">Play from here</button>
    </div></div>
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
