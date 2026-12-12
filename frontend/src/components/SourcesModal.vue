<script setup lang="ts">
/**
 * The thread's sources, as a centred frosted-glass modal.
 *
 * One dialog reached from two places — the button in the composer card and the one under
 * the pinned question — because a source list is one thing.
 *
 * Three layout decisions carry the whole thing:
 *
 * - The overlay is the centring container (`grid place-items-center`), not a translated
 *   absolutely-positioned box. The generated dialog centres itself with `top-1/2
 *   left-1/2 -translate-*`, which left it sitting with its top-left corner at the middle
 *   of the screen when the translate failed to apply.
 * - The content is a flex column with a max height, and only the list scrolls. A grid
 *   with an auto row let the list push the modal past the viewport, so the last entries
 *   were cut off with no scrollbar to reach them.
 * - The surface is translucent plus a blur, which is what makes it read as glass over the
 *   report rather than as another panel.
 *
 * The list is works, not passages: a book cited from nine passages is one entry with nine
 * numbers, since a reader asking "where does this book say that" wants the book once and
 * the places in it.
 */
import { computed } from 'vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'
import CitationPopover from '@/components/CitationPopover.vue'
import { Dialog, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DialogContent, DialogOverlay, DialogPortal } from 'reka-ui'
import { XIcon } from '@lucide/vue'

const props = defineProps<{
  citations: CitationPayload[]
  /** open is the dialog's state, owned by the view so both triggers share it. */
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'open-source', citation: CitationPayload): void
}>()

const works = computed(() => citedWorks(props.citations))

const worksLabel = computed(() => {
  const n = works.value.length
  return n === 1 ? '1 work' : `${n} works`
})

/**
 * openSource opens the passage in the reading panel and closes the dialog.
 *
 * Only reached from the popover's "Show in context" action. Clicking a number shows the
 * citation in a popover over the modal instead: the reader is usually deciding whether a
 * source is worth following, and a click that navigated away from the list every time
 * made reading it a sequence of round trips. The panel opens beside the transcript, so a
 * dialog left on top of it would cover the very thing the click asked to see.
 */
function openSource(citation: CitationPayload) {
  emit('update:open', false)
  emit('open-source', citation)
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <!-- The overlay centres the card and pads it off the viewport edges, so the
           modal is never flush against the top or the sides. -->
      <DialogOverlay
        class="data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 fixed inset-0 z-50 grid place-items-center overflow-y-auto bg-black/50 p-4 duration-100 data-[state=open]:backdrop-blur-sm"
        data-testid="sources-modal-overlay"
      >
        <DialogContent
          id="sources-modal-content"
          class="bg-popover/85 text-popover-foreground ring-foreground/10 data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 relative flex max-h-[85vh] w-[min(90vw,64rem)] flex-col gap-3 rounded-xl p-6 shadow-2xl ring-1 backdrop-blur-2xl duration-100 outline-none"
          data-testid="sources-modal"
        >
          <DialogHeader>
            <DialogTitle>Sources</DialogTitle>
            <DialogDescription>
              {{ worksLabel }}, one entry each, with every passage that cites them.
            </DialogDescription>
          </DialogHeader>

          <!-- min-h-0 is what makes the scroll work: a flex child defaults to
               min-height:auto, so without it the list grows to its content and pushes the
               modal past the viewport instead of scrolling inside it. -->
          <ol
            class="-mr-2 flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pr-2"
            data-testid="sources-modal-list"
          >
            <li v-for="work in works" :key="work.title + work.byline" class="text-sm" data-testid="source-work">
              <p class="leading-snug">
                <span v-if="work.byline" class="text-muted-foreground">{{ work.byline }}. </span>
                <span class="italic">{{ work.title }}</span>
              </p>
              <div class="mt-1 flex flex-wrap gap-x-2 gap-y-1" data-testid="source-work-numbers">
                <!-- The same affordance a citation gets in the prose: a popover over
                     the list with the publication, the passage and its context. It is
                     portalled into the dialog rather than the body, because the dialog
                     hides everything outside itself from assistive technology and traps
                     focus — a body-level popover would open invisible and instantly lose
                     focus. Only "Show in context" leaves the modal. -->
                <CitationPopover
                  v-for="citation in work.citations"
                  :key="citation.n"
                  :citation="citation"
                  :label="`[${citation.n}]`"
                  portal-to="#sources-modal-content"
                  @open="openSource(citation)"
                />
              </div>
            </li>
          </ol>

          <button
            type="button"
            class="text-muted-foreground hover:text-foreground focus-visible:ring-ring absolute top-4 right-4 rounded-md p-1 focus-visible:ring-2 focus-visible:outline-none"
            aria-label="Close"
            data-testid="sources-modal-close"
            @click="emit('update:open', false)"
          >
            <XIcon aria-hidden="true" class="size-4" />
          </button>
        </DialogContent>
      </DialogOverlay>
    </DialogPortal>
  </Dialog>
</template>
