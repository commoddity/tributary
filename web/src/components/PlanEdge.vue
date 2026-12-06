<script setup lang="ts">
import { computed, h } from 'vue'
import { BaseEdge, getBezierPath, type EdgeProps } from '@xyflow/vue'

/**
 * An edge that draws its connector word where the layout put it.
 *
 * Vue Flow's default edge draws the label at the midpoint of its path and, in
 * practice, ignores the `labelX`/`labelY` coordinates set on the edge: a label
 * computed at (418, 294) rendered at (407, 230), which is inside the node below
 * it. Two rounds of estimating the label's box and nudging numbers could not fix
 * that, because the numbers were being discarded rather than mis-sized.
 *
 * So the path is drawn with `BaseEdge` and the word is drawn by this component
 * from the coordinates the layout passes in. Whoever computes the layout decides
 * where the label goes; the renderer stops having an opinion.
 */
const props = defineProps<EdgeProps>()

/**
 * labelAt is where the layout put this edge's connector word.
 *
 * It comes from `data`, not from `labelX`/`labelY` on the edge. Vue Flow keeps a
 * fixed set of edge properties and drops anything else when it ingests an edge, so
 * coordinates set as top-level fields never reached this component — which is why
 * labels disappeared entirely rather than moving. `data` is passed through
 * untouched, so it is the one place an extra value survives.
 */
const labelAt = computed(() => {
  const data = props.data as { labelX?: number; labelY?: number } | undefined
  if (!data || typeof data.labelX !== 'number' || typeof data.labelY !== 'number') {
    return null
  }
  return { x: data.labelX, y: data.labelY }
})

const path = computed(() => {
  const [d] = getBezierPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    sourcePosition: props.sourcePosition,
    targetX: props.targetX,
    targetY: props.targetY,
    targetPosition: props.targetPosition,
  })
  return d
})

/**
 * The word is drawn in an SVG group at the label's own coordinates rather than in
 * a portal, so it cannot be reflowed or layered independently of the figure. The
 * background pill is a real rect sized from the text length, which keeps the line
 * from running through the letters.
 */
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
