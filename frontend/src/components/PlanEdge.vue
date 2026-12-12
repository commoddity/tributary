<script setup lang="ts">
import { computed } from 'vue'
import { BaseEdge, type EdgeProps } from '@xyflow/vue'

const props = defineProps<EdgeProps>()

const route = computed(() => {
  const data = props.data as
    | { gutterX?: number; direction?: 'left' | 'right' }
    | undefined
  if (!data || typeof data.gutterX !== 'number') {
    return null
  }
  return { x: data.gutterX, direction: data.direction ?? 'right' }
})

const labelAt = computed(() => {
  const data = props.data as { labelX?: number; labelY?: number } | undefined
  if (!data || typeof data.labelX !== 'number' || typeof data.labelY !== 'number') {
    return null
  }
  return { x: data.labelX, y: data.labelY }
})

const path = computed(() => {
  const { sourceX, sourceY, targetX, targetY } = props
  const gutter = route.value
  if (gutter) {
    const r = 8
    const dir = gutter.direction === 'left' ? -1 : 1
    const outX = sourceX + dir * r
    return [
      `M ${sourceX},${sourceY}`,
      `L ${sourceX},${sourceY + r}`,
      `Q ${sourceX},${sourceY + r * 2} ${outX},${sourceY + r * 2}`,
      `L ${gutter.x - dir * r},${sourceY + r * 2}`,
      `Q ${gutter.x},${sourceY + r * 2} ${gutter.x},${sourceY + r * 3}`,
      `L ${gutter.x},${targetY - r * 2}`,
      `Q ${gutter.x},${targetY - r} ${gutter.x + dir * r},${targetY - r}`,
      `L ${targetX - dir * r},${targetY - r}`,
      `Q ${targetX},${targetY - r} ${targetX},${targetY}`,
    ].join(' ')
  }
  if (Math.abs(targetX - sourceX) < 1) {
    return `M ${sourceX},${sourceY} L ${targetX},${targetY}`
  }
  const midY = sourceY + (targetY - sourceY) * 0.5
  const r = Math.min(8, Math.abs(targetX - sourceX) / 2, Math.abs(targetY - sourceY) / 2)
  const dirX = targetX > sourceX ? 1 : -1
  return [
    `M ${sourceX},${sourceY}`,
    `L ${sourceX},${midY - r}`,
    `Q ${sourceX},${midY} ${sourceX + dirX * r},${midY}`,
    `L ${targetX - dirX * r},${midY}`,
    `Q ${targetX},${midY} ${targetX},${midY + r}`,
    `L ${targetX},${targetY}`,
  ].join(' ')
})

const label = computed(() => (typeof props.label === 'string' ? props.label : ''))

/** An approximation of the rendered text width at 10px italic, plus padding. */
const labelWidth = computed(() => Math.round(label.value.length * 5.2) + 8)
const labelHeight = 14
</script>

<template>
  <BaseEdge :path="path" :marker-end="markerEnd" :style="style" />
  <g v-if="label !== '' && labelAt" :transform="`translate(${labelAt.x}, ${labelAt.y})`">
    <rect
      :x="-labelWidth / 2"
      :y="-labelHeight / 2"
      :width="labelWidth"
      :height="labelHeight"
      rx="3"
      fill="var(--plan-canvas, #0d1117)"
    />
    <text
      text-anchor="middle"
      dominant-baseline="central"
      fill="var(--plan-edge-label, #7c8ea6)"
      font-size="10"
      font-style="italic"
    >
      {{ label }}
    </text>
  </g>
</template>
