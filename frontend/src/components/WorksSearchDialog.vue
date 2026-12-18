<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CheckIcon, PlusIcon, SearchIcon, XIcon } from '@lucide/vue'

import InfoTip from '@/components/InfoTip.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DialogContent, DialogOverlay, DialogPortal } from 'reka-ui'
import { kindLabel, kindPillActiveClass } from '@/lib/kind-label'
import type { SourceOption } from '@/lib/research'

type KindCount = { kind: string; count: number }

const props = withDefaults(defineProps<{
  open?: boolean
  /** kinds are what the library holds, for the filter pills. */
  kinds: KindCount[]
  /** selectedKinds is the setup's media-type choice, which the filter mirrors. */
  selectedKinds: string[]
  /** works are the titles already chosen. */
  works: string[]
  sourceResults?: SourceOption[]
  searching?: boolean
  /** sourceTotal is every work the query matches, excluding the ones already chosen. */
  sourceTotal?: number
  /** sourceMatched counts every match, including works the reader already chose. */
  sourceMatched?: number
  /** perPage is how many the server puts on a page. */
  perPage?: number
  /** required is true when the method needs at least two works. */
  required?: boolean
  label?: string
  /** filterable hides the media-type pills where the scope is already fixed. */
  filterable?: boolean
}>(), {
  open: false,
  sourceResults: () => [],
  searching: false,
  sourceTotal: 0,
  sourceMatched: 0,
  perPage: 20,
  required: false,
  label: 'Works',
  filterable: true,
})

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'update:selectedKinds', kinds: string[]): void
  (e: 'add-work', work: SourceOption): void
  (e: 'remove-work', title: string): void
  /** search carries the page the reader asked for, so the parent fetches just that. */
  (e: 'search', query: string, page: number): void
}>()

/** offerable is what the library actually holds, minus the catch-all kind. */
const offerable = computed(() => props.kinds.filter((k) => k.kind !== 'other' && k.count > 0))

const query = ref('')

/** searched is the query whose results are on screen, empty before the first search.
 * Typing is not asking: a list that redraws under the cursor makes a mistyped word
 * look like an empty library. */
const searched = ref('')

/** searchedKinds is the media-type choice the results were fetched under, so a pill
 * changed afterwards can say the list is stale instead of silently misrepresenting it. */
const searchedKinds = ref<string[]>([])

const staleKinds = computed(
  () =>
    searched.value !== '' &&
    (searchedKinds.value.length !== props.selectedKinds.length ||
      searchedKinds.value.some((kind) => !props.selectedKinds.includes(kind))),
)

/** page is the page on screen. Kept here rather than in the parent so a page click
 * needs no other state to travel with it. */
const page = ref(1)

function runSearch() {
  const trimmed = query.value.trim()
  if (trimmed === '') {
    return
  }
  searched.value = trimmed
  searchedKinds.value = [...props.selectedKinds]
  // A new query is a new result set, so it starts at its first page. Leaving the page
  // where the last query left it made the pager name a page the reader was not on.
  page.value = 1
  emit('search', trimmed, 1)
}

/** shownTotal is what the pager reports: the server's count when it gave one, else the
 * page it returned. */
const shownTotal = computed(() => (props.sourceTotal > 0 ? props.sourceTotal : props.sourceResults.length))

/** totalPages is what the total implies at the server's page size. */
const totalPages = computed(() => Math.max(1, Math.ceil(shownTotal.value / Math.max(1, props.perPage))))

/** firstOnPage and lastOnPage are the 1-based bounds the footer reports. */
const firstOnPage = computed(() => (shownTotal.value === 0 ? 0 : (page.value - 1) * props.perPage + 1))
const lastOnPage = computed(() => Math.min(page.value * props.perPage, shownTotal.value))

/** rangeLabel groups the digits the way the rest of the app reports a corpus size, so a
 * five-figure total is not read as a four-figure one at a glance. */
const rangeLabel = computed(() => {
  const bounds = `${firstOnPage.value}–${lastOnPage.value} of ${shownTotal.value.toLocaleString()}`
  return totalPages.value > 1 ? `${bounds} · page ${page.value} of ${totalPages.value}` : bounds
})

function goToPage(next: number) {
  const target = Math.min(Math.max(1, next), totalPages.value)
  if (target === page.value) return
  page.value = target
  emit('search', searched.value, target)
}

/** pageNumbers is a short run around the current page, so a 150-page result set does
 * not render a hundred and fifty buttons. */
const pageNumbers = computed(() => {
  const total = totalPages.value
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)
  if (page.value <= 4) return [1, 2, 3, 4, 5, total]
  if (page.value >= total - 3) return [1, total - 4, total - 3, total - 2, total - 1, total]
  return [1, page.value - 1, page.value, page.value + 1, total]
})

watch(
  () => props.open,
  (open) => {
    if (open) return
    query.value = ''
    searched.value = ''
    searchedKinds.value = []
    page.value = 1
  },
)

