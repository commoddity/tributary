<script setup lang="ts">
/**
 * Clicking a citation opens this panel rather than the reading sidebar.
 *
 * The reader gets enough to judge the source — publication, title, date, and its
 * own summary — and only the explicit "Show in context" button opens the sidebar.
 * Opening the sidebar on click made every citation a navigation, which is the
 * wrong default when you are deciding whether to follow one.
 */
import { computed } from 'vue'
import { ExternalLinkIcon, BookOpenIcon, DownloadIcon } from '@lucide/vue'

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import type { CitationPayload } from '@/lib/api'
import {
  ACTION_LABELS,
  citationActions,
  citationDetails,
  type CitationAction,
} from '@/lib/citation-display'

const props = defineProps<{
  citation: CitationPayload
  label: string
}>()

const emit = defineEmits<{ open: [] }>()

const details = computed(() => citationDetails(props.citation))
const actions = computed(() => citationActions(details.value))

/** A citation with nothing but a number still needs a usable accessible name. */
const triggerLabel = computed(() => {
  const parts = [details.value.source, details.value.title].filter((p) => p !== '')
  return parts.length > 0 ? `Citation ${props.label}: ${parts.join(', ')}` : `Citation ${props.label}`
})

function activate(action: CitationAction) {
  if (action === 'expand') {
    emit('open')
    return
  }
  if (details.value.url) {
    // One anchor-free path for both cases: a page opens in a new tab, a file
    // downloads. `download` is only a hint and is ignored cross-origin.
    const a = document.createElement('a')
    a.href = details.value.url
    a.rel = 'noopener noreferrer'
    if (action === 'external') {
      a.target = '_blank'
    } else {
      a.download = ''
    }
    a.click()
  }
}

const ICONS = {
  external: ExternalLinkIcon,
  download: DownloadIcon,
  expand: BookOpenIcon,
}
</script>

<template>
  <TooltipProvider>
    <Popover>
      <PopoverTrigger as-child>
        <button
          type="button"
          class="mx-0.5 inline cursor-pointer bg-transparent p-0 text-blue-600 underline-offset-2 [font:inherit] hover:underline focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:text-blue-400"
          :aria-label="triggerLabel"
        >
          {{ label }}
        </button>
      </PopoverTrigger>
      <PopoverContent
        class="w-96 max-w-[calc(100vw-2rem)] border bg-popover p-4 text-popover-foreground shadow-lg"
        align="start"
        :side-offset="6"
      >
        <div class="flex flex-col gap-3">
          <p
            v-if="details.source || details.title"
            class="text-muted-foreground text-xs tracking-wide uppercase"
          >
            <span v-if="details.source">{{ details.source }}</span>
            <span v-if="details.source && details.title"> · </span>
            <span v-if="details.title">{{ details.title }}</span>
          </p>

          <h3 v-if="details.title" class="text-sm leading-snug font-semibold">
            {{ details.title }}
          </h3>

          <p v-if="details.authors || details.date" class="text-muted-foreground text-xs">
            <span v-if="details.authors">{{ details.authors }}</span>
            <span v-if="details.authors && details.date"> · </span>
            <span v-if="details.date">{{ details.date }}</span>
          </p>

          <p v-if="details.summary" class="text-sm leading-relaxed">
            {{ details.summary }}
          </p>

          <blockquote
            v-if="details.quote"
            class="border-l-2 pl-3 text-sm leading-relaxed italic"
          >
            {{ details.quote }}
          </blockquote>

          <a
            v-if="details.url && !details.isFile"
            :href="details.url"
            target="_blank"
            rel="noopener noreferrer"
            class="text-muted-foreground truncate text-xs underline"
          >
            {{ details.url }}
          </a>

          <div class="flex items-center gap-1 pt-1">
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
              <TooltipContent>
                <p class="font-medium">{{ ACTION_LABELS[action].label }}</p>
                <p class="text-muted-foreground text-xs">{{ ACTION_LABELS[action].hint }}</p>
              </TooltipContent>
            </Tooltip>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </TooltipProvider>
</template>
