<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { SlidersHorizontalIcon, XIcon } from '@lucide/vue'

import InfoTip from '@/components/InfoTip.vue'
import MethodPicker from '@/components/MethodPicker.vue'
import WorksSearchDialog from '@/components/WorksSearchDialog.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Switch } from '@/components/ui/switch'
import { kindLabel } from '@/lib/kind-label'
import type { ResearchMethod, SourceOption } from '@/lib/research'
import { scopeSummary } from '@/lib/scope-summary'

type KindCount = { kind: string; count: number }

/** StagedScope is what Save hands the view: the whole answer, not a diff. */
export type StagedScope = {
  method: string
  selectedKinds: string[]
  includeNews: boolean
  works: string[]
  /** workKinds is each chosen work's media type, which a deselected pill can invalidate. */
  workKinds: Record<string, string>
}

/** ThreadScope is what a job was created with, for the strip in a thread. It is the
 * job's stored ceiling in the API's own field names, so nothing has to translate. */
export type ThreadScope = {
  kinds?: string[]
  include_journalism?: boolean
  published_after?: string
  published_before?: string
  range_stated?: boolean
}

const props = withDefaults(defineProps<{
  methods: ResearchMethod[]
  kinds: KindCount[]
  method: string
  selectedKinds: string[]
  includeNews: boolean
  works: string[]
  /** workKinds is each chosen work's media type, when the view knows it. */
  workKinds?: Record<string, string>
  sourceResults?: SourceOption[]
  sourceSearching?: boolean
  /** open is the view's, because an open panel disables the composer beside it. */
  open?: boolean
  /** staging collects a draft with Save and Discard; thread shows a job's own scope. */
  mode?: 'staging' | 'thread'
  /** threadScope is the job's stored ceiling, when the view has one. */
  threadScope?: ThreadScope
  /** busy disables every control while a job runs. */
  busy?: boolean
}>(), {
  mode: 'staging',
  open: false,
  busy: false,
  sourceResults: () => [],
  sourceSearching: false,
  threadScope: undefined,
  workKinds: () => ({}),
})

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'save', value: StagedScope): void
  (e: 'update:method', name: string): void
  (e: 'blocked', reason: string): void
  /** searchSources carries the kinds the dialog's filter holds, so the server can
   * confine the search rather than the client discarding hits after the fact. */
  (e: 'searchSources', query: string, kinds: string[]): void
}>()

/** expanded is the panel's own state, mirrored to `open` so a view can disable the
 * composer beside it. Both are needed: the view must know, and the panel must open
 * when mounted on its own. */
const expanded = ref(props.open)

watch(
  () => props.open,
  (open) => {
    expanded.value = open
  },
)

function setOpen(value: boolean) {
  expanded.value = value
  emit('update:open', value)
}

/** offerable is what the library actually holds, minus the catch-all kind. */
const offerable = computed(() => props.kinds.filter((k) => k.kind !== 'other' && k.count > 0))

const chosen = computed(() => props.methods.find((m) => m.name === props.method))

/** worksMode decides the wording of the works control and whether it is required. */
const worksMode = computed(() => chosen.value?.works_mode ?? '')

const staging = computed(() => props.mode === 'staging')

const draftMethod = ref(props.method)
const draftKinds = ref<string[]>([...props.selectedKinds])
const draftNews = ref(props.includeNews)
const draftWorks = ref<string[]>([...props.works])
/** draftKindsByWork remembers each picked work's media type, which a deselected
 * pill silently invalidates. Only works picked in this panel are known. */
const draftWorkKinds = ref<Record<string, string>>({ ...props.workKinds })

/** adopt copies the saved answer into the draft, which is the state Discard restores. */
function adopt() {
  draftMethod.value = props.method
  draftKinds.value = [...props.selectedKinds]
  draftNews.value = props.includeNews
  draftWorks.value = [...props.works]
  draftWorkKinds.value = { ...props.workKinds }
}

watch(
  () => [props.method, props.selectedKinds, props.includeNews, props.works, props.workKinds],
  adopt,
  { deep: true },
)

/** method is the name both modes show: a thread cannot be left without one either. */
const shownMethod = computed(() => (staging.value ? draftMethod.value : props.method))

const shownKinds = computed(() => (staging.value ? draftKinds.value : props.selectedKinds))
const shownNews = computed(() => (staging.value ? draftNews.value : props.includeNews))
const shownWorks = computed(() => (staging.value ? draftWorks.value : props.works))

