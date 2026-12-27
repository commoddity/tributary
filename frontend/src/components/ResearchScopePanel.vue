<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import DateFieldButton from '@/components/DateFieldButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import MethodBadge from '@/components/MethodBadge.vue'
import MethodPicker from '@/components/MethodPicker.vue'
import ResearchDock from '@/components/ResearchDock.vue'
import ScopeWorksControl from '@/components/ScopeWorksControl.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { kindLabel, kindPillActiveClass } from '@/lib/kind-label'
import { dayOf, rangeBounds, rangeProblem } from '@/lib/date-range'
import type { Day } from '@/lib/date-range'
import type { ResearchMethod } from '@/lib/research'
import { newsModeOf, scopeSummary, type NewsMode } from '@/lib/scope-summary'

type KindCount = { kind: string; count: number }

/** StagedScope is what Save hands the view: the whole answer, not a diff. */
export type StagedScope = {
  method: string
  selectedKinds: string[]
  newsMode: NewsMode
  works: string[]
  /** workKinds is each chosen work's media type, which a deselected pill can invalidate. */
  workKinds: Record<string, string>
  /** focusOnly searches only the chosen works rather than the corpus as well. */
  focusOnly: boolean
  /** allTime is the reader leaving the period open. Present only under a method that
   * declares a stated range, which is the one case the date control is drawn. */
  allTime?: boolean
  /** publishedAfter and publishedBefore bound the period; absent under All time. */
  publishedAfter?: string
  publishedBefore?: string
}

/** ThreadScope is what a job was created with, for the strip in a thread. It is the
 * job's stored ceiling in the API's own field names, so nothing has to translate. */
export type ThreadScope = {
  kinds?: string[]
  include_journalism?: boolean
  news_mode?: string
  published_after?: string
  published_before?: string
  range_stated?: boolean
}

const props = withDefaults(defineProps<{
  methods: ResearchMethod[]
  kinds: KindCount[]
  method: string
  selectedKinds: string[]
  newsMode: NewsMode
  works: string[]
  /** workKinds is each chosen work's media type, when the view knows it. */
  workKinds?: Record<string, string>
  /** worksDraft is the view's shared works draft; when provided the sidebar and this
   * panel edit the same list and Save commits it with the rest. */
  worksDraft?: string[]
  /** workKindsDraft is the view's shared media-kind map for worksDraft. */
  workKindsDraft?: Record<string, string>
  /** focusOnly is the saved answer to whether the named works are the whole shelf. */
  focusOnly?: boolean
  /** allTime is the saved answer to the timeline's date question: no period chosen. */
  allTime?: boolean
  /** publishedAfter and publishedBefore are the saved period's bounds, ISO 8601. */
  publishedAfter?: string
  publishedBefore?: string
  /** open is the view's, because an open panel disables the composer beside it. */
  open?: boolean
  /** staging collects a draft with Save and Discard; thread shows a job's own scope. */
  mode?: 'staging' | 'thread'
  /** threadScope is the job's stored ceiling, when the view has one. */
  threadScope?: ThreadScope
  /** busy disables every control while a job runs. */
  busy?: boolean
  /** journalismCount is how many documents the corpus marks as journalism. */
  journalismCount?: number
  /** lineInFooter says the owner renders the summary beside the action instead, so this
   * panel does not draw it under the title as well. */
  lineInFooter?: boolean
  /** reserveRight is the right sidebar width the floating panel must stay left of. */
  reserveRight?: number
}>(), {
  mode: 'staging',
  open: false,
  busy: false,
  lineInFooter: false,
  reserveRight: 0,
  threadScope: undefined,
  workKinds: () => ({}),
  worksDraft: undefined,
  workKindsDraft: undefined,
  focusOnly: false,
  allTime: true,
  publishedAfter: '',
  publishedBefore: '',
  journalismCount: -1,
})

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'save', value: StagedScope): void
  (e: 'update:method', name: string): void
  (e: 'blocked', reason: string): void
  /** line is the collapsed sentence, so an owner that shows it beside the action reads
   * the same string rather than recomputing it and drifting. */
  (e: 'line', value: string): void
  /** browseSources asks the view to open the right-side Search/Browse panel for setup. */
  (e: 'browseSources'): void
  /** worksDraft carries the panel's staged works choices so the sidebar and the setup
   * panel can hold one draft. */
  (e: 'update:worksDraft', works: string[]): void
  (e: 'update:workKindsDraft', kinds: Record<string, string>): void
}>()