/** toggleKind changes the same choice the setup panel holds, so the two never disagree. */
function toggleKind(kind: string) {
  const next = props.selectedKinds.includes(kind)
    ? props.selectedKinds.filter((k) => k !== kind)
    : [...props.selectedKinds, kind]
  emit('update:selectedKinds', next)
}
/** selectable hides a work the reader just picked, which stays in this page's payload
 * until the next search. The server excludes chosen works when it fetches, so this only
 * covers the moment between a pick and the next request. */
const selectable = computed(() => props.sourceResults.filter((s) => !props.works.includes(s.title)))

/** noMatch and allChosen tell the two empty results apart: the dialog once claimed the
 * library held nothing when every match was simply already chosen. */
const chosenEveryHit = computed(
  () => props.sourceResults.length > 0 || props.sourceMatched > 0,
)
const noMatch = computed(
  () => searched.value !== '' && selectable.value.length === 0 && !chosenEveryHit.value,
)
const allChosen = computed(
  () => searched.value !== '' && selectable.value.length === 0 && chosenEveryHit.value,
)

/** noneHeld is only a refusal when the reader can do something about it: with the
 * filter hidden, the search is not the reader's to switch on. */
const noneHeld = computed(() => props.filterable && props.selectedKinds.length === 0)

function choose(option: SourceOption) {
  emit('add-work', option)
}