const needsTwoWorks = computed(() => worksMode.value === 'filter' && shownWorks.value.length < 2)
const noKinds = computed(() => shownKinds.value.length === 0)

/** blocked is the sentence that explains a disabled save, or empty when it can save. */
const blocked = computed(() => {
  if (noKinds.value) return 'Choose at least one type of work to search.'
  if (needsTwoWorks.value) return 'Compare sources needs at least two works to compare.'
  if (shownMethod.value === '') return 'Choose a method.'
  return ''
})

/** dirty is whether the draft departs from the saved answer, which Save needs. */
const dirty = computed(
  () =>
    draftMethod.value !== props.method ||
    draftNews.value !== props.includeNews ||
    draftWorks.value.length !== props.works.length ||
    draftWorks.value.some((work) => !props.works.includes(work)) ||
    draftKinds.value.length !== props.selectedKinds.length ||
    draftKinds.value.some((kind) => !props.selectedKinds.includes(kind)),
)

/** line is the collapsed sentence: the job's scope in a thread, the saved choice at staging. */
const line = computed(() => {
  if (!staging.value) {
    return scopeSummary({
      method: props.method,
      selectedKinds: props.threadScope?.kinds ?? [],
      offerableKinds: offerable.value.map((k) => k.kind),
      includeNews: props.threadScope?.include_journalism !== false,
      works: props.works,
    })
  }
  return scopeSummary({
    method: props.method,
    selectedKinds: props.selectedKinds,
    offerableKinds: offerable.value.map((k) => k.kind),
    includeNews: props.includeNews,
    works: props.works,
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

/** sourceQuery is what the reader typed; the works dialog owns it now. */
const worksOpen = ref(false)

/** searchWorks asks the view for one search, narrowed by the kinds the reader kept. */
function searchWorks(query: string) {
  if (query.trim() !== '') emit('searchSources', query, [...shownKinds.value])
}

function addWork(option: SourceOption) {
  const title = option.title.trim()
  if (title === '' || draftWorks.value.includes(title)) return
  draftWorks.value = [...draftWorks.value, title]
  if (option.kind) {
    draftWorkKinds.value = { ...draftWorkKinds.value, [title]: option.kind }
  }
}

function removeWork(title: string) {
  draftWorks.value = draftWorks.value.filter((work) => work !== title)
  const { [title]: _gone, ...rest } = draftWorkKinds.value
  draftWorkKinds.value = rest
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

/** setKinds is the dialog's filter writing through to the setup's own choice. */
function setKinds(kinds: string[]) {
  draftKinds.value = kinds
}

watch(
  blocked,
  (reason) => emit('blocked', reason),
  { immediate: true },
)

const confirmDiscard = ref(false)

function toggleOpen() {
  if (props.busy) return
  if (expanded.value) {
    requestClose()
    return
  }
  adopt()
  setOpen(true)
}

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
    includeNews: draftNews.value,
    works: kept,
    workKinds: { ...draftWorkKinds.value },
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
    draftMethod.value = name
    return
  }
  emit('update:method', name)
}

/* The body floats over the page rather than inside the transcript's scroll box: a
   scroll container clips its overflow, so a panel placed above the strip inside
   one is cut off at the top. */
const anchorRef = ref<HTMLElement | null>(null)
const anchorRect = ref<{ left: number; width: number; fromBottom: number } | null>(null)

function measureAnchor() {
  const el = anchorRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  anchorRect.value = {
    left: rect.left,
    width: rect.width,
    fromBottom: window.innerHeight - rect.top + 6,
  }
}

const bodyRef = ref<HTMLElement | null>(null)
const bodyHeight = ref(0)

let observer: ResizeObserver | null = null

function measureBody() {
  const el = bodyRef.value
  if (el) bodyHeight.value = el.scrollHeight
}

function onViewportChange() {
  if (!expanded.value) return
  measureAnchor()
}

function stopMeasuring() {
  window.removeEventListener('resize', onViewportChange)
  window.removeEventListener('scroll', onViewportChange, true)
  observer?.disconnect()
  observer = null
}

watch(
  expanded,
  async (open) => {
    if (!open) {
      stopMeasuring()
      return
    }
    measureAnchor()
    await nextTick()
    measureBody()
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    if (typeof ResizeObserver === 'undefined') return
    observer?.disconnect()
    observer = new ResizeObserver(() => {
      measureAnchor()
      measureBody()
    })
    if (anchorRef.value) observer.observe(anchorRef.value)
    if (bodyRef.value) observer.observe(bodyRef.value)
  },
  { immediate: true },
)

onBeforeUnmount(stopMeasuring)

/** panelStyle pins the floating body above the strip, clear of the page beneath. The
 * body is a little wider than the strip and centred on it, so the header it hangs
 * from still reads as its anchor; the viewport clamps keep it on screen. */
const panelStyle = computed(() => {
  const rect = anchorRect.value
  if (!rect) return { display: 'none' }
  const width = Math.min(rect.width * 1.15, window.innerWidth - 24)
  const centred = rect.left + rect.width / 2 - width / 2
  const left = Math.max(12, Math.min(centred, window.innerWidth - width - 12))
  return {
    left: `${left}px`,
    width: `${width}px`,
    bottom: `${rect.fromBottom}px`,
  }
})
</script>

<template>
  <div class="relative" data-testid="scope-panel">
    <!-- The page behind the panel is not the page the reader is working on. A real
         overlay rather than a shadow, because only an overlay can blur what it
         covers; the dock itself is raised above it by the view while open. -->
    <Teleport to="body">
      <div
        v-if="expanded"
        class="fixed inset-0 z-30 bg-background/40 backdrop-blur-sm"
        aria-hidden="true"
        data-testid="scope-panel-overlay"
        @click="requestClose"
      />
    </Teleport>

    <!-- The strip is the composer's own top band: square at the bottom, where the
         field continues, so the two read as one box with a header. The whole band is
         the control, with an inert label so a click anywhere on it toggles. -->
    <div
      ref="anchorRef"
      class="border-border bg-muted/60 hover:bg-muted relative flex items-center gap-2 rounded-t-lg border border-b px-3 py-2 transition-colors"
      :class="busy ? 'opacity-50' : ''"
      data-testid="scope-strip"
    >
      <button
        type="button"
        class="focus-visible:ring-ring/50 absolute inset-0 rounded-t-lg focus-visible:ring-2 focus-visible:outline-none disabled:cursor-not-allowed"
        :aria-expanded="expanded"
        aria-controls="scope-panel-body"
        aria-label="Research setup"
        data-testid="scope-panel-toggle"
        :disabled="busy"
        @click="toggleOpen"
      />
      <span class="pointer-events-none flex min-w-0 flex-1 items-center gap-2">
        <SlidersHorizontalIcon
          aria-hidden="true"
          class="text-muted-foreground size-4 shrink-0"
          data-testid="scope-panel-icon"
        />
        <span class="font-display shrink-0 text-xs tracking-[0.14em] uppercase">Research setup</span>
        <span v-if="!expanded" class="text-muted-foreground truncate text-xs" data-testid="scope-panel-summary">
          {{ line }}
        </span>
      </span>
      <span v-if="!staging && expanded" class="text-muted-foreground pointer-events-none shrink-0 text-xs italic">
        set when this question was asked
      </span>
      <span class="relative z-10">
        <InfoTip name="research setup" side="top">
          These decisions are made before the question is sent and stay with it: the method
          decides what the research looks for and the shape of the report, and what the
          question may read decides which works it can cite. Nothing here is stored until
          you start a research session.
        </InfoTip>
      </span>
    </div>

    <!-- Fixed to the strip's measured rect and portalled out of every scrolling or
         clipping ancestor. Opening it covers the page instead of moving it, and a
         method switch animates the body's own height. -->
    <Teleport to="body">
      <div
        v-if="expanded"
        class="animate-in fade-in-0 slide-in-from-bottom-2 duration-200 ease-out motion-reduce:animate-none fixed z-50"
        :style="panelStyle"
        data-testid="scope-panel-float"
      >
        <div
          class="border-border bg-popover text-popover-foreground overflow-hidden rounded-lg border shadow-2xl transition-[height] duration-200 ease-out motion-reduce:transition-none"
          :style="{ height: `${bodyHeight}px` }"
        >
          <div id="scope-panel-body" ref="bodyRef" class="max-h-[70vh] overflow-y-auto">
            <!-- Sticky, so the way out is on screen however far the body is
                 scrolled: the panel can be taller than the window. -->
            <div class="border-border bg-popover sticky top-0 z-10 flex items-center justify-between gap-2 border-b px-4 py-2">
              <span class="font-display text-xs tracking-[0.14em] uppercase">Research setup</span>
              <button
                type="button"
                class="text-muted-foreground hover:text-foreground hover:bg-muted focus-visible:ring-ring/50 inline-flex size-7 items-center justify-center rounded-md focus-visible:ring-2 focus-visible:outline-none"
                aria-label="Close research setup"
                data-testid="scope-panel-close"
                @click="requestClose"
              >
                <XIcon aria-hidden="true" class="size-4" />
              </button>
            </div>
            <div class="flex flex-col gap-4 p-4">
              <!-- A thread may change the method and nothing else: the kind, news and
                   date decisions are the ceiling its job was created with, and the
                   harvest has already been reading inside it. -->
              <MethodPicker
                :methods="methods"
                :model-value="shownMethod"
                :disabled="busy || !staging"
                @update:model-value="chooseMethod"
              />

              <div class="flex flex-col gap-1.5" data-testid="scope-kinds">
                <span class="text-xs font-medium">Media types</span>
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
                    :class="toggleKindOn(kind.kind) ? 'bg-foreground text-background border-foreground' : 'bg-muted border-border'"
                    :aria-pressed="toggleKindOn(kind.kind)"
                    :disabled="busy || !staging"
                    data-testid="scope-kind-pill"
                    @click="toggleKind(kind.kind)"
                  >
                    {{ kindLabel(kind.kind) }}
                  </button>
                </div>
              </div>

              <div class="flex flex-col gap-1.5" data-testid="scope-news">
                <span class="text-xs font-medium">News outlets</span>
                <div class="flex items-start gap-2">
                  <Switch
                    id="scope-news-switch"
                    aria-label="News outlets"
                    :model-value="shownNews"
                    :disabled="busy || !staging"
                    @update:model-value="draftNews = $event"
                  />
                  <p class="text-muted-foreground text-xs">
                    Outlets marked as journalism, which report events. This does not separate a
                    paper from an opinion piece. Off drops those documents from the library.
                  </p>
                </div>
              </div>

              <div v-if="worksMode !== ''" class="flex flex-col gap-1.5" data-testid="scope-works">
                <span class="text-xs font-medium">
                  {{ worksMode === 'filter' ? 'Works to compare' : 'Include specific sources' }}
                </span>
                <p class="text-muted-foreground text-xs">
                  {{
                    worksMode === 'filter'
                      ? 'The works this comparison sets against each other. These and only these are searched.'
                      : 'Search and select works that must be included in the research.'
                  }}
                </p>
                <ul v-if="shownWorks.length > 0" class="flex flex-wrap gap-1" data-testid="scope-works-chosen">
                  <li
                    v-for="work in shownWorks"
                    :key="work"
                    class="border-border bg-background flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs"
                  >
                    {{ work }}
                    <button
                      v-if="staging"
                      type="button"
                      :aria-label="`Remove ${work}`"
                      :disabled="busy"
                      @click="removeWork(work)"
                    >
                      ×
                    </button>
                  </li>
                </ul>
                <Button
                  v-if="staging"
                  type="button"
                  variant="outline"
                  size="sm"
                  class="self-start"
                  :disabled="busy"
                  data-testid="scope-choose-works"
                  @click="worksOpen = true"
                >
                  {{ shownWorks.length > 0 ? 'Change works' : 'Choose works' }}
                </Button>
              </div>

              <p v-if="blocked !== ''" class="text-destructive text-xs" role="status" data-testid="scope-panel-blocked">
                {{ blocked }}
              </p>

              <div v-if="staging" class="border-border flex items-center justify-end gap-2 border-t pt-3">                <span v-if="dropWarning !== ''" class="text-amber-700 dark:text-amber-300 mr-auto text-xs" data-testid="scope-drop-warning">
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
          </div>
        </div>
      </div>
    </Teleport>

    <Dialog v-model:open="confirmDiscard">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Discard your research setup?</DialogTitle>
          <DialogDescription>
            The method, media types and sources you changed here are not saved. Discarding puts
            them back to what the question would use now.
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button type="button" variant="ghost" @click="confirmDiscard = false">Keep editing</Button>
          <Button type="button" variant="destructive" data-testid="scope-discard-confirm" @click="discard">
            Discard
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Search lives in its own dialog rather than in the panel: a live search that
         grows the panel moves every control below it on each keystroke. -->
    <WorksSearchDialog
      v-model:open="worksOpen"
      :kinds="kinds"
      :selected-kinds="shownKinds"
      :works="shownWorks"
      :source-results="sourceResults"
      :searching="sourceSearching"
      :required="worksMode === 'filter'"
      @update:selected-kinds="setKinds"
      @add-work="addWork"
      @remove-work="removeWork"
      @search="searchWorks"
    />
  </div>
</template>