/** expanded is the panel's own state, mirrored to `open` so a view can disable the
 * composer beside it. Both are needed: the view must know, and the panel must open
 * when mounted on its own. */
const expanded = ref(props.open)

/** PANEL_HEIGHT is the tallest of the three methods' controls plus the header. */
const PANEL_HEIGHT = 608

const HELP =
  'These decisions are made before the question is sent and stay with it: the method ' +
  'decides what the research looks for and the shape of the report, and what the ' +
  'question may read decides which works it can cite. Nothing here is stored until ' +
  'you start a research session.'

watch(
  () => [props.open, props.journalismCount] as const,
  ([open]) => {
    expanded.value = open
    if (props.journalismCount === 0 && draftNews.value !== 'all') {
      draftNews.value = 'all'
    }
  },
)

function setOpen(value: boolean) {
  if (value && !expanded.value) {
    // A fresh look at the saved answer, never the draft a previous visit left.
    adopt()
  }
  expanded.value = value
  emit('update:open', value)
}

/** offerable is what the library actually holds, minus the catch-all kind. */
const offerable = computed(() => props.kinds.filter((k) => k.kind !== 'other' && k.count > 0))

/** methodName is the method the panel is showing: the draft while staging, the job's in a thread. */
const staging = computed(() => props.mode === 'staging')

const methodName = computed(() => (staging.value ? draftMethod.value : props.method))

const chosen = computed(() => props.methods.find((m) => m.name === methodName.value))

/** worksMode decides the wording of the works control and whether it is required. */
const worksMode = computed(() => chosen.value?.works_mode ?? '')

/** worksFirst places the control under the method, which a comparison's works
 * deserve and a survey's optional extras do not. */
const worksFirst = computed(() => worksMode.value === 'filter')

/** primaryIsWorks and primaryIsRange name which control the method's question turns on,
 * so the panel can put it directly under the method as an accent card. */
const primaryIsWorks = computed(() => worksMode.value !== '' && worksFirst.value)
const primaryIsRange = computed(() => needsRange.value && !primaryIsWorks.value)

/** requiredCaption is the sentence the server declares for this method, or empty. */
const requiredCaption = computed(() => (staging.value ? (chosen.value?.requirement ?? '') : ''))

/** requiredUnmet is whether the accent card's input is what blocks Save right now. */
const requiredUnmet = computed(() => {
  if (primaryIsWorks.value && staging.value) return needsTwoWorks.value
  if (primaryIsRange.value && staging.value) return rangeBlocked.value !== ''
  return false
})

const draftMethod = ref(props.method)
const draftKinds = ref<string[]>([...props.selectedKinds])
const draftNews = ref<NewsMode>(props.newsMode)
const localWorks = ref<string[]>([...props.works])
/** localWorkKinds remembers each picked work's media type, which a deselected
 * pill silently invalidates. Only works picked in this panel are known. */
const localWorkKinds = ref<Record<string, string>>({ ...props.workKinds })
/** draftWorks reads the view's shared draft when the owner supplies it, so picks
 * from the sidebar land here too, and falls back to the local draft on its own. */
