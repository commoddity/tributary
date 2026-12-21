<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeftIcon } from '@lucide/vue'

import { PANEL_BOUNDS, type PanelSide } from '@/composables/usePanelLayout'

const props = defineProps<{
  side: PanelSide
  width: number
}>()

const emit = defineEmits<{
  (e: 'resize', width: number): void
  (e: 'resize-end', width: number): void
}>()

const dragging = ref(false)
let startX = 0
let startWidth = 0

const { min, max } = PANEL_BOUNDS[props.side]

const label = computed(() =>
  props.side === 'left' ? 'Resize conversations panel' : 'Resize source panel',
)

function clamp(width: number) {
  return Math.min(max, Math.max(min, Math.round(width)))
}

function onPointerDown(event: PointerEvent) {
  if (event.button !== 0) {
    return
  }
  event.preventDefault()
  dragging.value = true
  startX = event.clientX
  startWidth = props.width
  const target = event.currentTarget as HTMLElement
  target.setPointerCapture?.(event.pointerId)
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
}

function onPointerMove(event: PointerEvent) {
  if (!dragging.value) {
    return
  }
  const delta = props.side === 'left' ? event.clientX - startX : startX - event.clientX
  emit('resize', clamp(startWidth + delta))
}

function onPointerUp() {
  if (!dragging.value) {
    return
  }
  dragging.value = false
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
  emit('resize-end', props.width)
}
</script>

<template>
  <div
    role="separator"
    aria-orientation="vertical"
    :aria-label="label"
    :aria-valuenow="width"
    :aria-valuemin="min"
    :aria-valuemax="max"
    tabindex="0"
    class="group hover:bg-border focus-visible:bg-ring relative z-10 -mx-1 w-2 shrink-0 cursor-col-resize touch-none select-none focus-visible:outline-none"
    :class="dragging ? 'bg-border' : ''"
    @pointerdown="onPointerDown"
  >
    <span class="bg-border group-hover:bg-muted-foreground absolute inset-y-0 left-1/2 w-px -translate-x-1/2 transition-colors" />
    <span
      v-if="side === 'right'"
      class="bg-muted text-muted-foreground border-border pointer-events-none absolute top-1/2 left-1/2 inline-flex size-5 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border shadow-sm"
      data-testid="source-resize-hint"
      aria-hidden="true"
    >
      <ChevronLeftIcon class="size-3" />
    </span>
  </div>
</template>
