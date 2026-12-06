<script setup lang="ts">
import { computed } from 'vue'
import { BaseEdge, type EdgeProps } from '@xyflow/vue'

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

/**
 * path is an orthogonal route: down, across, down.
 *
 * A bezier was the original choice and it is what made the figure unreadable. Two
 * boxes in adjacent ranks are rarely vertically aligned, so the curve bows
 * sideways on its way down and sweeps across the boxes that share the corridor —
 * a reader cannot tell which box an arrow left, and three curves in one gap read
 * as a tangle of lines rather than three claims.
 *
 * The orthogonal shape cannot do that: both verticals are inside the two boxes'
 * own columns, and the single horizontal run sits in the gap between the ranks,
 * which contains no boxes by construction. The corner radius keeps it from looking
 * like a circuit diagram.
 *
 * The horizontal run is placed in the upper half of the corridor so a label sits
 * just under the source box, near the claim it belongs to.
 */
const path = computed(() => {
  const { sourceX, sourceY, targetX, targetY } = props
  // A routed edge: out to the gutter, down it, and back in at the target. The
  // channel is in the figure's margin, so its vertical cannot pass through a box
  // whatever the ranks did with their wrapping — which is what defeated the
  // earlier attempt to route through the gaps between ranks.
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
    // Aligned boxes: a straight drop, with no pointless jog.
    return `M ${sourceX},${sourceY} L ${targetX},${targetY}`
  }
  const midY = sourceY + (targetY - sourceY) * 0.5
  const r = Math.min(8, Math.abs(targetX - sourceX) / 2, Math.abs(targetY - sourceY) / 2)
  const dirX = targetX > sourceX ? 1 : -1
  // Down to the corridor, a rounded corner, across, another corner, then down.
  return [
    `M ${sourceX},${sourceY}`,
    `L ${sourceX},${midY - r}`,
    `Q ${sourceX},${midY} ${sourceX + dirX * r},${midY}`,
    `L ${targetX - dirX * r},${midY}`,
    `Q ${targetX},${midY} ${targetX},${midY + r}`,
    `L ${targetX},${targetY}`,
  ].join(' ')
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
