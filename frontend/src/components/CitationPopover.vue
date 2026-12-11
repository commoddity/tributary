<script setup lang="ts">
/**
 * Clicking a citation opens this panel rather than the reading sidebar.
 *
 * The reader gets enough to judge the source — publication, title, date, and its
 * own summary — and only the explicit "Show in context" button opens the sidebar.
 * Opening the sidebar on click made every citation a navigation, which is the
 * wrong default when you are deciding whether to follow one.
 */
import { computed, ref, watch } from 'vue'
import { ExternalLinkIcon, BookOpenIcon, DownloadIcon, XIcon } from '@lucide/vue'

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { getDocumentContent, type CitationPayload } from '@/lib/api'
import {
  ACTION_LABELS,
  citationActions,
  citationDetails,
  type CitationAction,
} from '@/lib/citation-display'
import { excerptAround } from '@/lib/excerpt'

const props = defineProps<{
  citation: CitationPayload
  label: string
  /**
   * portalTo is where the popover's DOM goes. Defaults to `<body>`; a popover opened
   * from inside the sources modal passes the modal's own element so it stays in that
   * dialog's subtree.
   */
  portalTo?: string | HTMLElement
}>()

const emit = defineEmits<{ open: [] }>()

const details = computed(() => citationDetails(props.citation))
const actions = computed(() => citationActions(details.value))

/**
 * The quoted fragment alone can be a single clause, which tells the reader what
 * was said but not what it answered. The paragraph around it is fetched lazily
 * on first open — never on render — so a page of citations costs one request
 * per popover the reader actually opens.
 *
 * The request is silent: when it fails the popover keeps the quote it already
 * has, because a failed decoration must not look like a failed citation.
 */
const contextText = ref('')
const contextLoaded = ref(false)

watch(
  () => [props.citation.document_id, props.citation.chunk_id, props.citation.locator] as const,
  () => {
    contextText.value = ''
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
  } catch {
    // Keep the model's quote; the excerpt is a convenience, not the citation.
    contextText.value = ''
  }
}

/** The paragraph around the cited span, falling back to the quote alone. */
const excerpt = computed(() => {
  if (contextText.value === '') return null
  const parts = excerptAround(contextText.value, details.value.quote)
  // A quote the model paraphrased is not found verbatim; the surrounding text is
  // still the context the reader came for, so show it unmarked rather than
  // dropping back to the bare fragment.
  return parts
})

/** Whether any passage text is available to show. */
const hasPassage = computed(() => excerpt.value !== null || details.value.quote !== '')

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
          class="mx-0.5 inline cursor-pointer bg-transparent p-0 text-blue-600 underline-offset-2 [font:inherit] hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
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
        class="flex max-h-(--reka-popover-content-available-height) w-[28.8rem] max-w-[calc(100vw-2rem)] flex-col overflow-hidden bg-popover/85 p-4 text-popover-foreground shadow-2xl backdrop-blur-2xl"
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

        <!-- Metadata stays fixed at the top; only the source list scrolls, so the
             title and actions can never be scrolled out of reach. -->
        <div class="flex shrink-0 flex-col gap-2 pr-5">
          <!-- Publication only: repeating the title here made a book's card show
               the same words twice. -->
          <p
            v-if="details.source"
            class="text-muted-foreground text-xs tracking-wide uppercase"
          >
            {{ details.source }}
          </p>

          <h3 v-if="details.title" class="text-sm leading-snug font-semibold">
            {{ details.title }}
          </h3>

          <p v-if="details.authors || details.date" class="text-muted-foreground text-xs">
            <span v-if="details.authors" class="font-medium">{{ details.authors }}</span>
            <span v-if="details.authors && details.date"> · </span>
            <span v-if="details.date">{{ details.date }}</span>
          </p>

          <p v-if="details.kind || details.section" class="text-muted-foreground text-xs">
            <span v-if="details.kind">{{ details.kind }}</span>
            <span v-if="details.kind && details.section"> · </span>
            <span v-if="details.section">{{ details.section }}</span>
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
          <blockquote v-if="excerpt" class="border-l-2 pl-3 text-sm leading-relaxed">
            <span class="text-muted-foreground">{{ excerpt.before }}</span>
            <mark
              v-if="excerpt.mark !== ''"
              class="bg-yellow-200/60 text-foreground dark:bg-yellow-500/25"
            >{{ excerpt.mark }}</mark>
            <span class="text-muted-foreground">{{ excerpt.after }}</span>
          </blockquote>
          <blockquote v-else class="border-l-2 pl-3 text-sm leading-relaxed italic">
            {{ details.quote }}
          </blockquote>
        </div>

        <a
          v-if="details.externalUrl"
          :href="details.externalUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="text-muted-foreground shrink-0 truncate text-xs underline"
        >
          {{ details.externalUrl }}
        </a>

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
