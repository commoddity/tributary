<script setup lang="ts">
// MIN is the component's own single-line floor, so the grip can shrink the box back as well
// as grow it; the view's default sits above it. Kept here, not in CSS, so the keyboard steps
// and the pointer drag agree on one range.
const MIN = 64
const MAX = 420

const props = defineProps<{
  height: number
}>()

const emit = defineEmits<{
  (e: 'update:height', height: number): void
}>()

let dragging = false
let startY = 0
let startHeight = 0

function clamp(height: number) {
  return Math.min(MAX, Math.max(MIN, Math.round(height)))
}

function onPointerDown(event: PointerEvent) {
  if (event.button !== 0) {
    return
  }
  event.preventDefault()
  dragging = true
  startY = event.clientY
  startHeight = props.height
  const target = event.currentTarget as HTMLElement
  target.setPointerCapture?.(event.pointerId)
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
}

function onPointerMove(event: PointerEvent) {
  if (!dragging) {
    return
  }
  emit('update:height', clamp(startHeight + event.clientY - startY))
}

function onPointerUp() {
  if (!dragging) {
    return
  }
  dragging = false
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
}

// A pointer is not the only way to reach this: arrow keys move by a line, and Home and
// End jump to the bounds, so the box is resizable without a mouse.
function onKeydown(event: KeyboardEvent) {
  const step = event.shiftKey ? 64 : 16
  let next: number
  switch (event.key) {
    case 'ArrowDown':
      next = props.height + step
      break
    case 'ArrowUp':
      next = props.height - step
      break
    case 'Home':
      next = MIN
      break
    case 'End':
      next = MAX
      break
    default:
      return
  }
  event.preventDefault()
  emit('update:height', clamp(next))
}
</script>

<template>
  <button
    type="button"
    role="separator"
    aria-orientation="horizontal"
    aria-label="Resize the prompt"
    :aria-valuenow="Math.round(props.height)"
    :aria-valuemin="MIN"
    :aria-valuemax="MAX"
    class="text-muted-foreground/70 hover:text-foreground focus-visible:ring-ring/50 inline-flex size-7 shrink-0 cursor-ns-resize touch-none items-center justify-center rounded transition-colors focus-visible:ring-2 focus-visible:outline-none"
    data-testid="composer-grip"
    @pointerdown="onPointerDown"
    @keydown="onKeydown"
  >
    <svg
      aria-hidden="true"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linecap="round"
      class="size-4 shrink-0"
    >
      <!-- Two diagonal strokes in the corner, the shape the browser draws for a native
           resize handle. -->
      <path d="M15 6 L6 15" />
      <path d="M15 11 L11 15" />
    </svg>
  </button>
</template>
