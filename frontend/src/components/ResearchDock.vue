<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { SlidersHorizontalIcon, XIcon } from '@lucide/vue'

import InfoTip from '@/components/InfoTip.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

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
  /** disabled locks the strip shut with a tooltip saying why. */
  disabled?: boolean
  /** disabledTip is the tooltip shown when disabled is true. */
  disabledTip?: string
  /** closable adds an X to the panel's own header row. */
  closable?: boolean
  /** keepMounted leaves the body in the tree while closed, so a typed draft survives. */
  keepMounted?: boolean
  /** attached says the band sits on a prompt box below it; a band alone is a card. */
  attached?: boolean
  /** externalLine says the owner renders the summary itself from the emitted line, so
   * this component does not draw it twice. */
  externalLine?: boolean
  /** fixedHeight pins the panel to one height rather than sizing it to its content, so
   * switching method cannot move a control under the reader's cursor. */
  fixedHeight?: number
  /** reserveRight is the right sidebar width the floating body must stay left of. */
  reserveRight?: number
}>(), {
  line: '',
  open: false,
  busy: false,
  disabled: false,
  disabledTip: '',
  closable: true,
  keepMounted: false,
  attached: true,
  externalLine: false,
  fixedHeight: 0,
  reserveRight: 0,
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

/** toggle refuses on `busy` or `disabled` itself: a control that only looks disabled still fires when
 * the reader reaches it, and this one opens a panel over a running job. */
function toggle() {
  if (props.busy || props.disabled) return
  if (expanded.value) {
    askClose()
    return
  }
  setOpen(true)
}

/** openPanel is for the owner that wants to open this dock from elsewhere. */
function openPanel() {
  if (props.busy || props.disabled) return
  if (!expanded.value) setOpen(true)
}

defineExpose({ open: openPanel, close: () => setOpen(false) })

/* The body floats over the page rather than inside the transcript's scroll box: a
   scroll container clips its overflow, so a panel placed above the strip inside
   one is cut off at the top. */
const anchorRef = ref<HTMLElement | null>(null)
const anchorRect = ref<{
  left: number
  width: number
  fromBottom: number
  above: number
  available: number
} | null>(null)

/** minPanelHeight is the floor a short viewport leaves the panel: below it the header
 * would scroll out of reach and the panel would be a line of text. */
const minPanelHeight = 160
/** headerGap is the breathing room kept under the app header's bottom edge. */
const headerGap = 12

function measureAnchor() {
  const el = anchorRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const chrome = chromeBottom()
  anchorRect.value = {
    left: rect.left,
    width: rect.width,
    fromBottom: window.innerHeight - rect.top + 6,
    above: Math.max(minPanelHeight, rect.top - chrome - headerGap),
    // The window's own room, not the room above the strip: measured from the strip
    // alone, a fixed-height panel opened near the foot of a short window scrolled its
    // own content instead of using the space above the header.
    available: Math.max(minPanelHeight, window.innerHeight - chrome - headerGap * 2),
  }
}

/** chromeBottom is the floating right capsule's lower edge: the panel hangs below
 * it and never over it, so the chrome stays crisp and its controls stay reachable. */
function chromeBottom(): number {
  const capsule = document.querySelector('[data-testid="app-chrome-right"]')
  if (!(capsule instanceof HTMLElement)) return 0
  return capsule.getBoundingClientRect().bottom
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

let observer: ResizeObserver | null = null

watch(
  expanded,
  async (open) => {
    if (!open) {
      stopMeasuring()
      return
    }
    measureAnchor()
    await nextTick()
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    if (typeof ResizeObserver === 'undefined') return
    observer?.disconnect()
    observer = new ResizeObserver(() => measureAnchor())
    if (anchorRef.value) observer.observe(anchorRef.value)
  },
  { immediate: true },
)

// `immediate` runs during setup, when the strip is not in the tree yet and there is
// nothing to measure. A dock mounted already open would then never be placed at all.
onMounted(() => {
  if (expanded.value) measureAnchor()
})

onBeforeUnmount(stopMeasuring)

function reservedRight(): number {
  if (props.reserveRight !== undefined && props.reserveRight > 0) return props.reserveRight
  const anchor = anchorRef.value
  if (!anchor) return 0
  const raw = getComputedStyle(anchor).getPropertyValue('--continue-overlay-right').trim()
  const parsed = Number.parseFloat(raw)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
}

/** panelStyle pins the floating body. A fixed height is centred below the header, not
 * hung off the strip: the strip moves with the page, so the panel would too. */
const panelStyle = computed(() => {
  const rect = anchorRect.value
  if (!rect) return { display: 'none' }
  const room = Math.max(0, window.innerWidth - reservedRight())
  const width = Math.max(280, Math.min(rect.width * 1.15, room - 24))
  if (props.fixedHeight <= 0) {
    const centred = rect.left + rect.width / 2 - width / 2
    const left = Math.max(12, Math.min(centred, room - width - 12))
    return { left: `${left}px`, width: `${width}px`, bottom: `${rect.fromBottom}px` }
  }
  const height = Math.min(props.fixedHeight, rect.available)
  const left = Math.max(12, (room - width) / 2)
  const chrome = chromeBottom()
  const space = window.innerHeight - chrome
  const top = chrome + Math.max(headerGap, (space - height) / 2)
  return { left: `${left}px`, width: `${width}px`, top: `${top}px`, height: `${height}px` }
})

/** panelMaxHeight bounds a panel taller than the window; a pinned one already is. */
const panelMaxHeight = computed(() => {
  const rect = anchorRect.value
  if (!rect) return '70vh'
  return props.fixedHeight > 0 ? `${Math.min(props.fixedHeight, rect.available)}px` : `${rect.above}px`
})
</script>

<template>
  <div class="relative" :data-testid="testid">
    <!-- The page behind the panel is not the page the reader is working on. A real
         overlay rather than a shadow, because only an overlay can blur what it
         covers; the dock itself is raised above it by the view while open. -->
    <div
      v-if="expanded"
      class="fixed inset-0 z-30 bg-background/40 backdrop-blur-sm lg:right-[var(--continue-overlay-right,0px)]"
      aria-hidden="true"
      :data-testid="`${testid}-overlay`"
      @click="askClose"
    />

    <!-- The whole band is the control: a full-area button sits under the rows, and
         every row that is not itself a control ignores the pointer so a click on
         any part of the strip lands on it. Actions and help take the pointer back,
         so their own clicks never toggle the panel. -->
    <div
      ref="anchorRef"
      class="relative flex transition-colors"
      :class="['border-border bg-muted/60 hover:bg-muted flex flex-col gap-1 border px-3 py-2 transition-colors',
               attached ? 'rounded-t-lg border-b' : 'rounded-lg',
               expanded ? 'z-40' : '',
               busy || disabled ? 'opacity-50' : '',
               disabled ? 'cursor-not-allowed' : '']"
      :data-testid="`${testid}-strip`"
    >
      <TooltipProvider v-if="disabled" :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="absolute inset-0 flex">
              <button
                type="button"
                class="focus-visible:ring-ring/50 h-full w-full cursor-not-allowed focus-visible:ring-2 focus-visible:outline-none"
                :class="attached ? 'rounded-t-lg' : 'rounded-lg'"
                :aria-disabled="true"
                :aria-expanded="false"
                :aria-label="title"
                :data-testid="`${testid}-toggle`"
                @click="toggle"
              />
            </span>
          </TooltipTrigger>
          <TooltipContent side="top" class="max-w-64" :data-testid="`${testid}-disabled-tip`">
            {{ disabledTip }}
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>
      <button
        v-else
        type="button"
        class="focus-visible:ring-ring/50 absolute inset-0 focus-visible:ring-2 focus-visible:outline-none disabled:cursor-not-allowed"
        :class="attached ? 'rounded-t-lg' : 'rounded-lg'"
        :aria-expanded="expanded"
        :aria-controls="`${testid}-body`"
        :aria-label="title"
        :data-testid="`${testid}-toggle`"
        :disabled="busy"
        @click="toggle"
      />
      <!-- Both rows are static siblings, so they paint over the absolute button and
           would swallow its clicks; each row ignores the pointer, and the controls
           that need clicks take it back. -->
      <div class="pointer-events-none flex min-w-0 items-center gap-2">
        <span class="flex min-w-0 flex-1 items-center gap-2">
          <SlidersHorizontalIcon
            aria-hidden="true"
            class="text-muted-foreground size-4 shrink-0"
            :data-testid="`${testid}-icon`"
          />
          <span class="font-display shrink-0 text-xs tracking-[0.14em] uppercase">{{ title }}</span>
          <!-- The label names what the panel is about, so it shrinks never. Its
               line box is its own size rather than the inherited body leading, so
               the chip centres on the title instead of riding above it. -->
          <span v-if="$slots.label" class="inline-flex shrink-0 items-center leading-none">
            <slot name="label" />
          </span>
        </span>
        <span v-if="$slots.actions" class="pointer-events-auto relative z-10 flex shrink-0 items-center gap-2">
          <slot name="actions" />
        </span>
        <span class="pointer-events-auto relative z-10">
          <InfoTip :name="title.toLowerCase()" side="top">
            <slot name="help">{{ help }}</slot>
          </InfoTip>
        </span>
      </div>
      <!-- When the view shows the summary beside the action instead, it renders this
           same string from the emitted value, so the sentence has one source. -->
      <slot name="summary">
        <span
          v-if="line !== '' && !externalLine"
          class="text-muted-foreground pointer-events-none block text-xs leading-snug"
          :data-testid="`${testid}-summary`"
        >
          {{ line }}
        </span>
      </slot>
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
      <!-- Fills the height it was given when the owner pinned one, so the box is the
           same size whichever method is chosen; a content-sized panel keeps hugging what
           it holds. -->
      <div
        class="border-border bg-popover text-popover-foreground flex flex-col overflow-hidden rounded-lg border shadow-2xl"
        :class="fixedHeight > 0 ? 'h-full' : ''"
        :style="{ maxHeight: panelMaxHeight }"
      >
        <div :id="`${testid}-body`" class="flex min-h-0 flex-1 flex-col overflow-y-auto">
          <!-- Sticky, so the way out is on screen however far the body is
               scrolled: the panel can be taller than the window. -->
          <div class="border-border bg-popover sticky top-0 z-10 flex items-center justify-between gap-2 border-b px-4 py-2">
            <!-- Named here as well as on the strip: the panel can be scrolled far
                 enough that the strip is gone, and the method must read where the
                 reader is working. One slot, so the two cannot disagree. -->
            <div class="flex min-w-0 items-center gap-2">
              <span class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</span>
              <span v-if="$slots.label" class="shrink-0">
                <slot name="label" />
              </span>
            </div>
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
          <!-- Stretched so an owner with a pinned height can put its action row at the
               foot of the panel: a fixed box whose content only fills the top leaves an
               empty band under the controls the reader is looking for. -->
          <div class="flex flex-1 flex-col">
            <slot />
          </div>
          <div v-if="$slots.footer" class="border-border bg-popover sticky bottom-0 z-10 border-t">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
