<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { BookOpenIcon, DownloadIcon, ExternalLinkIcon, Maximize2Icon, MoveIcon, XIcon } from '@lucide/vue'

import DownloadDialog from '@/components/DownloadDialog.vue'
import ItemHeader from '@/components/ItemHeader.vue'
import PassageResizeHandle from '@/components/PassageResizeHandle.vue'
import { useFavourites } from '@/composables/useFavourites'
import FloatingPanel from '@/components/FloatingPanel.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { getDocumentContent, type CitationPayload } from '@/lib/api'
import {
  ACTION_LABELS,
  citationDetails,
  downloadActionLabel,
} from '@/lib/citation-display'
import { locate } from '@/lib/excerpt'
import { splitParagraphsWithHighlight, utf16OffsetToRuneIndex, type ParagraphParts } from '@/lib/highlight'

const props = defineProps<{
  citation: CitationPayload
  label: string
  portalTo?: string | HTMLElement
}>()

const emit = defineEmits<{
  open: []
  fullscreen: []
}>()

const details = computed(() => citationDetails(props.citation))

/** The chapter path, unless it merely repeats the work's own title. */
const chapter = computed(() => {
  const path = details.value.sectionPath.join(' › ').trim()
  if (path === '') return ''
  if (path.toLowerCase() === details.value.title.trim().toLowerCase()) return ''
  return path
})

const { isFavourite, toggle, busy } = useFavourites()
const citationId = computed(() => props.citation.document_id ?? null)
const saved = computed(() => isFavourite(citationId.value))

function onToggleFavourite() {
  if (citationId.value == null || busy.value) return
  void toggle(citationId.value, details.value.title)
}

const contextText = ref('')
const contextParagraphStarts = ref<number[] | undefined>(undefined)
const contextLoaded = ref(false)

watch(
  () => [props.citation.document_id, props.citation.chunk_id, props.citation.locator] as const,
  () => {
    contextText.value = ''
    contextParagraphStarts.value = undefined
    contextLoaded.value = false
  },
)

async function loadContext() {
  const id = props.citation.document_id
  if (contextLoaded.value) return
  contextLoaded.value = true
  if (!id) return
  try {
    const locator = props.citation.locator
    const page = await getDocumentContent(id, {
      section: locator?.section_path?.length ? locator.section_path : undefined,
      offset: locator?.char_start,
      maxChars: 4000,
    })
    contextText.value = page.text.trim()
    const leading = page.text.slice(0, page.text.length - page.text.trimStart().length)
    const shiftRunes = Array.from(leading).length
    contextParagraphStarts.value = page.paragraph_starts
      ?.map((n) => n - shiftRunes)
      .filter((n) => n >= 0)
  } catch {
    contextText.value = ''
    contextParagraphStarts.value = undefined
  }
}

const PASSAGE_MIN = 96
/** PASSAGE_CAP is the tallest the window grows for a long passage. */
const PASSAGE_CAP = 640

const passageScroller = ref<HTMLElement | null>(null)
const passageContent = ref(0)
const passageHeight = ref(320)
/** room is how much height the panel has left for the passage after its own header. */
const room = ref(0)

/** passageMax never exceeds the panel's own space, so the passage cannot cover the actions. */
const passageMax = computed(() => {
  const viewportCap = Math.min(PASSAGE_CAP, Math.round(window.innerHeight * 0.6))
  const available = room.value > 0 ? room.value : viewportCap
  const cap = Math.max(PASSAGE_MIN, Math.min(viewportCap, available))
  if (passageContent.value === 0) return cap
  return Math.max(PASSAGE_MIN, Math.min(cap, passageContent.value))
})

const passageBlock = ref<HTMLElement | null>(null)

async function measurePassage() {
  await nextTick()
  const el = passageScroller.value
  const panel = passageBlock.value?.parentElement?.parentElement ?? null
  if (panel !== null) {
    const used = Array.from(panel.children)
      .filter((child) => child !== passageBlock.value)
      .reduce((total, child) => total + child.getBoundingClientRect().height, 0)
    const grip = passageBlock.value?.querySelector('[data-testid="citation-passage-grip"]')
    const gripHeight = grip instanceof HTMLElement ? grip.getBoundingClientRect().height : 0
    room.value = Math.max(0, panel.getBoundingClientRect().height - used - gripHeight)
  }
  if (el === null) {
    passageContent.value = 0
    return
  }
  passageContent.value = el.scrollHeight
  if (passageHeight.value > passageMax.value) {
    passageHeight.value = passageMax.value
  }
}