const draftWorks = computed<string[]>({
  get: () => props.worksDraft ?? localWorks.value,
  set: (next) => {
    if (props.worksDraft !== undefined) {
      emit('update:worksDraft', next)
      return
    }
    localWorks.value = next
  },
})
const draftWorkKinds = computed<Record<string, string>>({
  get: () => props.workKindsDraft ?? localWorkKinds.value,
  set: (next) => {
    if (props.workKindsDraft !== undefined) {
      emit('update:workKindsDraft', next)
      return
    }
    localWorkKinds.value = next
  },
})
/** draftFocusOnly is whether the chosen works are the whole shelf rather than an
 * addition to it. The difference is the search's reach, so it is the reader's answer
 * and not a property of the method. */
const draftFocusOnly = ref(props.focusOnly)
/** draftAllTime is the timeline's default: the reader has not narrowed the period. */
const draftAllTime = ref(props.allTime)
/** shallowRef, because a CalendarDate is a class: `ref` would deep-unwrap it into a
 * proxy type and lose the methods `compare` and `toString` the range check needs. */
const draftFrom = shallowRef<Day | null>(dayOf(props.publishedAfter))
const draftTo = shallowRef<Day | null>(dayOf(props.publishedBefore))

/** needsRange is true under a method that declares a stated range. It reads the draft's
 * method, so the date control appears the moment the reader picks a timeline. */
const needsRange = computed(
  () =>
    props.methods.find((m) => m.name === (staging.value ? draftMethod.value : props.method))
      ?.needs_range === true,
)


/** shownAllTime is the switch's position: the draft while staging, the job's answer in a thread. */
const shownAllTime = computed(() => (staging.value ? draftAllTime.value : props.allTime))

/** rangeBlocked is the sentence that holds Save while a period is half-chosen. */
const rangeBlocked = computed(() => {
  if (!needsRange.value || draftAllTime.value) return ''
  return rangeProblem(draftFrom.value, draftTo.value)
})

/** adopt copies the saved answer into the draft, which is the state Discard restores. */
function adopt() {
  draftMethod.value = props.method
  draftKinds.value = [...props.selectedKinds]
  draftNews.value = props.journalismCount === 0 ? 'all' : props.newsMode
  localWorks.value = [...props.works]
  localWorkKinds.value = { ...props.workKinds }
  draftFocusOnly.value = props.focusOnly
  draftAllTime.value = props.allTime
  draftFrom.value = dayOf(props.publishedAfter)
  draftTo.value = dayOf(props.publishedBefore)
  if (props.worksDraft !== undefined) emit('update:worksDraft', [...props.works])
  if (props.workKindsDraft !== undefined) emit('update:workKindsDraft', { ...props.workKinds })
}

watch(
  () => [
    props.method,
    props.selectedKinds,
    props.newsMode,
    props.works,
    props.workKinds,
    props.focusOnly,
    props.allTime,
    props.publishedAfter,
    props.publishedBefore,
  ],
  adopt,
  { deep: true },
)

/** journalismCount is the corpus's journalism tally from the panel props. */
const journalismCount = computed(() => props.journalismCount)

/** method is the name both modes show: a thread cannot be left without one either. */
const shownMethod = computed(() => (staging.value ? draftMethod.value : props.method))

const shownKinds = computed(() => (staging.value ? draftKinds.value : props.selectedKinds))
const shownNews = computed(() => (staging.value ? draftNews.value : props.newsMode))
const shownWorks = computed(() => (staging.value ? draftWorks.value : props.works))

const needsTwoWorks = computed(() => worksMode.value === 'filter' && shownWorks.value.length < 2)
const noKinds = computed(() => shownKinds.value.length === 0)

/**
 * newsDisabled is true when every selected kind is a book: a book cannot be news.
 */
const newsDisabled = computed(
  () =>
    (shownKinds.value.length > 0 && shownKinds.value.every((kind) => kind === 'book')) ||
    props.journalismCount === 0,
)

/** sentNews is the mode the request carries: all, unless a book-only choice or an
 * empty journalism set disabled it. */
const sentNews = computed<NewsMode>(() => (newsDisabled.value ? 'all' : shownNews.value))

