<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { BookOpenIcon, DownloadIcon, ExternalLinkIcon, Maximize2Icon, MoveIcon, XIcon } from '@lucide/vue'

import DownloadDialog from '@/components/DownloadDialog.vue'
import ItemHeader from '@/components/ItemHeader.vue'
import { useActiveCitation } from '@/composables/useActiveCitation'
import { useFavourites } from '@/composables/useFavourites'
import FloatingPanel from '@/components/FloatingPanel.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { getDocumentContent, type CitationPayload } from '@/lib/api'
import {
  ACTION_LABELS,
  citationDetails,
  downloadActionLabel,
} from '@/lib/citation-display'
import { resolveHighlight } from '@/lib/highlight-span'
import { splitParagraphsWithHighlight, utf16OffsetToRuneIndex, type ParagraphParts } from '@/lib/highlight'
import { measureCitationPlacement } from '@/lib/panel-placement'

const props = defineProps<{
  citation: CitationPayload
  label: string
  portalTo?: string | HTMLElement
  rightBound?: number
  columnRight?: number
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
const contextOffset = ref(0)
const contextParagraphStarts = ref<number[] | undefined>(undefined)
const contextLoaded = ref(false)

watch(
  () => [props.citation.document_id, props.citation.chunk_id, props.citation.locator] as const,
  () => {
    contextText.value = ''
    contextOffset.value = 0
    contextParagraphStarts.value = undefined
    contextLoaded.value = false
  },
)

const CONTEXT_PAD_BEFORE = 1200
const CONTEXT_MAX_CHARS = 20_000

async function loadContext() {
  const id = props.citation.document_id
  if (contextLoaded.value) return
  contextLoaded.value = true
  if (!id) return
  try {
    const locator = props.citation.locator
    const charStart = locator?.char_start
    const offset = charStart !== undefined ? Math.max(0, charStart - CONTEXT_PAD_BEFORE) : undefined
    const page = await getDocumentContent(id, {
      section: locator?.section_path?.length ? locator.section_path : undefined,
      offset,
      maxChars: CONTEXT_MAX_CHARS,
    })
    contextText.value = page.text
    contextOffset.value = page.offset
    contextParagraphStarts.value = page.paragraph_starts
  } catch {
    contextText.value = ''
    contextOffset.value = 0
    contextParagraphStarts.value = undefined
  }
}

const excerptParagraphs = computed<ParagraphParts[] | null>(() => {
  if (contextText.value === '') return null
  const text = contextText.value
  const locator = props.citation.locator
  const span = resolveHighlight({
    text,
    offset: contextOffset.value,
    quote: details.value.quote,
    charStart: locator?.char_start,
    charEnd: locator?.char_end,
  })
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

const triggerLabel = computed(() => {
  const parts = [details.value.authors, details.value.source, details.value.title].filter((p) => p !== '')
  return parts.length > 0 ? `Citation ${props.label}: ${parts.join(', ')}` : `Citation ${props.label}`
})

const open = ref(false)
const confirmDownload = ref(false)
const trigger = ref<HTMLElement | null>(null)
const measuredColumnRight = ref<number | undefined>(props.columnRight)
const measuredRightBound = ref<number | undefined>(props.rightBound)

const effectiveColumnRight = computed(() => props.columnRight ?? measuredColumnRight.value)
const effectiveRightBound = computed(() => props.rightBound ?? measuredRightBound.value)

const activeCitation = useActiveCitation()
const isActive = computed(() => open.value && activeCitation.isActive())

watch(open, (isOpen) => {
  if (isOpen) {
    if (props.rightBound === undefined || props.columnRight === undefined) {
      const placement = measureCitationPlacement(trigger.value)
      measuredColumnRight.value = placement.columnRight
      measuredRightBound.value = placement.rightBound
    }
    activeCitation.take()
    return
  }
  activeCitation.release()
})

watch(
  () => activeCitation.activeId.value,
  () => {
    if (open.value && activeCitation.isSuperseded()) {
      open.value = false
    }
  },
)

function setOpen(value: boolean) {
  open.value = value
  if (value) {
    void loadContext()
  }
}

function close() {
  open.value = false
}

function togglePanel() {
  setOpen(!open.value)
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
      class="reveal-atomic mx-0.5 inline cursor-pointer rounded p-0 text-blue-600 underline-offset-2 transition-colors [font:inherit] hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
      :class="isActive ? 'bg-blue-100 font-semibold ring-1 ring-blue-400 dark:bg-blue-500/25 dark:ring-blue-400' : ''"
      :aria-label="triggerLabel"
      :aria-expanded="open"
      data-citation-active
      @click="togglePanel"
    >
      {{ label }}
    </button>
    <FloatingPanel
      :open="open"
      :anchor="trigger"
      :portal-to="portalTo"
      :right-bound="effectiveRightBound"
      :column-right="effectiveColumnRight"
      :label="`Citation ${label}`"
      testid="citation-panel"
      @update:open="setOpen"
    >
      <template #default="{ gripDown }">
      <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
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

        <div
          class="flex shrink-0 flex-col gap-2 px-4 pt-3 pb-2"
          data-testid="citation-header"
        >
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

        <div v-if="hasPassage" class="bg-popover flex min-h-0 flex-1 flex-col border-t">
          <div
            class="min-h-0 flex-1 overflow-y-auto px-4 py-2"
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