const excerptParagraphs = computed<ParagraphParts[] | null>(() => {
  if (contextText.value === '') return null
  const text = contextText.value
  const span = locate(text, details.value.quote)
  if (span === null) {
    return splitParagraphsWithHighlight(text, contextParagraphStarts.value, undefined, undefined, true)
  }
  const start = Math.max(0, span.start - 420)
  const end = Math.min(text.length, span.end + 420)
  const sub = text.slice(start, end)
  const startRune = utf16OffsetToRuneIndex(text, start)
  const subRuneLen = utf16OffsetToRuneIndex(text, end) - startRune
  const shifted = contextParagraphStarts.value
    ?.map((n) => n - startRune)
    .filter((n) => n >= 0 && n < subRuneLen)
  const starts = shifted && shifted.length > 0 && shifted[0] !== 0 ? [0, ...shifted] : shifted
  return splitParagraphsWithHighlight(sub, starts, span.start - start, span.end - start, false)
})

const hasPassage = computed(() => excerptParagraphs.value !== null || details.value.quote !== '')

watch([excerptParagraphs, hasPassage], () => {
  void measurePassage()
})

const triggerLabel = computed(() => {
  const parts = [details.value.authors, details.value.source, details.value.title].filter((p) => p !== '')
  return parts.length > 0 ? `Citation ${props.label}: ${parts.join(', ')}` : `Citation ${props.label}`
})

const open = ref(false)
const confirmDownload = ref(false)
const trigger = ref<HTMLElement | null>(null)

function close() {
  open.value = false
}

function togglePanel() {
  open.value = !open.value
  if (open.value) {
    void loadContext()
  }
}

function downloadFile(url: string) {
  const a = document.createElement('a')
  a.href = url
  a.rel = 'noopener noreferrer'
  a.download = ''
  a.click()
}

function showInContext() {
  emit('open')
  close()
}

function showFullScreen() {
  emit('fullscreen')
  close()
}

function requestDownload() {
  if (!details.value.downloadUrl) return
  confirmDownload.value = true
}
</script>

