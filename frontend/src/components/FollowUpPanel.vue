<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import type { CitationPayload } from '@/lib/api'
import { methodLabel } from '@/lib/method-label'
import type { ResearchMethod, SourceOption } from '@/lib/research'
import { citedWorks, compareQuestion } from '@/components/follow-up'

/**
 * The follow-up panel. It continues a finished report, so what it holds is what the
 * next turn inherits and what it aims at — not an edit of the plan that produced the
 * report.
 *
 * Collapsed by default, because it sits under a long report and the reader's first act
 * is usually to read, not to configure. The header states the current aim so a
 * collapsed panel is not a blank one.
 */
const props = defineProps<{
  /** The report's still-open questions, offered as one-tap aims. */
  openQuestions: string[]
  /** Every citation in the thread; the compare section offers the report's works. */
  citations: CitationPayload[]
  methods?: ResearchMethod[]
  method: string
  /** Works already added to this follow-up, by title. */
  focusWorks: string[]
  /** Title-search results for the work picker. */
  sourceResults?: SourceOption[]
  busy?: boolean
  /**
   * aimLimit is how many still-open questions may be taken at once.
   *
   * A clarification answers one gap in one model call, so its limit is three.
   * Research further is a new job, so it takes every row: the panel's owner passes
   * the limit that belongs to the selected action.
   */
  aimLimit?: number
}>()

const emit = defineEmits<{
  (e: 'update:method', value: string): void
  (e: 'add-work', title: string): void
  (e: 'remove-work', title: string): void
  (e: 'search-works', query: string): void
  (e: 'start-new'): void
  /** Ticked aims changed, so the view can append them to the question. */
  (e: 'update:aims', value: string[]): void
  /** The reader asked to compare these works. */
  (e: 'compare', titles: string[]): void
  (e: 'update:focus-only', value: boolean): void
}>()

const open = ref(false)
const focusOnly = ref(false)
const aims = ref<string[]>([])
const comparePicked = ref<string[]>([])

/** aimCap is the cap for the selected action. */
const aimCap = computed(() => props.aimLimit ?? 3)

const summary = computed(() => {
  const parts: string[] = []
  if (aims.value.length > 0) parts.push(`${aims.value.length} aim${aims.value.length === 1 ? '' : 's'}`)
  if (props.focusWorks.length > 0) parts.push(`${props.focusWorks.length} work${props.focusWorks.length === 1 ? '' : 's'} added`)
  if (comparePicked.value.length > 0) parts.push(`${comparePicked.value.length} to compare`)
  return parts.length > 0 ? parts.join(' · ') : 'Answer from this report, or research further'
})

function toggleOpen() {
  open.value = !open.value
}

/** addAim ticks a still-open question, or removes it when already ticked. */
function addAim(question: string) {
  if (aims.value.includes(question)) {
    removeAim(question)
    return
  }
  if (aims.value.length >= aimCap.value) {
    return
  }
  aims.value = [...aims.value, question]
  emit('update:aims', aims.value)
}

function removeAim(question: string) {
  aims.value = aims.value.filter((q) => q !== question)
  emit('update:aims', aims.value)
}

const aimsLeft = computed(() => props.openQuestions.filter((q) => !aims.value.includes(q)))

/** toggleCompare picks a cited work for comparison. */
function toggleCompare(title: string) {
  if (comparePicked.value.includes(title)) {
    comparePicked.value = comparePicked.value.filter((t) => t !== title)
    return
  }
  comparePicked.value = [...comparePicked.value, title]
}

/**
 * compare sends Research further with the picked works named in the question.
 *
 * It reuses the compare-sources method rather than inventing a comparison mode: that
 * method already tells the planner and the writer to set sources beside each other.
 */
function compare() {
  if (comparePicked.value.length < 2) {
    return
  }
  emit('compare', comparePicked.value)
}

function setFocusOnly(value: boolean) {
  focusOnly.value = value
  emit('update:focus-only', value)
}

/** reportedWorks is the report's cited works, deduplicated, for the compare picker. */
const reportedWorks = computed(() => citedWorks(props.citations))

const compareQuestionText = computed(() => compareQuestion(comparePicked.value))
</script>

