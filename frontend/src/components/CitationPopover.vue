<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ExternalLinkIcon, BookOpenIcon, DownloadIcon, XIcon } from '@lucide/vue'

import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import FavouriteStar from '@/components/FavouriteStar.vue'
import { useFavourites } from '@/composables/useFavourites'
import { kindBadgeClass, kindName } from '@/lib/kind-label'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { getDocumentContent, type CitationPayload } from '@/lib/api'
import {
  ACTION_LABELS,
  citationActions,
  citationDetails,
  type CitationAction,
} from '@/lib/citation-display'
import { locate } from '@/lib/excerpt'
import { splitParagraphsWithHighlight, utf16OffsetToRuneIndex, type ParagraphParts } from '@/lib/highlight'

const props = defineProps<{
  citation: CitationPayload
  label: string
  portalTo?: string | HTMLElement
}>()

const emit = defineEmits<{ open: [] }>()

const details = computed(() => citationDetails(props.citation))
const actions = computed(() => citationActions(details.value))

const { isFavourite, toggle, busy } = useFavourites()
const citationId = computed(() => props.citation.document_id ?? null)
const saved = computed(() => isFavourite(citationId.value))
const badgeKind = computed(() => (details.value.kind ? kindName(details.value.kind) : ''))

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
    // Keep the model's quote; the excerpt is a convenience, not the citation.
    contextText.value = ''
    contextParagraphStarts.value = undefined
  }
}

/** Per-paragraph excerpt slices, preserving a highlight across breaks. */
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

/** Whether any passage text is available to show. */
const hasPassage = computed(() => excerptParagraphs.value !== null || details.value.quote !== '')

/** A citation with nothing but a number still needs a usable accessible name. */
const triggerLabel = computed(() => {
  const parts = [details.value.authors, details.value.source, details.value.title].filter((p) => p !== '')
  return parts.length > 0 ? `Citation ${props.label}: ${parts.join(', ')}` : `Citation ${props.label}`
})

function activate(action: CitationAction) {
  if (action === 'expand') {
    emit('open')
    return
  }
  const href = action === 'external' ? details.value.externalUrl : details.value.downloadUrl
  if (!href) return
  // One anchor-free path for both cases: a page opens in a new tab, a file
  // downloads. `download` is only a hint and is ignored cross-origin.
  const a = document.createElement('a')
  a.href = href
  a.rel = 'noopener noreferrer'
  if (action === 'external') {
    a.target = '_blank'
  } else {
    a.download = ''
  }
  a.click()
}

const ICONS = {
  external: ExternalLinkIcon,
  download: DownloadIcon,
  expand: BookOpenIcon,
}

/** The X must be able to close the panel, so its open state is controlled. */
const open = ref(false)
</script>

