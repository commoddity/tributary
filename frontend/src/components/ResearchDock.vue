<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { SlidersHorizontalIcon, XIcon } from '@lucide/vue'

import InfoTip from '@/components/InfoTip.vue'

/**
 * ResearchDock is the one strip above the composer, in whatever context the thread is
 * in: the composer's own top band, opening a blurred panel up over the page.
 */
const props = withDefaults(defineProps<{
  /** testid is the base every part of the shell is named after. */
  testid: string
  /** title is the uppercase band label, e.g. "Research setup". */
  title: string
  /** line is the collapsed summary of what the context holds. */
  line?: string
  /** help is what the ? explains. Required: a help button with nothing to say is noise. */
  help: string
  /** open is the view's, because an open panel disables the composer beside it. */
  open?: boolean
  /** busy disables the band and every control inside it. */
  busy?: boolean
  /** closable adds an X to the panel's own header row. */
  closable?: boolean
  /** keepMounted leaves the body in the tree while closed, so a typed draft survives. */
  keepMounted?: boolean
}>(), {
  line: '',
  open: false,
  busy: false,
  closable: true,
  keepMounted: false,
})

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  /** close is a request to shut the panel; the owner decides whether to ask first. */
  (e: 'close'): void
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

/** askClose lets the owner prompt before shutting; nothing in the shell knows a draft exists. */
function askClose() {
  emit('close')
}

/** toggle refuses on `busy` itself: a control that only looks disabled still fires when
 * the reader reaches it, and this one opens a panel over a running job. */
function toggle() {
  if (props.busy) return
  if (expanded.value) {
    askClose()
    return
  }
  setOpen(true)
}

/** openPanel is for the owner that wants to open this dock from elsewhere. */
function openPanel() {
  if (props.busy) return
  if (!expanded.value) setOpen(true)
}

defineExpose({ open: openPanel, close: () => setOpen(false) })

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
  <div class="relative" :data-testid="testid">
    <!-- The page behind the panel is not the page the reader is working on. A real
         overlay rather than a shadow, because only an overlay can blur what it
         covers; the dock itself is raised above it by the view while open. -->
    <div
      v-if="expanded"
      class="fixed inset-0 z-30 bg-background/40 backdrop-blur-sm"
      aria-hidden="true"
      :data-testid="`${testid}-overlay`"
      @click="askClose"
    />

    <!-- The whole band is the control: a full-area button sits under the label, and
         the label ignores the pointer so a click on any part of the strip lands on
         it. Actions are raised above it, so their own clicks never toggle the panel. -->
    <div
      ref="anchorRef"
      class="border-border bg-muted/60 hover:bg-muted relative flex items-center gap-2 rounded-t-lg border border-b px-3 py-2 transition-colors"
      :class="busy ? 'opacity-50' : ''"
      :data-testid="`${testid}-strip`"
    >
      <button
        type="button"
        class="focus-visible:ring-ring/50 absolute inset-0 rounded-t-lg focus-visible:ring-2 focus-visible:outline-none disabled:cursor-not-allowed"
        :aria-expanded="expanded"
        :aria-controls="`${testid}-body`"
        :aria-label="title"
        :data-testid="`${testid}-toggle`"
        :disabled="busy"
        @click="toggle"
      />
      <span class="pointer-events-none flex min-w-0 flex-1 items-center gap-2">
        <SlidersHorizontalIcon
          aria-hidden="true"
          class="text-muted-foreground size-4 shrink-0"
          :data-testid="`${testid}-icon`"
        />
        <span class="font-display shrink-0 text-xs tracking-[0.14em] uppercase">{{ title }}</span>
        <span
          v-if="line !== ''"
          class="text-muted-foreground truncate text-xs"
          :data-testid="`${testid}-summary`"
        >
          {{ line }}
        </span>
      </span>
      <span v-if="$slots.actions" class="relative z-10 flex shrink-0 items-center gap-2">
        <slot name="actions" />
      </span>
      <span class="relative z-10">
        <InfoTip :name="title.toLowerCase()" side="top">
          <slot name="help">{{ help }}</slot>
        </InfoTip>
      </span>
    </div>

    <!-- Fixed to the strip's measured rect. `fixed` rather than absolute because a
         scroll or overflow ancestor clips an absolute child; a fixed one is placed
         against the viewport and is not clipped. Opening it slides up from the strip
         over the page rather than moving it. -->
    <div
      v-if="expanded || keepMounted"
      class="animate-in fade-in-0 slide-in-from-bottom-2 duration-200 ease-out motion-reduce:animate-none fixed z-50"
      :class="expanded ? '' : 'hidden'"
      :style="panelStyle"
      :data-testid="`${testid}-float`"
    >
      <div
        class="border-border bg-popover text-popover-foreground overflow-hidden rounded-lg border shadow-2xl transition-[height] duration-200 ease-out motion-reduce:transition-none"
        :style="{ height: `${bodyHeight}px` }"
      >
        <div :id="`${testid}-body`" ref="bodyRef" class="max-h-[70vh] overflow-y-auto">
          <!-- Sticky, so the way out is on screen however far the body is
               scrolled: the panel can be taller than the window. -->
          <div class="border-border bg-popover sticky top-0 z-10 flex items-center justify-between gap-2 border-b px-4 py-2">
            <span class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</span>
            <button
              v-if="closable"
              type="button"
              class="text-muted-foreground hover:text-foreground hover:bg-muted focus-visible:ring-ring/50 inline-flex size-7 items-center justify-center rounded-md focus-visible:ring-2 focus-visible:outline-none"
              :aria-label="`Close ${title.toLowerCase()}`"
              :data-testid="`${testid}-close`"
              @click="askClose"
            >
              <XIcon aria-hidden="true" class="size-4" />
            </button>
          </div>
          <slot />
        </div>
      </div>
    </div>
  </div>
</template>
