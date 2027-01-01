<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'

import { clampPanelToViewport, placePanelBesideAnchor, placePanelCentred } from '@/lib/panel-placement'

const props = withDefaults(
  defineProps<{
    open: boolean
    /** anchor is the element the panel opens beside; null opens centred. */
    anchor?: HTMLElement | null
    width?: number
    /** portalTo names a container to mount into, for a dialog that traps focus. */
    portalTo?: string | HTMLElement
    label?: string
    testid?: string
    rightBound?: number
    columnRight?: number
  }>(),
  { anchor: null, width: 512, portalTo: undefined, label: 'Panel', testid: 'floating-panel', rightBound: undefined, columnRight: undefined },
)

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const panel = ref<HTMLElement | null>(null)
const portalTo = computed(() => props.portalTo)
const position = ref<{ left: number; top: number } | null>(null)

const MARGIN = 8

/** moved is set once the reader drags, so a late place() never undoes their position. */
let moved = false

function panelSize(): { width: number; height: number } {
  return {
    width: panel.value?.offsetWidth ?? props.width,
    height: panel.value?.offsetHeight ?? 320,
  }
}

function clampToViewport(left: number, top: number): { left: number; top: number } {
  const { width, height } = panelSize()
  return clampPanelToViewport(left, top, {
    panelWidth: width,
    panelHeight: height,
    viewportWidth: window.innerWidth,
    viewportHeight: window.innerHeight,
    margin: MARGIN,
    rightBound: props.rightBound,
  })
}

function place() {
  const rect = props.anchor?.getBoundingClientRect()
  if (!rect || (rect.width === 0 && rect.height === 0)) {
    const { width, height } = panelSize()
    position.value = placePanelCentred({
      panelWidth: width,
      panelHeight: height,
      viewportWidth: window.innerWidth,
      viewportHeight: window.innerHeight,
      margin: MARGIN,
      rightBound: props.rightBound,
    })
    return
  }
  const { width, height } = panelSize()
  position.value = placePanelBesideAnchor({
    anchorLeft: rect.left,
    anchorTop: rect.top,
    anchorRight: rect.right,
    anchorBottom: rect.bottom,
    panelWidth: width,
    panelHeight: height,
    viewportWidth: window.innerWidth,
    viewportHeight: window.innerHeight,
    margin: MARGIN,
    rightBound: props.rightBound,
    columnRight: props.columnRight,
  })
}

/** placeAfterPaint measures once the content has laid out, so the height is real. */
async function placeAfterPaint() {
  place()
  await nextTick()
  requestAnimationFrame(() => {
    if (props.open && !moved) place()
  })
}

let sizeObserver: ResizeObserver | undefined

function keepOnScreen() {
  if (!props.open || position.value === null) return
  if (moved) {
    position.value = clampToViewport(position.value.left, position.value.top)
    return
  }
  place()
}

function watchPanelSize() {
  sizeObserver?.disconnect()
  sizeObserver = undefined
  if (!panel.value || typeof ResizeObserver === 'undefined') return
  sizeObserver = new ResizeObserver(keepOnScreen)
  sizeObserver.observe(panel.value)
}

function stopWatchingPanelSize() {
  sizeObserver?.disconnect()
  sizeObserver = undefined
}

watch(
  () => props.open,
  async (open) => {
    if (!open) {
      position.value = null
      moved = false
      stopWatchingPanelSize()
      return
    }
    moved = false
    await nextTick()
    watchPanelSize()
    await placeAfterPaint()
  },
  { immediate: true },
)

let dragging = false
let startX = 0
let startY = 0
let startLeft = 0
let startTop = 0

function onGripDown(event: PointerEvent) {
  if (event.button !== 0 || position.value === null) return
  event.preventDefault()
  dragging = true
  moved = true
  startX = event.clientX
  startY = event.clientY
  startLeft = position.value.left
  startTop = position.value.top
  window.addEventListener('pointermove', onGripMove)
  window.addEventListener('pointerup', onGripUp)
  window.addEventListener('pointercancel', onGripUp)
  window.addEventListener('blur', onGripUp)
}

function onGripMove(event: PointerEvent) {
  if (!dragging) return
  position.value = clampToViewport(
    startLeft + event.clientX - startX,
    startTop + event.clientY - startY,
  )
}

function onGripUp() {
  if (!dragging) return
  dragging = false
  window.removeEventListener('pointermove', onGripMove)
  window.removeEventListener('pointerup', onGripUp)
  window.removeEventListener('pointercancel', onGripUp)
  window.removeEventListener('blur', onGripUp)
}

const GRIP_STEP = 24

function onGripKeydown(event: KeyboardEvent) {
  if (position.value === null) return
  const step = event.shiftKey ? GRIP_STEP * 3 : GRIP_STEP
  let { left, top } = position.value
  switch (event.key) {
    case 'ArrowLeft':
      left -= step
      break
    case 'ArrowRight':
      left += step
      break
    case 'ArrowUp':
      top -= step
      break
    case 'ArrowDown':
      top += step
      break
    default:
      return
  }
  event.preventDefault()
  moved = true
  position.value = clampToViewport(left, top)
}

function onDocumentPointerDown(event: PointerEvent) {
  if (!props.open) return
  const target = event.target as Node | null
  if (target === null) return
  if (panel.value?.contains(target)) return
  if (props.anchor?.contains(target)) return
  emit('update:open', false)
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') emit('update:open', false)
}

function onWindowResize() {
  if (props.open && position.value !== null) {
    position.value = clampToViewport(position.value.left, position.value.top)
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      document.addEventListener('pointerdown', onDocumentPointerDown, true)
      document.addEventListener('keydown', onDocumentKeydown)
      window.addEventListener('resize', onWindowResize)
      return
    }
    document.removeEventListener('pointerdown', onDocumentPointerDown, true)
    document.removeEventListener('keydown', onDocumentKeydown)
    window.removeEventListener('resize', onWindowResize)
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocumentPointerDown, true)
  document.removeEventListener('keydown', onDocumentKeydown)
  window.removeEventListener('resize', onWindowResize)
  window.removeEventListener('pointermove', onGripMove)
  window.removeEventListener('pointerup', onGripUp)
  window.removeEventListener('pointercancel', onGripUp)
  window.removeEventListener('blur', onGripUp)
  stopWatchingPanelSize()
})

function teleportTarget(): HTMLElement | string {
  const target = portalTo.value
  if (target === undefined) return 'body'
  if (typeof target !== 'string') return target
  return document.querySelector<HTMLElement>(target) ?? 'body'
}

const style = computed(() => {
  if (position.value === null) return { visibility: 'hidden' as const }
  return {
    left: `${position.value.left}px`,
    top: `${position.value.top}px`,
    width: `${props.width}px`,
  }
})
</script>

<template>
  <Teleport :to="teleportTarget()">
    <div
      v-if="open"
      ref="panel"
      class="bg-popover/80 text-popover-foreground fixed z-50 flex max-h-[min(80vh,44rem,calc(100dvh-1rem))] flex-col overflow-hidden rounded-xl border shadow-2xl backdrop-blur-2xl"
      :style="style"
      role="dialog"
      :aria-label="label"
      :data-testid="testid"
    >
      <slot
        :place="place"
        :grip-down="onGripDown"
        :grip-keydown="onGripKeydown"
      />
    </div>
  </Teleport>
</template>
