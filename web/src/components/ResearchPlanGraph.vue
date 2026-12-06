<script setup lang="ts">
import { computed, h, type FunctionalComponent } from 'vue'
import { VueFlow, Handle, Position, type NodeProps, type EdgeTypesObject } from '@xyflow/vue'

import PlanEdge from '@/components/PlanEdge.vue'

import { buildGraph, hasResolvableEdges, type PlanConcept, type PlanRelation, type PlanNode as PlanNodeShape, type PlanEdge as PlanEdgeShape } from '@/lib/plan-graph'

/**
 * The plan's ideas and their relations, drawn with Vue Flow.
 *
 * A plan is a graph whether or not anyone draws it. A real one from this corpus
 * was a chain — colonial extraction → colonial economy → post-independence
 * dependence → independence — and as four sentences that shape was invisible; as
 * a diagram it reads in one look.
 *
 * The figure is top-down: the things a claim starts from sit above what they
 * produce, which is how the relations read as sentences. The layout is computed
 * rather than left to fitView — Vue Flow sizes its canvas to its content, so
 * fitView would zoom however large the graph happened to be; buildGraph puts
 * every node in a bounded grid and the container is given those bounds, which is
 * what makes "no scrolling, ever" true rather than likely.
 *
 * Panning and zooming are disabled. In a chat thread the diagram is a figure,
 * not a canvas: a reader who can drag it will drag it behind the reply and lose
 * the edge of the argument they were following.
 */
const props = defineProps<{
  concepts: PlanConcept[]
  relations: PlanRelation[]
}>()

/**
 * A concept box.
 *
 * The term is the thing; the gloss is what the plan meant by it, short enough to
 * sit in a box. A term with no relations is not drawn at all — it is named and
 * then never used, which is worth fixing in the plan rather than drawing.
 *
 * A render function rather than a template or JSX: Vue Flow calls this with the
 * node's props, and an SFC template for a node has to be registered by name.
 */
const PlanNode: FunctionalComponent<NodeProps<PlanNodeShape>> = (props) => {
  const data = props.data as unknown as { term: string; gloss: string; isolated: boolean }
  // No line clamp and no fixed height: the node is sized by nodeHeightFor to fit
  // this text, and clamping it here was what cut every definition off mid-word.
  const children = [
    h('span', { class: 'text-[11px] leading-[14px] font-medium' }, data.term),
  ]
  if (data.gloss) {
    children.push(
      h('span', { class: 'text-muted-foreground mt-0.5 text-[9px] leading-[12px]' }, data.gloss),
    )
  }
  return h(
    'div',
    {
      class: [
        'relative flex h-full w-full flex-col items-center justify-center overflow-hidden rounded-md border px-2 py-1.5 text-center',
        'border-slate-400 bg-background dark:border-slate-600',
      ],
      title: data.gloss ? `${data.term} — ${data.gloss}` : data.term,
    },
    [
      // An edge attaches to a handle. Without these the nodes render and every
      // edge silently resolves to nothing, which looks exactly like a broken
      // graph rather than a missing part. Top and bottom, because the figure
      // reads downwards.
      h(Handle, {
        id: 'in',
        type: 'target',
        position: Position.Top,
        class: '!h-1.5 !w-1.5 !border-0 !bg-transparent',
      }),
      ...children,
      h(Handle, {
        id: 'out',
        type: 'source',
        position: Position.Bottom,
        class: '!h-1.5 !w-1.5 !border-0 !bg-transparent',
      }),
    ],
  )
}

/**
 * Waypoint is an invisible node an edge routes through.
 *
 * An edge that skips a rank has to cross the gap where that rank's nodes sit, and
 * a straight curve between its endpoints cut underneath them — which is what made
 * `class formation → post-independence dependence` disappear behind an unrelated
 * box. buildGraph splits such an edge into short hops through a waypoint in each
 * gap it crosses, so every visible segment is strictly between adjacent rows and
 * has a lane reserved for it. The node itself draws nothing.
 */