<template>
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <button
      ref="trigger"
      type="button"
      class="reveal-atomic mx-0.5 inline cursor-pointer bg-transparent p-0 text-blue-600 underline-offset-2 [font:inherit] hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
      :aria-label="triggerLabel"
      :aria-expanded="open"
      @click="togglePanel"
    >
      {{ label }}
    </button>
    <FloatingPanel
      :open="open"
      :anchor="trigger"
      :portal-to="portalTo"
      :label="`Citation ${label}`"
      testid="citation-panel"
      @update:open="open = $event"
    >
      <template #default="{ gripDown }">
      <div class="flex min-h-0 flex-col overflow-hidden">
        <div
          class="bg-muted/80 group flex shrink-0 cursor-move touch-none items-center justify-between px-4 py-1.5 transition-colors hover:bg-muted"
          role="separator"
          aria-label="Move this panel"
          data-testid="citation-strip"
          @pointerdown="gripDown"
        >
          <span class="flex min-w-0 items-center gap-1.5">
            <MoveIcon aria-hidden="true" class="text-muted-foreground size-3 shrink-0" data-testid="citation-move-icon" />
            <span class="font-display text-[0.7rem] tracking-[0.18em] uppercase">Citation {{ label }}</span>
          </span>
          <button
            type="button"
            class="text-muted-foreground hover:bg-background hover:text-foreground -mr-1 cursor-pointer rounded-md p-1 transition-colors focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
            aria-label="Close"
            data-testid="citation-close"
            @pointerdown.stop
            @click.stop="close"
          >
            <XIcon aria-hidden="true" class="size-3.5" />
          </button>
        </div>

        <div class="flex min-h-0 flex-col gap-2 px-4 pt-3 pb-2">
          <p
            v-if="chapter"
            class="text-muted-foreground text-xs font-medium"
            data-testid="citation-chapter"
          >{{ chapter }}</p>
          <ItemHeader
            :title="details.title"
            :kind="details.kind"
            :publication="details.source"
            :authors="details.authors"
            :date="details.date"
            :cited-for="details.claim"
            :favourite="saved"
            class="border-b-0 pb-0 shadow-none"
            @favourite="onToggleFavourite"
          >
            <template #actions>
              <div class="flex flex-nowrap items-center gap-1" data-testid="citation-actions">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                      aria-label="Show in context"
                      data-testid="citation-action-context"
                      @click="showInContext"
                    >
                      <BookOpenIcon aria-hidden="true" class="size-3.5" />
                      <span>Show in Context</span>
                    </button>
                  </TooltipTrigger>
                  <TooltipContent class="max-w-64">
                    <p class="leading-snug font-medium">{{ ACTION_LABELS.expand.label }}</p>
                    <p class="text-background/70 text-xs leading-snug">{{ ACTION_LABELS.expand.hint }}</p>
                  </TooltipContent>
                </Tooltip>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                      aria-label="Show full screen"
                      data-testid="citation-action-fullscreen"
                      @click="showFullScreen"
                    >
                      <Maximize2Icon aria-hidden="true" class="size-3.5" />
                      <span>Show Full Screen</span>
                    </button>
                  </TooltipTrigger>
                  <TooltipContent class="max-w-64">
                    <p class="leading-snug font-medium">Show full screen</p>
                    <p class="text-background/70 text-xs leading-snug">Reads the passage in a chat-width panel</p>
                  </TooltipContent>
                </Tooltip>
                <a
                  v-if="details.externalUrl"
                  :href="details.externalUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                  :aria-label="ACTION_LABELS.external.label"
                  data-testid="citation-action-original"
                >
                  <ExternalLinkIcon aria-hidden="true" class="size-3.5" />
                  <span>Show Original</span>
                </a>
                <Tooltip v-if="details.downloadUrl">
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      class="border-border bg-muted/60 hover:bg-muted inline-flex h-7 shrink-0 items-center gap-1 rounded-full border px-2 text-xs font-medium focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
                      :aria-label="downloadActionLabel(details.kind)"
                      data-testid="citation-action-download"
                      @click="requestDownload"
                    >
                      <DownloadIcon aria-hidden="true" class="size-3.5" />
                      <span>Download</span>
                    </button>
                  </TooltipTrigger>
                  <TooltipContent class="max-w-64">
                    <p class="leading-snug font-medium">{{ downloadActionLabel(details.kind) }}</p>
                    <p class="text-background/70 text-xs leading-snug">{{ ACTION_LABELS.download.hint }}</p>
                  </TooltipContent>
                </Tooltip>
              </div>
            </template>
          </ItemHeader>
        </div>

        <div v-if="hasPassage" ref="passageBlock" class="bg-popover flex min-h-0 shrink-0 flex-col border-t">
        <div
          ref="passageScroller"
          class="min-h-0 overflow-y-auto px-4"
          :style="{ height: `${passageHeight}px` }"
          data-testid="citation-passage"
        >
          <blockquote v-if="excerptParagraphs && excerptParagraphs.length > 0" class="mt-0 border-l-2 py-0 pl-3 text-sm leading-relaxed">
            <div v-if="excerptParagraphs.length > 1" class="space-y-2">
              <p
                v-for="(part, index) in excerptParagraphs"
                :key="index"
              ><span class="text-muted-foreground">{{ part.before }}</span><mark
                  v-if="part.mark !== ''"
                  class="bg-yellow-200/60 text-foreground dark:bg-yellow-500/25"
                >{{ part.mark }}</mark><span class="text-muted-foreground">{{ part.after }}</span></p>
            </div>
            <template v-else>
              <span class="text-muted-foreground">{{ excerptParagraphs[0]!.before }}</span>
              <mark
                v-if="excerptParagraphs[0]!.mark !== ''"
                class="bg-yellow-200/60 text-foreground dark:bg-yellow-500/25"
              >{{ excerptParagraphs[0]!.mark }}</mark>
              <span class="text-muted-foreground">{{ excerptParagraphs[0]!.after }}</span>
            </template>
          </blockquote>
          <blockquote v-else class="mt-0 border-l-2 py-0 pl-3 text-sm leading-relaxed italic">
            {{ details.quote }}
          </blockquote>
        </div>
        <PassageResizeHandle
          v-model:height="passageHeight"
          :min="PASSAGE_MIN"
          :max="passageMax"
          testid="citation-passage-grip"
          label="Resize the passage"
        />
        </div>
      </div>
      </template>
    </FloatingPanel>
  </TooltipProvider>

  <DownloadDialog
    :open="confirmDownload"
    :title="details.title"
    :authors="details.authors"
    :url="details.downloadUrl"
    @update:open="confirmDownload = $event"
    @confirm="confirmDownload = false; downloadFile(details.downloadUrl)"
  />
</template>