/** blocked is the sentence that explains a disabled save, or empty when it can save. */
const blocked = computed(() => {
  if (noKinds.value) return 'Choose at least one type of work to search.'
  if (needsTwoWorks.value) return 'Compare sources needs at least two works to compare.'
  if (shownMethod.value === '') return 'Choose a method.'
  if (rangeBlocked.value !== '') return rangeBlocked.value
  return ''
})

/** dirty is whether the draft departs from the saved answer, which Save needs. */
const dirty = computed(
  () =>
    draftMethod.value !== props.method ||
    draftNews.value !== props.newsMode ||
    draftFocusOnly.value !== props.focusOnly ||
    draftAllTime.value !== props.allTime ||
    (draftFrom.value?.toString() ?? '') !== (dayOf(props.publishedAfter)?.toString() ?? '') ||
    (draftTo.value?.toString() ?? '') !== (dayOf(props.publishedBefore)?.toString() ?? '') ||
    draftWorks.value.length !== props.works.length ||
    draftWorks.value.some((work) => !props.works.includes(work)) ||
    draftKinds.value.length !== props.selectedKinds.length ||
    draftKinds.value.some((kind) => !props.selectedKinds.includes(kind)),
)

/** sentPeriod is the bounds the request carries, empty under All time or a half answer. */
const sentPeriod = computed<{ after: string; before: string } | null>(() => {
  if (!needsRange.value || draftAllTime.value) return null
  if (rangeProblem(draftFrom.value, draftTo.value) !== '') return null
  return rangeBounds(draftFrom.value!, draftTo.value!)
})

/** line is the collapsed sentence: the job's scope in a thread, the saved choice at staging.
 * The method is its own badge beside the title, so the sentence never repeats it. */
const line = computed(() => {
  if (!staging.value) {
    return scopeSummary({
      selectedKinds: props.threadScope?.kinds ?? [],
      offerableKinds: offerable.value.map((k) => k.kind),
      newsMode: newsModeOf(props.threadScope ?? {}),
      works: props.works,
    })
  }
  return scopeSummary({
    selectedKinds: props.selectedKinds,
    offerableKinds: offerable.value.map((k) => k.kind),
    newsMode: props.newsMode,
    works: props.works,
    focusOnly: props.focusOnly,
    from: dayOf(props.publishedAfter),
    to: dayOf(props.publishedBefore),
  })
})

function toggleKind(kind: string) {
  draftKinds.value = draftKinds.value.includes(kind)
    ? draftKinds.value.filter((k) => k !== kind)
    : [...draftKinds.value, kind]
}

function toggleKindOn(kind: string): boolean {
  return shownKinds.value.includes(kind)
}

/** kindsStatus names the pills that are on, in the reader's own order, or is empty
 * when nothing is selected because the blocked sentence already says what to do. */
const kindsStatus = computed(() => {
  const held = offerable.value.filter((kind) => shownKinds.value.includes(kind.kind))
  if (held.length === 0) return ''
  if (offerable.value.length > 0 && held.length === offerable.value.length) {
    return 'All media types'
  }
  const labels = held.map((kind) => kindLabel(kind.kind))
  if (labels.length === 1) return `${labels[0]} only`
  return labels.join(', ')
})

/** openBrowse asks the view to open the right-side Search/Browse panel for setup. */
function openBrowse() {
  emit('browseSources')
}

/**
 * droppedByKind names the chosen works a deselected media type would take away.
 * The search confines itself to the selected kinds, so such a work can never be read.
 */
const droppedByKind = computed(() => {
  const held = new Set(shownKinds.value)
  return shownWorks.value.filter((title) => {
    const kind = draftWorkKinds.value[title]
    return kind !== undefined && !held.has(kind)
  })
})