<template>
  <div class="border-border bg-muted/40 rounded-lg border" data-testid="follow-up-panel">
    <!-- The header is the collapse control and always says what the panel currently
         aims at, so a collapsed panel is not a blank one. -->
    <button
      type="button"
      class="hover:bg-muted/60 flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left disabled:cursor-not-allowed disabled:opacity-50"
      :aria-expanded="open && !busy"
      aria-controls="follow-up-panel-body"
      data-testid="follow-up-panel-toggle"
      :disabled="busy"
      @click="toggleOpen"
    >
      <ChevronDownIcon
        aria-hidden="true"
        class="size-4 shrink-0 transition-transform duration-200"
        :class="open ? '' : '-rotate-90'"
      />
      <span class="font-display text-xs tracking-[0.14em] uppercase">Continue Report</span>
      <span v-if="!open" class="text-muted-foreground truncate text-xs">{{ summary }}</span>
    </button>

    <div
      class="grid transition-[grid-template-rows,opacity] duration-200 ease-out"
      :class="open && !busy ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
    >
      <div class="overflow-hidden">
        <div id="follow-up-panel-body" class="flex flex-col gap-4 px-3 pt-1 pb-3">
          <p class="text-muted-foreground text-xs">
            This answer lands as a continuation in this thread, with no plan review.
          </p>

          <!-- Still open: added with the same chip control the work picker uses, not
               checkboxes. A list of gaps under a report is something a reader builds
               up, so it reads as "add this aim" rather than "tick every row". -->
          <div v-if="openQuestions.length > 0" class="flex flex-col gap-1">
            <p class="text-xs font-medium">Still open in the report</p>
            <div v-if="aims.length > 0" class="flex flex-wrap gap-1" data-testid="follow-up-aims">
              <span
                v-for="aim in aims"
                :key="aim"
                class="border-border bg-background flex max-w-full items-start gap-1 rounded-full border px-2 py-0.5 text-xs"
                data-testid="follow-up-aim"
              >
                <span class="line-clamp-1">{{ aim }}</span>
                <button type="button" :aria-label="`Remove aim: ${aim}`" @click="removeAim(aim)">×</button>
              </span>
            </div>
            <div v-if="aimsLeft.length > 0" class="flex flex-wrap gap-1">
              <button
                v-for="gap in aimsLeft"
                :key="gap"
                type="button"
                class="hover:bg-muted max-w-full truncate rounded-full border px-2 py-0.5 text-left text-xs disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="busy || aims.length >= aimCap"
                data-testid="follow-up-gap-add"
                @click="addAim(gap)"
              >
                + {{ gap }}
              </button>
            </div>
            <p class="text-muted-foreground text-xs">
              Answering from the report takes up to {{ aimCap }} aims. Choosing more is a new
              research question, so choose Research further.
            </p>
          </div>

          <!-- Compare: pick works the report cited and ask for agreements and
               contradictions between them. -->
          <div v-if="reportedWorks.length >= 2" class="flex flex-col gap-1" data-testid="follow-up-compare">
            <p class="text-xs font-medium">Compare cited works</p>
            <div class="flex flex-wrap gap-1">
              <button
                v-for="work in reportedWorks"
                :key="work.documentId"
                type="button"
                class="max-w-full truncate rounded-full border px-2 py-0.5 text-left text-xs"
                :class="comparePicked.includes(work.title) ? 'bg-primary text-primary-foreground border-transparent' : 'hover:bg-muted'"
                :aria-pressed="comparePicked.includes(work.title)"
                :disabled="busy"
                :data-testid="'follow-up-compare-work'"
                @click="toggleCompare(work.title)"
              >
                [{{ work.firstN }}] {{ work.title }}
              </button>
            </div>
            <button
              type="button"
              class="hover:bg-muted self-start rounded-full border px-3 py-1 text-xs"
              :disabled="comparePicked.length < 2 || busy"
              data-testid="follow-up-compare-run"
              @click="compare"
            >
              Compare {{ comparePicked.length || 'selected' }} works
            </button>
            <p v-if="comparePicked.length >= 2" class="text-muted-foreground text-xs">
              Asks research further: {{ compareQuestionText }}
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <label class="text-xs" for="follow-up-method">Method</label>
            <select
              id="follow-up-method"
              class="rounded border bg-transparent px-2 py-1 text-sm"
              :value="method"
              :disabled="busy"
              @change="emit('update:method', ($event.target as HTMLSelectElement).value)"
            >
              <option v-for="m in methods ?? []" :key="m.name" :value="m.name">
                {{ methodLabel(m.name) }}
              </option>
            </select>
            <span class="text-muted-foreground text-xs">inherited from the report</span>
          </div>

          <div class="flex flex-col gap-1">
            <input
              type="search"
              placeholder="Add a work to read"
              class="min-w-40 flex-1 rounded border bg-transparent px-2 py-1 text-sm"
              :disabled="busy"
              @input="emit('search-works', ($event.target as HTMLInputElement).value)"
            />
            <div v-if="(sourceResults ?? []).length > 0" class="flex flex-wrap gap-1">
              <button
                v-for="work in sourceResults ?? []"
                :key="work.id"
                type="button"
                class="hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                @click="emit('add-work', work.title)"
              >
                + {{ work.title }}
              </button>
            </div>
            <div v-if="focusWorks.length > 0" class="flex flex-wrap gap-1">
              <span
                v-for="work in focusWorks"
                :key="work"
                class="border-border bg-muted/40 flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs"
              >
                {{ work }}
                <button type="button" :aria-label="`Remove ${work}`" @click="emit('remove-work', work)">×</button>
              </span>
            </div>
            <!-- The scope switch: on, only the listed works are searched; off, they are
                 read as well as the corpus. -->
            <label class="mt-1 flex items-center gap-2 text-xs">
              <input
                type="checkbox"
                :checked="focusOnly"
                :disabled="busy"
                data-testid="follow-up-focus-only"
                @change="setFocusOnly(($event.target as HTMLInputElement).checked)"
              />
              Only focus on these works
            </label>
          </div>

          <button type="button" class="self-start text-xs underline" @click="emit('start-new')">
            Start a new question
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
