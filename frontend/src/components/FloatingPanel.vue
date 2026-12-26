<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { MoveIcon } from '@lucide/vue'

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
  }>(),
  { anchor: null, width: 512, portalTo: undefined, label: 'Panel', testid: 'floating-panel' },
)

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const panel = ref<HTMLElement | null>(null)
const portalTo = computed(() => props.portalTo)
const position = ref<{ left: number; top: number } | null>(null)

const MARGIN = 8

function clampToViewport(left: number, top: number): { left: number; top: number } {
  const width = panel.value?.offsetWidth ?? props.width
  const height = panel.value?.offsetHeight ?? 320
  const maxLeft = Math.max(MARGIN, window.innerWidth - width - MARGIN)
  const maxTop = Math.max(MARGIN, window.innerHeight - height - MARGIN)
  return {
    left: Math.min(Math.max(MARGIN, left), maxLeft),
    top: Math.min(Math.max(MARGIN, top), maxTop),
  }
}

function place() {
  const rect = props.anchor?.getBoundingClientRect()
  if (!rect) {
    const width = props.width
    position.value = clampToViewport(
      (window.innerWidth - width) / 2,
      (window.innerHeight - 320) / 2,
    )
    return
  }
  const below = rect.bottom + 6
  const height = panel.value?.offsetHeight ?? 320
  const top = below + height > window.innerHeight - MARGIN ? rect.top - height - 6 : below
  position.value = clampToViewport(rect.left, top)
}

watch(
  () => props.open,
  async (open) => {
    if (!open) {
      position.value = null
      return
    }
    await nextTick()
    place()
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
      class="bg-popover/80 text-popover-foreground fixed z-50 flex max-h-[min(80vh,44rem)] flex-col overflow-hidden rounded-xl border shadow-2xl backdrop-blur-2xl"
      :style="style"
      role="dialog"
      :aria-label="label"
      :data-testid="testid"
    >
      <button
        type="button"
        role="separator"
        aria-orientation="horizontal"
        aria-label="Move this panel"
        class="text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-ring/50 absolute top-1.5 right-9 z-10 inline-flex size-6 cursor-move touch-none items-center justify-center rounded-md focus-visible:ring-2 focus-visible:outline-none"
        data-testid="floating-panel-grip"
        @pointerdown="onGripDown"
        @keydown="onGripKeydown"
      >
        <MoveIcon aria-hidden="true" class="size-3.5" />
      </button>
      <slot :place="place" />
    </div>
  </Teleport>
</template>