/** droppedKinds are the media types those works belong to, in the reader's pill order. */
const droppedKinds = computed(() => {
  const seen = new Set<string>()
  const out: string[] = []
  for (const title of droppedByKind.value) {
    const kind = draftWorkKinds.value[title]
    if (kind !== undefined && !seen.has(kind)) {
      seen.add(kind)
      out.push(kind)
    }
  }
  return out
})

/** dropWarning is the sentence beside "Unsaved changes", empty when nothing is at risk. */
const dropWarning = computed(() => {
  if (droppedByKind.value.length === 0) return ''
  const held = droppedKinds.value.map(kindLabel)
  const types = held.length === 1 ? held[0] : held.join(' and ')
  const noun = droppedByKind.value.length === 1 ? 'work' : 'works'
  return `${droppedByKind.value.length} chosen ${noun} will be removed: ${types} are deselected.`
})

watch(
  blocked,
  (reason) => emit('blocked', reason),
  { immediate: true },
)

const confirmDiscard = ref(false)

/** requestClose asks before dropping a draft; with nothing staged it simply closes. */
function requestClose() {
  if (staging.value && dirty.value) {
    confirmDiscard.value = true
    return
  }
  setOpen(false)
}

function save() {
  if (blocked.value !== '') return
  // A work of a deselected media type cannot be read, so saving drops it rather
  // than sending a work the search will never return. The warning said so first.
  const kept = draftWorks.value.filter((title) => !droppedByKind.value.includes(title))
  emit('save', {
    method: draftMethod.value,
    selectedKinds: [...draftKinds.value],
    // A book-only choice cannot read news either way, so the value is left at all
    // rather than stored as a filter that does nothing.
    newsMode: sentNews.value,
    works: kept,
    workKinds: { ...draftWorkKinds.value },
    // Confining an empty shelf is not a narrower question, it is no question.
    focusOnly: kept.length > 0 && draftFocusOnly.value,
    ...(needsRange.value
      ? {
          allTime: draftAllTime.value,
          publishedAfter: sentPeriod.value?.after,
          publishedBefore: sentPeriod.value?.before,
        }
      : {}),
  })
  setOpen(false)
}

function discard() {
  confirmDiscard.value = false
  adopt()
  setOpen(false)
}

/** chooseMethod routes the picker: a draft while staging, the view's staged method in a thread. */
function chooseMethod(name: string) {
  if (staging.value) {
    if (name !== draftMethod.value) {
      draftWorks.value = []
      draftWorkKinds.value = {}
      draftFocusOnly.value = false
    }
    draftMethod.value = name
    return
  }
  emit('update:method', name)
}

</script>