<template>
  <!-- Popover autofocus lands on the first action; ignore that so tooltips wait for hover. -->
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <Popover v-model:open="open" @update:open="(value: boolean) => value && loadContext()">
      <PopoverTrigger as-child>
        <button
          type="button"
          class="reveal-atomic mx-0.5 inline cursor-pointer bg-transparent p-0 text-blue-600 underline-offset-2 [font:inherit] hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
          :aria-label="triggerLabel"
        >
          {{ label }}
        </button>
      </PopoverTrigger>
      <!-- Frosted glass to match the sources modal, and 20% wider than the old 24rem so
           a book's paragraph reads in fewer lines. The cited passage below is the one
           region that stays opaque: translucent body text over a report is hard to read,
           and it is the part the reader opened the popover for. -->
      <PopoverContent
        class="relative flex max-h-(--reka-popover-content-available-height) w-[28.8rem] max-w-[calc(100vw-2rem)] flex-col overflow-hidden bg-popover/85 p-4 text-popover-foreground shadow-2xl backdrop-blur-2xl"
        align="start"
        :side-offset="6"
        :collision-padding="12"
        :portal-to="portalTo"
      >
        <button
          type="button"
          class="text-muted-foreground hover:bg-muted hover:text-foreground absolute top-2 right-2 rounded-md p-1 focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none"
          aria-label="Close"
          @click="open = false"
        >
          <XIcon aria-hidden="true" class="size-3.5" />
        </button>
        <div class="absolute top-9 right-2 flex flex-col items-end gap-1">
          <FavouriteStar
            compact
            :active="saved"
            :label="saved ? 'Remove from favourites' : 'Save to favourites'"
            testid="citation-favourite-toggle"
            @click="onToggleFavourite"
          />
          <ExternalLinkButton
            v-if="details.externalUrl"
            :href="details.externalUrl"
            label="Open Original"
            testid="citation-external-top"
          />
        </div>

        <!-- Metadata stays fixed at the top; only the source list scrolls, so the
             title and actions can never be scrolled out of reach. -->
        <div class="flex shrink-0 flex-col gap-2 pr-32">
          <!-- Chapter first: where the passage sits is what a reader checks
               before who published the container. -->
          <p v-if="details.sectionPath.length > 0" class="text-xs font-medium">
            <template v-for="(part, index) in details.sectionPath" :key="index">
              <span v-if="index > 0" class="text-muted-foreground" aria-hidden="true"> › </span>
              <span>{{ part }}</span>
            </template>
          </p>

          <h3 v-if="details.title" class="text-sm leading-snug font-semibold">
            {{ details.title }}
          </h3>

          <p v-if="details.authors || details.date" class="text-muted-foreground text-xs">
            <span v-if="details.authors" class="font-medium">{{ details.authors }}</span>
            <span v-if="details.authors && details.date"> · </span>
            <span v-if="details.date">{{ details.date }}</span>
          </p>

          <p v-if="details.reproducedWork" class="text-xs text-muted-foreground">
            Reproducing <span class="font-medium">{{ details.reproducedWork }}</span><span
              v-if="details.reproducedAuthors"
            >, {{ details.reproducedAuthors }}</span>
          </p>

          <p v-if="details.claim" class="text-xs text-muted-foreground" data-testid="citation-claim">
            Cited for: {{ details.claim }}
          </p>

          <p v-if="details.summary" class="text-sm leading-relaxed">
            {{ details.summary }}
          </p>
        </div>

        <!-- The cited passage in its context. This is the reason the reader opened
             the popover, so it always occupies its own scrollable region below
             the metadata rather than being a preview that may be missing.
             Opaque on purpose: it is the one block of running text in the popover, and
             the frosted surface behind it would make a paragraph harder to read. The
             negative inline margins cancel the card's padding so the opaque band runs
             the full width, instead of reading as a patch inside the glass. It must be
             able to shrink, or a long excerpt pushes the action row out of the card's max
             height and the popover clips it. -->
        <div
          v-if="hasPassage"
          class="-mx-4 mt-3 min-h-0 shrink overflow-y-auto border-border bg-popover px-4 py-3 max-h-[min(50vh,22rem)]"
          data-testid="citation-passage"
        >
          <blockquote v-if="excerptParagraphs && excerptParagraphs.length > 0" class="border-l-2 pl-3 text-sm leading-relaxed">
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
          <blockquote v-else class="border-l-2 pl-3 text-sm leading-relaxed italic">
            {{ details.quote }}
          </blockquote>
        </div>

        <p v-if="details.source || badgeKind" class="flex shrink-0 items-center gap-2 text-xs text-muted-foreground">
          <span v-if="details.source">{{ details.source }}</span>
          <span
            v-if="badgeKind"
            class="inline-flex items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium"
            :class="kindBadgeClass(details.kind)"
            data-testid="citation-kind-badge"
          >
            {{ badgeKind }}
          </span>
        </p>

        <div class="flex shrink-0 items-center gap-1 border-t pt-2">
          <Tooltip v-for="action in actions" :key="action">
            <TooltipTrigger as-child>
              <button
                type="button"
                class="hover:bg-muted focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none rounded-md p-2"
                :aria-label="ACTION_LABELS[action].label"
                @click="activate(action)"
              >
                <component :is="ICONS[action]" aria-hidden="true" class="size-4" />
              </button>
            </TooltipTrigger>
            <TooltipContent class="max-w-64">
              <p class="leading-snug font-medium">{{ ACTION_LABELS[action].label }}</p>
              <p class="text-background/70 text-xs leading-snug">{{ ACTION_LABELS[action].hint }}</p>
            </TooltipContent>
          </Tooltip>
        </div>
      </PopoverContent>
    </Popover>
  </TooltipProvider>
</template>