const Waypoint: FunctionalComponent<NodeProps<PlanNodeShape>> = () =>
  h('div', { class: 'pointer-events-none h-0 w-0' }, [
    h(Handle, { id: 'in', type: 'target', position: Position.Top, class: '!h-0 !w-0 !border-0 !bg-transparent' }),
    h(Handle, { id: 'out', type: 'source', position: Position.Bottom, class: '!h-0 !w-0 !border-0 !bg-transparent' }),
  ])

/**
 * nodeTypes maps the 'plan' node type to its component.
 *
 * Vue Flow resolves a node's renderer through this map, not through a template
 * slot: a `#node-plan` slot is ignored, which is why the boxes rendered empty and
 * every edge resolved to nothing.
 */
const nodeTypes = { plan: PlanNode, waypoint: Waypoint }

/**
 * edgeTypes maps the 'labelled' edge to the component that draws its word.
 *
 * The default edge ignored the label coordinates the layout computed, so an
 * overlapping label could not be fixed from the layout side — see PlanEdge.
 *
 * The cast is for Vue Flow's generic edge-prop constraint: its `EdgeComponent`
 * requires a `type` narrowed to the registered names, which an SFC cannot declare,
 * while the component receives the same props either way.
 */
const edgeTypes = { labelled: PlanEdge } as unknown as EdgeTypesObject<PlanEdgeShape>

const graph = computed(() => buildGraph(props.concepts, props.relations))

/**
 * drawable is whether the data supports a drawing at all. A plan stored before
 * the payload carried concept ids has relations naming ids and concepts with
 * none, so every edge would resolve to nothing.
 */
const drawable = computed(
  () => hasResolvableEdges(props.concepts, props.relations) && graph.value.edges.length > 0,
)
</script>

<template>
  <figure v-if="drawable" class="m-0" data-testid="research-plan-graph">
    <!--
      The height is the layout's own height, which is now the content's height:
      nodes are sized to their text, so nothing is clipped and the figure grows
      rather than cropping. Vue Flow is told not to pan or zoom, so the whole
      graph is on screen at every width; a narrow viewport wraps a rank instead
      of introducing a scrollbar.
    -->
    <div
      class="plan-flow w-full overflow-hidden rounded-md border"
      :style="{ height: `${graph.height}px` }"
    >
      <VueFlow
        :nodes="graph.nodes"
        :edges="graph.edges"
        :node-types="nodeTypes"
        :edge-types="edgeTypes"
        :nodes-draggable="false"
        :nodes-connectable="false"
        :elements-selectable="false"
        :zoom-on-double-click="false"
        :zoom-on-scroll="false"
        :pan-on-drag="false"
        :prevent-scrolling="false"
        :min-zoom="1"
        :max-zoom="1"
        fit-view-on-init
        :fit-view-options="{ padding: 0.02, maxZoom: 1 }"
      />
    </div>
  </figure>
</template>

<style>
/* Vue Flow ships its own structural CSS: without it the canvas has no size and
   the edges have no stroke. */
@import '@xyflow/vue/dist/style.css';
</style>

<style scoped>
/*
  The graph reads as one figure. The edges and their words are a different hue
  from the node text on purpose: "imperialism" is a thing the plan thinks with,
  "determines" is a claim about two things, and colouring them the same made the
  two read as one list.
*/
.plan-flow {
  --plan-edge: var(--color-border, #64748b);
  --plan-edge-label: var(--color-muted-foreground, #7c8ea6);
  /* The edge labels are drawn over this, not over the page, so a curve behind a
     label is masked instead of running through the word. */
  --plan-canvas: var(--color-background, #fff);
  background: var(--plan-canvas);
}

:deep(.vue-flow__edge-text) {
  font-style: italic;
}

:deep(.vue-flow__edge-path) {
  stroke-opacity: 0.7;
}
</style>
