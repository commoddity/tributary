<script setup lang="ts">
import { computed, h, markRaw, type FunctionalComponent } from 'vue'
import { VueFlow, Handle, Position, type NodeProps, type EdgeTypesObject } from '@xyflow/vue'

import PlanEdge from '@/components/PlanEdge.vue'

import { buildGraph, hasResolvableEdges, type PlanConcept, type PlanRelation, type PlanNode as PlanNodeShape, type PlanEdge as PlanEdgeShape } from '@/lib/plan-graph'

const props = defineProps<{
  concepts: PlanConcept[]
  relations: PlanRelation[]
}>()

const PlanNode: FunctionalComponent<NodeProps<PlanNodeShape>> = (props) => {
  const data = props.data as unknown as { term: string; gloss: string; isolated: boolean }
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

const nodeTypes = { plan: markRaw(PlanNode) }

const edgeTypes = { labelled: markRaw(PlanEdge) } as unknown as EdgeTypesObject<PlanEdgeShape>

const graph = computed(() => buildGraph(props.concepts, props.relations))

const drawable = computed(
  () => hasResolvableEdges(props.concepts, props.relations) && graph.value.edges.length > 0,
)
</script>

<template>
  <figure v-if="drawable" class="m-0" data-testid="research-plan-graph">
    <!--
      The box is the layout's own size. A flex parent with width:100% made Vue
      Flow measure zero and the figure vanished; a definite width keeps the
      drawing, and margin centers a diagram that is narrower than the card.
    -->
    <div
      class="plan-flow overflow-hidden rounded-md border"
      :style="{ width: `min(100%, ${graph.width}px)`, height: `${graph.height}px`, marginInline: 'auto' }"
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
  from the node text on purpose: "inflation" is a thing the plan thinks with,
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

.plan-flow :deep(.vue-flow) {
  width: 100%;
  height: 100%;
}

:deep(.vue-flow__edge-text) {
  font-style: italic;
}

:deep(.vue-flow__edge-path) {
  stroke-opacity: 0.7;
}
</style>