function close() {
  emit('update:open', false)
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <!-- The overlay blurs what is behind it, the same treatment the sources list
           gets: the reader is choosing one work out of the library, and the page
           they came from is not part of that decision. -->
      <DialogOverlay
        class="data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 fixed inset-0 z-50 grid place-items-center overflow-y-auto bg-black/50 p-4 duration-100 data-[state=open]:backdrop-blur-sm"
        data-testid="works-dialog-overlay"
      >
        <DialogContent
          class="bg-popover text-popover-foreground ring-foreground/10 data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 relative flex max-h-[85vh] w-[min(92vw,44rem)] flex-col gap-3 rounded-xl p-0 shadow-2xl ring-1 duration-100 outline-none"
          data-testid="works-dialog"
        >
      <DialogHeader class="border-border border-b px-5 pt-4 pb-3">
        <DialogTitle>{{ required ? 'Works to compare' : label }}</DialogTitle>
        <DialogDescription>
          {{
            required
              ? 'Pick at least two works. The comparison reads these and nothing else.'
              : 'Search this library and pick works that must be included in the research.'
          }}
        </DialogDescription>
      </DialogHeader>

      <div class="flex flex-col gap-3 px-5">
        <div class="flex items-center gap-2">
          <div class="relative flex-1">
            <SearchIcon
              aria-hidden="true"
              class="text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2"
            />
            <input
              v-model="query"
              type="search"
              class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent py-2 pr-2 pl-8 text-sm"
              placeholder="Search by title, author or subject…"
              aria-label="Search works by title, author or subject"
              data-testid="works-dialog-search"
              @keydown.enter.prevent="runSearch"
            />
          </div>
          <Button
            type="button"
            size="sm"
            :disabled="query.trim() === '' || searching === true"
            data-testid="works-dialog-search-button"
            @click="runSearch"
          >
            Search
          </Button>
          <span class="text-muted-foreground shrink-0 text-xs tabular-nums" data-testid="works-dialog-count">
            {{ works.length }} chosen
          </span>
        </div>

        <div v-if="filterable" class="flex flex-wrap items-center gap-1.5" data-testid="works-dialog-kinds">
          <span class="text-muted-foreground text-xs">Media Types</span>
          <button
            v-for="kind in offerable"
            :key="kind.kind"
            type="button"
            class="rounded-full border px-2 py-0.5 text-xs transition-colors"
            :class="selectedKinds.includes(kind.kind) ? kindPillActiveClass(kind.kind) : 'bg-muted border-border'"
            :aria-pressed="selectedKinds.includes(kind.kind)"
            data-testid="works-dialog-kind-pill"
            @click="toggleKind(kind.kind)"
          >
            {{ kindLabel(kind.kind) }}
          </button>
          <!-- The filter is the research setup's own choice, not a second one: a
               reader who narrows it here narrows what the question may read. -->
          <InfoTip name="the media-type filter" side="top">
            This filter is the research setup's Media types choice. Changing it here
            changes what the question may read, so the list and the question never
            disagree.
          </InfoTip>
        </div>

        <ul v-if="works.length > 0" class="flex flex-wrap gap-1" data-testid="works-dialog-chosen">
          <li
            v-for="title in works"
            :key="title"
            class="border-border bg-background flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs"
          >
            {{ title }}
            <button
              type="button"
              :aria-label="`Remove ${title}`"
              @click="emit('remove-work', title)"
            >
              <XIcon aria-hidden="true" class="size-3" />
            </button>
          </li>
        </ul>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto px-5 pb-2" :aria-busy="searching === true">
        <p
          v-if="staleKinds"
          class="text-muted-foreground border-border mb-2 border-b pb-2 text-xs italic"
          data-testid="works-dialog-stale-kinds"
        >
          The media types changed since this search, so press Search again to see what the library
          now returns.
        </p>
        <p v-if="noneHeld" class="text-muted-foreground py-6 text-center text-sm" data-testid="works-dialog-no-kinds">
          Turn on a media type above to search.
        </p>
        <!-- A search with nothing yet on screen says it is searching; a page change keeps
             the page already shown, dimmed. Replacing it with a one-line sentence shrank
             the dialog to a third of its height and back on every page click. -->
        <p
          v-else-if="searching && selectable.length === 0"
          class="text-muted-foreground py-6 text-center text-sm"
          data-testid="works-dialog-searching"
        >
          Searching…
        </p>
        <p
          v-else-if="searched === ''"
          class="text-muted-foreground py-6 text-center text-sm"
          data-testid="works-dialog-hint"
        >
          Search by title, author or subject.
        </p>
        <p
          v-else-if="noMatch"
          class="text-muted-foreground py-6 text-center text-sm"
          data-testid="works-dialog-empty"
        >
          No work in this library matches “{{ searched }}”. It searches titles, authors and subjects.
        </p>
        <p
          v-else-if="allChosen"
          class="text-muted-foreground py-6 text-center text-sm"
          data-testid="works-dialog-all-chosen"
        >
          Every work matching “{{ searched }}” is already chosen.
        </p>
        <ul
          v-else
          class="flex flex-col gap-0.5 transition-opacity duration-150 motion-reduce:transition-none"
          :class="searching ? 'opacity-50' : 'opacity-100'"
          data-testid="works-dialog-results"
        >
          <li v-for="option in selectable" :key="option.id">
            <button
              type="button"
              class="hover:bg-muted flex w-full items-start gap-2 rounded px-2 py-1.5 text-left"
              data-testid="works-dialog-result"
              @click="choose(option)"
            >
              <PlusIcon aria-hidden="true" class="text-muted-foreground mt-1 size-3.5 shrink-0" />
              <span class="min-w-0 flex-1">
                <span class="block truncate text-sm font-medium italic">{{ option.title }}</span>
                <!-- The byline and the publication are what tell two works with the same
                     title apart, so a picker that showed only titles could not be used. -->
                <span class="text-muted-foreground block truncate text-xs">
                  <template v-if="option.authors?.length">{{ option.authors.join(', ') }}</template>
                  <template v-if="option.authors?.length && option.source_name"> · </template>
                  <template v-if="option.source_name">{{ option.source_name }}</template>
                  <template v-if="option.year"> · {{ option.year }}</template>
                  <template v-if="option.kind"> · {{ kindLabel(option.kind) }}</template>
                </span>
              </span>
              <CheckIcon
                v-if="works.includes(option.title)"
                aria-hidden="true"
                class="text-foreground mt-1 size-3.5 shrink-0"
              />
            </button>
          </li>
        </ul>
      </div>

      <!-- Paging is in the footer beside Done: it belongs to the list above it, and
           putting it there keeps the search controls at the top where they are used. -->
      <div
        v-if="shownTotal > 0"
        class="border-border flex flex-wrap items-center justify-between gap-2 border-t px-5 py-2"
        data-testid="works-dialog-pager"
      >
        <span class="text-muted-foreground text-xs tabular-nums" data-testid="works-dialog-range">
          {{ rangeLabel }}
        </span>
        <div v-if="totalPages > 1" class="flex items-center gap-1">
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="px-2"
            :disabled="page <= 1 || searching === true"
            aria-label="Previous page"
            data-testid="works-dialog-prev"
            @click="goToPage(page - 1)"
          >
            Prev
          </Button>
          <template v-for="(number, index) in pageNumbers" :key="number">
            <span
              v-if="index > 0 && number - pageNumbers[index - 1]! > 1"
              class="text-muted-foreground px-0.5 text-xs"
              aria-hidden="true"
            >…</span>
            <button
              type="button"
              class="min-w-7 rounded-md border px-1.5 py-0.5 text-xs tabular-nums transition-colors disabled:opacity-50"
              :class="number === page ? 'bg-foreground text-background border-foreground' : 'bg-muted border-border hover:bg-muted/70'"
              :aria-current="number === page ? 'page' : undefined"
              :disabled="searching === true"
              :data-testid="`works-dialog-page-${number}`"
              @click="goToPage(number)"
            >
              {{ number }}
            </button>
          </template>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="px-2"
            :disabled="page >= totalPages || searching === true"
            aria-label="Next page"
            data-testid="works-dialog-next"
            @click="goToPage(page + 1)"
          >
            Next
          </Button>
        </div>
      </div>

      <div class="border-border flex items-center justify-between gap-2 border-t px-5 py-3">
        <span class="text-muted-foreground text-xs">
          {{ required ? 'At least two works are needed to compare.' : 'These are read as well as the corpus.' }}
        </span>
        <Button type="button" variant="outline" size="sm" data-testid="works-dialog-done" @click="close">
          Done
        </Button>
      </div>
        </DialogContent>
      </DialogOverlay>
    </DialogPortal>
  </Dialog>
</template>
