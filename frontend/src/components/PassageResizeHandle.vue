<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    height: number
    min?: number
    max?: number
    testid?: string
    label?: string
  }>(),
  { min: 96, max: 640, testid: 'passage-grip', label: 'Resize the passage' },
)

const emit = defineEmits<{
  (e: 'update:height', height: number): void
}>()

let dragging = false
let startY = 0
let startHeight = 0

function clamp(height: number) {
  return Math.min(props.max, Math.max(props.min, Math.round(height)))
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
      next = props.min
      break
    case 'End':
      next = props.max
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
    :aria-label="label"
    :aria-valuenow="Math.round(height)"
    :aria-valuemin="min"
    :aria-valuemax="max"
    class="text-muted-foreground/70 hover:text-foreground focus-visible:ring-ring/50 -mx-4 flex h-3 w-[calc(100%+2rem)] shrink-0 cursor-ns-resize touch-none items-center justify-center focus-visible:ring-2 focus-visible:outline-none"
    :data-testid="testid"
    @pointerdown="onPointerDown"
    @keydown="onKeydown"
  >
    <span aria-hidden="true" class="bg-border h-1 w-10 rounded-full" />
  </button>
</template>
