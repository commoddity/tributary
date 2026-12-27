<script setup lang="ts">
import { computed, ref } from 'vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks, type CitedWork } from '@/lib/citation-display'
import { roundWord } from '@/lib/continue-prompt'
import { sourceStats, type SourceKindCount } from '@/lib/source-stats'
import type { ThreadCitation } from '@/lib/thread-sources'
import CitationPopover from '@/components/CitationPopover.vue'
import WorkCard from '@/components/WorkCard.vue'
import { Dialog, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DialogContent, DialogOverlay, DialogPortal } from 'reka-ui'
import { XIcon } from '@lucide/vue'

const props = defineProps<{
  citations: ThreadCitation[]
  /** open is the dialog's state, owned by the view so both triggers share it. */
  open: boolean
  /** question is the thread's subject, shown above the stats line. */
  question?: string
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'open-source', citation: CitationPayload): void
  (e: 'open-source-fullscreen', citation: CitationPayload): void
}>()

const kind = ref<'all' | 'book' | 'article'>('all')

const tabs: { key: 'all' | 'book' | 'article'; label: string }[] = [
  { key: 'all', label: 'All' },
  { key: 'book', label: 'Books' },
  { key: 'article', label: 'Articles' },
]

const works = computed(() => citedWorks(props.citations))
const stats = computed(() => sourceStats(works.value))

type Group = { kind: string; label: string; works: CitedWork[] }

const BOOK_FIRST = ['book', 'article']

function groupRank(kind: string): number {
  const index = BOOK_FIRST.indexOf(kind)
  return index === -1 ? BOOK_FIRST.length : index
}

function groupsOf(citations: ThreadCitation[]): Group[] {
  const byKind = new Map<string, CitedWork[]>()
  for (const work of citedWorks(citations)) {
    const kind = (work.citations[0]?.kind ?? '').trim()
    const key = kind === '' ? 'other' : kind
    const bucket = byKind.get(key)
    if (bucket) {
      bucket.push(work)
    } else {
      byKind.set(key, [work])
    }
  }
  const labelOf = (kind: string) => {
    const known = stats.value.kinds.find((item) => item.kind === kind)
    return known?.label ?? (kind === 'other' ? 'Other' : kind)
  }
  return [...byKind.entries()]
    .map(([kind, groupWorks]) => ({ kind, label: labelOf(kind), works: groupWorks }))
    .sort((a, b) => groupRank(a.kind) - groupRank(b.kind))
}

function visibleOf(groups: Group[]): Group[] {
  return kind.value === 'all' ? groups : groups.filter((group) => group.kind === kind.value)
}

const groups = computed<Group[]>(() => groupsOf(props.citations))

const visibleGroups = computed(() => visibleOf(groups.value))

const showRounds = computed(() => {
  const rounds = new Set<number>()
  for (const citation of props.citations) {
    if (citation.round !== undefined && citation.round > 0) {
      rounds.add(citation.round)
    }
  }
  return rounds.size > 1
})

type RoundBlock = { round: number; label: string; groups: Group[] }

const roundBlocks = computed<RoundBlock[]>(() => {
  if (!showRounds.value) {
    return [{ round: 0, label: '', groups: visibleGroups.value }]
  }
  const byRound = new Map<number, ThreadCitation[]>()
  for (const citation of props.citations) {
    const round = citation.round ?? 1
    const bucket = byRound.get(round)
    if (bucket) {
      bucket.push(citation)
    } else {
      byRound.set(round, [citation])
    }
  }
  return [...byRound.entries()]
    .sort((a, b) => a[0] - b[0])
    .map(([round, citations]) => ({
      round,
      label: `Round ${roundWord(round)}`,
      groups: visibleOf(groupsOf(citations)),
    }))
    .filter((block) => block.groups.length > 0)
})

const worksLabel = computed(() => {
  const n = stats.value.works
  return n === 1 ? '1 work' : `${n} works`
})

function kindCountText(item: SourceKindCount): string {
  return `${item.count} ${item.label.toLowerCase()}`
}