<template>
  <ResearchDock
    :open="expanded"
    testid="scope-panel"
    title="Research setup"
    :line="line"
    :busy="busy"
    :help="HELP"
    :external-line="lineInFooter"
    :fixed-height="PANEL_HEIGHT"
    :reserve-right="reserveRight"
    @update:open="setOpen"
    @close="requestClose"
  >
    <!-- The draft's method while staging, the job's in a thread: a chip naming the
         method the reader replaced would be a lie about the question they are asking. -->
    <template #label>
      <MethodBadge :name="shownMethod" testid="scope-panel-method-label" />
    </template>

    <!-- Grown to the panel's own height with the action row at the foot: the panel is one
         size for every method, so a short method would otherwise leave the Save row
         floating in the middle of empty space. -->
    <div class="flex flex-1 flex-col gap-4 p-4">
      <!-- A thread may change the method and nothing else: the kind, news and
           date decisions are the ceiling its job was created with, and the
           harvest has already been reading inside it. -->
      <MethodPicker
        :methods="methods"
        :model-value="shownMethod"
        :disabled="busy || !staging"
        @update:model-value="chooseMethod"
      />

      <!-- The date control belongs only to a method that declares a stated range. It
           stays visible in a thread, disabled, because a period is part of the job's
           ceiling rather than something a later turn may widen. -->
      <div
        v-if="primaryIsRange"
        class="border-border bg-muted/40 flex flex-col gap-2 rounded-lg border border-l-2 border-l-foreground/60 p-3"
        :class="requiredUnmet ? 'border-l-destructive' : ''"
        data-testid="scope-required"
      >
        <p v-if="requiredCaption !== ''" class="text-muted-foreground text-xs italic" data-testid="scope-required-caption">
          {{ requiredCaption }}
        </p>
        <div class="flex flex-col gap-1.5" data-testid="scope-range">
          <div class="flex items-center gap-2">
            <Switch
              id="scope-all-time"
              :model-value="shownAllTime"
              :disabled="busy || !staging"
              data-testid="scope-all-time"
              @update:model-value="draftAllTime = $event === true"
            />
            <label for="scope-all-time" class="text-xs font-medium" data-testid="scope-all-time-label">
              All time
            </label>
          </div>
          <p class="text-muted-foreground text-xs" data-testid="scope-range-hint">
            <template v-if="shownAllTime">
              Every year the library holds is searched, and the plan names the periods it
              finds rather than the ones you asked for.
            </template>
            <template v-else>
              Only works published inside the period are searched, so the plan's periods
              come from the years you name.
            </template>
          </p>
          <div v-if="!shownAllTime" class="flex flex-wrap items-end gap-2">
            <DateFieldButton
              label="From"
              testid="scope-range-from"
              :value="staging ? draftFrom : dayOf(props.publishedAfter)"
              :disabled="busy || !staging"
              @update:value="draftFrom = $event"
            />
            <DateFieldButton
              label="To"
              testid="scope-range-to"
              :value="staging ? draftTo : dayOf(props.publishedBefore)"
              :disabled="busy || !staging"
              @update:value="draftTo = $event"
            />
          </div>
        </div>
      </div>

      <!-- The method's own required input sits directly under the method, as an accent card:
           a comparison's works are the question, and a timeline's period is what orders it.
           A survey's extra sources are a footnote and stay last. One component, placed
           twice, because the two are the same control and must not drift apart. -->
      <div
        v-if="primaryIsWorks"
        class="border-border bg-muted/40 flex flex-col gap-2 rounded-lg border border-l-2 border-l-foreground/60 p-3"
        :class="requiredUnmet ? 'border-l-destructive' : ''"
        data-testid="scope-required"
      >
        <p v-if="requiredCaption !== ''" class="text-muted-foreground text-xs italic" data-testid="scope-required-caption">
          {{ requiredCaption }}
        </p>
        <ScopeWorksControl
          :mode="worksMode"
          :works="shownWorks"
          :staging="staging"
          :focus-only="draftFocusOnly"
          :busy="busy"
          @update:works="draftWorks = $event"
          @update:focus-only="draftFocusOnly = $event"
          @choose="openBrowse"
        />
      </div>

      <div class="flex flex-col gap-1.5" data-testid="scope-kinds">
        <span class="text-xs font-medium">Media Types</span>
        <p class="text-muted-foreground text-xs">
          What media types to include in the research. Deselected media types will be
          excluded.
        </p>
        <div class="flex flex-wrap gap-1">
          <button
            v-for="kind in offerable"
            :key="kind.kind"
            type="button"
            class="rounded-full border px-2 py-0.5 text-xs transition-colors disabled:opacity-50"
            :class="toggleKindOn(kind.kind) ? kindPillActiveClass(kind.kind) : 'bg-muted border-border'"
            :aria-pressed="toggleKindOn(kind.kind)"
            :disabled="busy || !staging"
            data-testid="scope-kind-pill"
            @click="toggleKind(kind.kind)"
          >
            {{ kindLabel(kind.kind) }}
          </button>
        </div>
        <!-- Read as the pills change, not on Save: the reader is choosing, and a row
             that only updated afterwards would be a receipt rather than a state. -->
        <p
          v-if="kindsStatus !== ''"
          class="text-muted-foreground text-xs"
          aria-live="polite"
          data-testid="scope-kinds-status"
        >
          {{ kindsStatus }}
        </p>
      </div>

      <div class="flex flex-col gap-1.5" data-testid="scope-news">
        <label class="text-xs font-medium" for="scope-news-mode">News outlets</label>
        <div class="relative w-1/2" data-testid="scope-news-field">
          <select
            id="scope-news-mode"
            class="border-input focus-visible:border-ring w-full appearance-none rounded-md border bg-transparent py-1.5 pr-10 pl-2 text-sm disabled:cursor-not-allowed disabled:opacity-50"
            :value="shownNews"
            :disabled="busy || !staging || newsDisabled"
            data-testid="scope-news-select"
            @change="draftNews = ($event.target as HTMLSelectElement).value as NewsMode"
          >
            <option value="all">All</option>
            <option value="only">News only</option>
            <option value="exclude">Exclude News</option>
          </select>
          <ChevronDownIcon
            aria-hidden="true"
            class="text-muted-foreground pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2"
            data-testid="scope-news-chevron"
          />
        </div>
        <!-- One sentence that answers the choice just made, so the control explains
             itself rather than relying on the reader to infer it from a label. -->
        <p class="text-muted-foreground text-xs" data-testid="scope-news-hint">
          <template v-if="journalismCount === 0">
            No documents in this library are marked as journalism, so there is no news
            subset to choose from.
          </template>
          <template v-else-if="newsDisabled">
            Every media type you chose is Books, and a book cannot be news, so this
            choice does not apply and is left out of the question.
          </template>
          <template v-else-if="shownNews === 'only'">
            Reads only the outlets marked as journalism, which report events. A paper
            and an opinion piece in the same outlet are treated alike.
          </template>
          <template v-else-if="shownNews === 'exclude'">
            Drops every outlet marked as journalism, leaving books, journals and other
            documents. This does not separate a paper from an opinion piece.
          </template>
          <template v-else>
            Every outlet the library holds is searched, including those marked as
            journalism.
          </template>
        </p>
      </div>

      <ScopeWorksControl
        v-if="worksMode !== '' && !worksFirst"
        :mode="worksMode"
        :works="shownWorks"
        :staging="staging"
        :focus-only="draftFocusOnly"
        :busy="busy"
        @update:works="draftWorks = $event"
        @update:focus-only="draftFocusOnly = $event"
        @choose="openBrowse"
      />

      <p v-if="blocked !== ''" class="text-destructive text-xs" role="status" data-testid="scope-panel-blocked">
        {{ blocked }}
      </p>

      <!-- Pushed to the foot of the panel: the panel's height is the same for every
           method, and a short method leaves the space between the controls and this row
           rather than under it. Sticky, so on a window too short for the longest method
           the action stays reachable while the controls scroll, as the header does. -->
      <div
        v-if="staging"
        class="border-border bg-popover sticky bottom-0 mt-auto flex items-center justify-end gap-2 border-t pt-3"
      >
        <span v-if="dropWarning !== ''" class="text-amber-700 dark:text-amber-300 mr-auto text-xs" data-testid="scope-drop-warning">
          {{ dropWarning }}
        </span>
        <span v-else-if="dirty" class="text-muted-foreground mr-auto text-xs italic" data-testid="scope-dirty">
          Unsaved changes
        </span>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          data-testid="scope-discard"
          @click="requestClose"
        >
          Discard
        </Button>
        <Button
          type="button"
          size="sm"
          :disabled="!dirty || blocked !== '' || busy"
          data-testid="scope-save"
          @click="save"
        >
          Save
        </Button>
      </div>
    </div>

    <ConfirmDialog
      v-model:open="confirmDiscard"
      title="Discard your research setup?"
      description="The method, media types and sources you changed here are not saved. Discarding puts them back to what the question would use now."
      confirm-label="Discard"
      cancel-label="Keep editing"
      destructive
      confirm-testid="scope-discard-confirm"
      @confirm="discard"
    />
  </ResearchDock>
</template>