const statsLine = computed(() => {
  const parts: string[] = [worksLabel.value]
  if (stats.value.kinds.length > 0) {
    parts.push(stats.value.kinds.map(kindCountText).join(', '))
  }
  if (stats.value.dateRange !== null) {
    const { earliest, latest } = stats.value.dateRange
    parts.push(earliest === latest ? earliest : `${earliest}–${latest}`)
  }
  if (stats.value.authors > 0) {
    parts.push(`${stats.value.authors} ${stats.value.authors === 1 ? 'author' : 'authors'}`)
  }
  return parts.join(' · ')
})

function openSource(citation: CitationPayload) {
  emit('update:open', false)
  emit('open-source', citation)
}

function openSourceFullscreen(citation: CitationPayload) {
  emit('update:open', false)
  emit('open-source-fullscreen', citation)
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <DialogOverlay
        id="sources-modal-overlay"
        class="data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 fixed inset-0 z-50 grid place-items-center overflow-y-auto bg-black/50 p-4 duration-100 data-[state=open]:backdrop-blur-sm"
        data-testid="sources-modal-overlay"
      >
        <DialogContent
          id="sources-modal-content"
          class="bg-zinc-950/55 text-zinc-100 ring-white/10 data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 relative flex max-h-[85vh] w-[min(90vw,64rem)] flex-col gap-3 rounded-xl p-6 shadow-2xl ring-1 backdrop-blur-2xl duration-100 outline-none"
          data-testid="sources-modal"
        >
          <div class="bg-popover -mx-6 -mt-6 flex shrink-0 flex-col gap-1 rounded-t-xl px-6 py-3">
            <DialogHeader data-testid="sources-modal-header">
              <p class="font-display text-[0.7rem] tracking-[0.18em] uppercase" data-testid="sources-modal-strip">Citations for:</p>
              <DialogTitle v-if="question" class="text-base leading-snug font-semibold">{{ question }}</DialogTitle>
              <DialogTitle v-else class="sr-only">Citations</DialogTitle>
              <DialogDescription class="text-zinc-400">
                <span data-testid="sources-modal-stats">{{ statsLine }}</span>
              </DialogDescription>
            </DialogHeader>
          </div>

          <div class="flex shrink-0 gap-1 border-b" role="tablist" aria-label="Citation kinds">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              type="button"
              role="tab"
              :aria-selected="kind === tab.key"
              :data-testid="`sources-modal-tab-${tab.key}`"
              class="rounded-t-md px-3 py-2 text-sm"
              :class="kind === tab.key ? 'border-b-2 border-foreground font-medium' : 'text-muted-foreground hover:text-foreground'"
              @click="kind = tab.key"
            >
              {{ tab.label }}
            </button>
          </div>

          <div class="-mr-2 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto pr-2" data-testid="sources-modal-list">
            <section
              v-for="block in roundBlocks"
              :key="block.round"
              :data-round="showRounds ? String(block.round) : undefined"
              :data-testid="showRounds ? 'sources-modal-round' : undefined"
              class="flex flex-col gap-4"
            >
              <h2
                v-if="showRounds"
                class="text-zinc-300 text-xs tracking-[0.14em] uppercase"
              >{{ block.label }}</h2>
              <section
                v-for="group in block.groups"
                :key="group.kind"
                :data-kind="group.kind"
                data-testid="sources-modal-group"
              >
                <h3 class="text-zinc-400 mb-2 text-xs tracking-[0.14em] uppercase">{{ group.label }}</h3>
                <ul class="flex flex-col gap-2">
                  <li v-for="work in group.works" :key="work.title + work.byline" data-testid="source-work">
                    <WorkCard :work="work" @open="openSource">
                      <template #passages>
                        <span class="flex flex-wrap gap-x-2 gap-y-1" data-testid="source-work-numbers">
                        <CitationPopover
                          v-for="citation in work.citations"
                          :key="citation.n"
                          :citation="citation"
                          :label="`[${citation.n}]`"
                          portal-to="#sources-modal-overlay"
                          @open="openSource(citation)"
                          @fullscreen="openSourceFullscreen(citation)"
                        />
                        </span>
                      </template>
                    </WorkCard>
                  </li>
                </ul>
              </section>
            </section>
          </div>

          <button
            type="button"
            class="text-zinc-400 hover:text-zinc-100 focus-visible:ring-ring absolute top-4 right-4 rounded-md p-1 focus-visible:ring-2 focus-visible:outline-none"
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
