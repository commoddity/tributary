<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ExpandIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import {
  estimateNodeSize,
  estimatedLabelWidth,
  layoutDiagram,
  type DiagramDirection,
  type DiagramLayout,
  type GenericDiagramEdge,
  type GenericDiagramNode,
} from '@/lib/diagram-layout'

const props = withDefaults(
  defineProps<{
    nodes: GenericDiagramNode[]
    edges: GenericDiagramEdge[]
    direction?: DiagramDirection
    testid?: string
  }>(),
  {
    direction: 'DOWN',
    testid: 'plan-diagram',
  },
)

const measureEl = ref<HTMLDivElement | null>(null)
const containerWidth = ref(0)
const measuredNodes = ref<Record<string, { width: number; height: number }>>({})
const measuredLabels = ref<Record<string, { width: number; height: number }>>({})
const layout = ref<DiagramLayout | null>(null)
const hoveredId = ref<string | null>(null)
const tooltip = ref<{ x: number; y: number; title: string; detail: string } | null>(null)
const modalOpen = ref(false)
const observers: ResizeObserver[] = []

const MIN_SCALE = 0.8
const VIEWPORT_PADDING = 16

const drawable = computed(() => props.nodes.length > 0 && props.edges.length > 0)
const nodeById = computed(() => new Map(layout.value?.nodes.map((n) => [n.id, n]) ?? []))
const nodeInputById = computed(() => new Map(props.nodes.map((n) => [n.id, n])))
const edgeInputById = computed(() => new Map(props.edges.map((e) => [e.id, e])))

const totalWidth = computed(() => layout.value?.width ?? 0)
const totalHeight = computed(() => layout.value?.height ?? 0)

const scale = computed(() => {
  const available = (containerWidth.value || 640) - VIEWPORT_PADDING * 2
  if (totalWidth.value === 0 || available <= 0) {
    return 1
  }
  return Math.max(MIN_SCALE, Math.min(1, available / totalWidth.value))
})

const scaledWidth = computed(() => Math.ceil(totalWidth.value * scale.value))
const scaledHeight = computed(() => Math.ceil(totalHeight.value * scale.value))
const horizontalScroll = computed(() => totalWidth.value * scale.value > (containerWidth.value || 640) - VIEWPORT_PADDING)

function round(n: number): number {
  return Math.round(n * 10) / 10
}

function pathFor(points: Array<{ x: number; y: number }>): string {
  return points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${round(p.x)},${round(p.y)}`).join(' ')
}

async function runLayout() {
  if (!drawable.value) {
    layout.value = null
    return
  }
  const nodes = props.nodes.map((node) => {
    const measured = measuredNodes.value[node.id]
    const fallback = estimateNodeSize(node.title, node.gloss)
    return { id: node.id, width: measured?.width ?? fallback.width, height: measured?.height ?? fallback.height }
  })
  const edges = props.edges.map((edge) => {
    const measured = measuredLabels.value[edge.id]
    return {
      id: edge.id,
      source: edge.source,
      target: edge.target,
      label: edge.label,
      labelWidth: measured?.width ?? estimatedLabelWidth(edge.label),
      labelHeight: measured?.height ?? 14,
    }
  })
  layout.value = await layoutDiagram({ nodes, edges, direction: props.direction })
}

function measureDom() {
  if (!measureEl.value) {
    return
  }
  const nextNodes: Record<string, { width: number; height: number }> = {}
  measureEl.value.querySelectorAll<HTMLElement>('[data-measure-node]').forEach((el) => {
    const id = el.dataset.measureNode
    if (!id) return
    const rect = el.getBoundingClientRect()
    if (rect.width > 0 && rect.height > 0) {
      nextNodes[id] = { width: Math.ceil(rect.width), height: Math.ceil(rect.height) }
    }
  })
  const nextLabels: Record<string, { width: number; height: number }> = {}
  measureEl.value.querySelectorAll<HTMLElement>('[data-measure-label]').forEach((el) => {
    const id = el.dataset.measureLabel
    if (!id) return
    const rect = el.getBoundingClientRect()
    if (rect.width > 0 && rect.height > 0) {
      nextLabels[id] = { width: Math.ceil(rect.width), height: Math.ceil(rect.height) }
    }
  })
  measuredNodes.value = nextNodes
  measuredLabels.value = nextLabels
}

function observeContainer() {
  if (typeof ResizeObserver === 'undefined' || !measureEl.value) {
    return
  }
  const observer = new ResizeObserver((entries) => {
    for (const entry of entries) {
      containerWidth.value = entry.contentRect.width
    }
  })
  observer.observe(measureEl.value)
  observers.push(observer)
}

function diagramRoot(): Element | Document | null {
  if (modalOpen.value) {
    return document.querySelector(`[data-testid="${props.testid}-modal"]`)
  }
  return measureEl.value
}

function diagramLabel(id: string): HTMLElement | null {
  const root = diagramRoot()
  if (!root) return null
  const key = modalOpen.value ? `modal-${id}` : id
  return root.querySelector<HTMLElement>(`[data-diagram-label="${key}"]`)
}

function showTooltip(title: string, detail: string, anchor?: HTMLElement | null) {
  const rect = anchor?.getBoundingClientRect()
  const root = diagramRoot()
  const fallback = root instanceof HTMLElement ? root.getBoundingClientRect() : measureEl.value?.getBoundingClientRect()
  const x = rect ? rect.left + rect.width / 2 : (fallback?.left ?? 0) + 120
  const y = rect ? rect.top : (fallback?.top ?? 0)
  tooltip.value = {
    x,
    y,
    title,
    detail,
  }
}

function clearHover() {
  hoveredId.value = null
  tooltip.value = null
}

function enterNode(id: string, el: HTMLElement) {
  hoveredId.value = id
  const node = nodeInputById.value.get(id)
  if (node && node.detail) {
    showTooltip(node.title, node.detail, el)
  } else {
    tooltip.value = null
  }
}

function enterEdge(id: string, el?: HTMLElement | null) {
  hoveredId.value = id
  const edge = edgeInputById.value.get(id)
  if (edge && edge.detail) {
    showTooltip(edge.label, edge.detail, diagramLabel(id) ?? el)
  } else {
    tooltip.value = null
  }
}

function enterEdgeHit(id: string) {
  enterEdge(id, diagramLabel(id))
}

type EdgeHitRect = { left: number; top: number; width: number; height: number }

function edgeHitRect(edge: { source: string; target: string }): EdgeHitRect | null {
  const source = nodeById.value.get(edge.source)
  const target = nodeById.value.get(edge.target)
  if (!source || !target) return null
  if (props.direction === 'RIGHT') {
    const left = Math.min(source.x + source.width, target.x + target.width)
    const right = Math.max(source.x, target.x)
    const top = Math.min(source.y, target.y)
    const bottom = Math.max(source.y + source.height, target.y + target.height)
    if (right <= left) return null
    return { left, top, width: right - left, height: bottom - top }
  }
  const top = Math.min(source.y + source.height, target.y + target.height)
  const bottom = Math.max(source.y, target.y)
  const left = Math.min(source.x, target.x)
  const right = Math.max(source.x + source.width, target.x + target.width)
  if (bottom <= top) return null
  return { left, top, width: right - left, height: bottom - top }
}

function nodeDimmed(id: string): boolean {
  if (!hoveredId.value) return false
  if (nodeById.value.has(hoveredId.value)) {
    if (hoveredId.value === id) return false
    return !layout.value?.edges.some(
      (e) => (e.source === hoveredId.value && e.target === id) || (e.target === hoveredId.value && e.source === id),
    )
  }
  const edge = layout.value?.edges.find((e) => e.id === hoveredId.value)
  return edge ? edge.source !== id && edge.target !== id : false
}

function edgeDimmed(edge: { id: string; source: string; target: string }): boolean {
  if (!hoveredId.value) return false
  if (hoveredId.value === edge.source || hoveredId.value === edge.target) return false
  if (nodeById.value.has(hoveredId.value)) return true
  const active = layout.value?.edges.find((e) => e.id === hoveredId.value)
  return active ? active.id !== edge.id : false
}

onMounted(() => {
  measureDom()
  observeContainer()
  void runLayout()
})

onBeforeUnmount(() => {
  for (const observer of observers) {
    observer.disconnect()
  }
  observers.length = 0
})

watch(
  () => [props.nodes, props.edges, props.direction],
  () => {
    measureDom()
    void runLayout()
  },
  { deep: true },
)
</script>

<template>
  <div v-if="drawable" class="m-0" :data-testid="testid">
    <div ref="measureEl" class="relative w-full">
      <div class="pointer-events-none fixed top-0 -left-[9999px] opacity-0" aria-hidden="true">
        <div
          v-for="node in nodes"
          :key="`m-${node.id}`"
          :data-measure-node="node.id"
          class="border-border bg-background flex max-w-[152px] flex-col items-center justify-center rounded-md border px-2 py-1.5 text-center"
        >
          <span class="text-[11px] leading-[14px] font-medium">{{ node.title }}</span>
          <span v-if="node.gloss" class="text-muted-foreground mt-0.5 text-[9px] leading-[12px]">{{ node.gloss }}</span>
        </div>
        <div
          v-for="edge in edges"
          :key="`ml-${edge.id}`"
          :data-measure-label="edge.id"
          class="border-border bg-background inline-block rounded border px-1 text-[10px] leading-[14px] italic whitespace-nowrap"
        >
          {{ edge.label }}
        </div>
      </div>

      <div class="overflow-hidden rounded-md border">
        <div :style="{ overflowX: horizontalScroll ? 'auto' : 'hidden' }">
          <div class="relative mx-auto" :style="{ width: `${scaledWidth}px`, height: `${scaledHeight}px` }">
            <div
              class="absolute top-0 left-0 origin-top-left"
              :style="{ width: `${totalWidth}px`, height: `${totalHeight}px`, transform: `scale(${scale})` }"
            >
              <svg
                class="pointer-events-none absolute inset-0 overflow-visible"
                :width="totalWidth"
                :height="totalHeight"
                :viewBox="`0 0 ${totalWidth} ${totalHeight}`"
                aria-hidden="true"
              >
                <defs>
                  <marker
                    id="plan-arrow"
                    viewBox="0 0 10 10"
                    refX="9"
                    refY="5"
                    markerWidth="7"
                    markerHeight="7"
                    orient="auto-start-reverse"
                  >
                    <path d="M 0 0 L 10 5 L 0 10 z" fill="var(--plan-edge)" />
                  </marker>
                  <marker
                    id="plan-arrow-glow"
                    viewBox="0 0 10 10"
                    refX="9"
                    refY="5"
                    markerWidth="7"
                    markerHeight="7"
                    orient="auto-start-reverse"
                  >
                    <path d="M 0 0 L 10 5 L 0 10 z" fill="#60a5fa" />
                  </marker>
                </defs>
                <g v-for="edge in layout?.edges ?? []" :key="`e-${edge.id}`" :opacity="edgeDimmed(edge) ? 0.2 : 1">
                  <path
                    :d="pathFor(edge.points)"
                    fill="none"
                    :stroke="hoveredId === edge.id ? '#60a5fa' : 'var(--plan-edge)'"
                    :stroke-width="hoveredId === edge.id ? 1.8 : 1.4"
                    :marker-end="hoveredId === edge.id ? 'url(#plan-arrow-glow)' : 'url(#plan-arrow)'"
                    :style="hoveredId === edge.id ? 'filter: drop-shadow(0 0 2px rgba(59,130,246,0.9)) drop-shadow(0 0 5px rgba(59,130,246,0.5))' : ''"
                    :data-diagram-edge="edge.id"
                  />
                  <path
                    :d="pathFor(edge.points)"
                    fill="none"
                    stroke="transparent"
                    stroke-width="5"
                    style="pointer-events: stroke"
                    :data-diagram-edge-hit="edge.id"
                    @mouseenter="enterEdgeHit(edge.id)"
                    @mouseleave="clearHover"
                  />
                </g>
              </svg>

              <div
                v-for="edge in layout?.edges ?? []"
                v-show="edgeHitRect(edge)"
                :key="`ea-${edge.id}`"
                class="absolute cursor-default"
                :style="{
                  left: `${edgeHitRect(edge)?.left ?? 0}px`,
                  top: `${edgeHitRect(edge)?.top ?? 0}px`,
                  width: `${edgeHitRect(edge)?.width ?? 0}px`,
                  height: `${edgeHitRect(edge)?.height ?? 0}px`,
                }"
                :data-diagram-edge-area="edge.id"
                @mouseenter="enterEdgeHit(edge.id)"
                @mouseleave="clearHover"
              />

              <div
                v-for="edge in layout?.edges ?? []"
                v-show="edge.label !== '' && edge.labelRect"
                :key="`el-${edge.id}`"
                class="border-border bg-background text-muted-foreground pointer-events-auto absolute flex cursor-default items-center justify-center rounded border px-1 text-[10px] leading-[14px] italic select-none whitespace-nowrap transition-[box-shadow,border-color]"
                :class="hoveredId === edge.id ? 'border-blue-400 shadow-[0_0_0_2px_rgba(59,130,246,0.25)]' : ''"
                :style="{
                  left: `${edge.labelRect?.x ?? 0}px`,
                  top: `${edge.labelRect?.y ?? 0}px`,
                  width: `${edge.labelRect?.width ?? 0}px`,
                  height: `${edge.labelRect?.height ?? 0}px`,
                  opacity: edgeDimmed(edge) ? 0.2 : 1,
                }"
                :data-diagram-label="edge.id"
                @mouseenter="enterEdge(edge.id, $event.currentTarget as HTMLElement)"
                @mouseleave="clearHover"
              >
                {{ edge.label }}
              </div>

              <div
                v-for="node in layout?.nodes ?? []"
                :key="`n-${node.id}`"
                class="border-border bg-background absolute flex cursor-default flex-col items-center justify-center rounded-md border px-2 py-1.5 text-center select-none transition-[box-shadow,border-color] hover:border-blue-400 hover:shadow-[0_0_0_2px_rgba(59,130,246,0.25)]"
                :style="{
                  left: `${node.x}px`,
                  top: `${node.y}px`,
                  width: `${node.width}px`,
                  height: `${node.height}px`,
                  opacity: nodeDimmed(node.id) ? 0.2 : 1,
                }"
                :data-diagram-node="node.id"
                @mouseenter="enterNode(node.id, $event.currentTarget as HTMLElement)"
                @mouseleave="clearHover"
              >
                <span class="text-[11px] leading-[14px] font-medium">{{ nodeInputById.get(node.id)?.title ?? node.id }}</span>
                <span
                  v-if="nodeInputById.get(node.id)?.gloss"
                  class="text-muted-foreground mt-0.5 text-[9px] leading-[12px]"
                >
                  {{ nodeInputById.get(node.id)?.gloss }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <Button
        type="button"
        variant="outline"
        size="icon-sm"
        class="absolute top-2 right-2 z-10"
        :data-testid="`${testid}-expand`"
        aria-label="Expand diagram"
        @click="modalOpen = true"
      >
        <ExpandIcon class="h-3.5 w-3.5" aria-hidden="true" />
      </Button>
    </div>

    <Dialog :open="modalOpen" @update:open="modalOpen = $event">
      <DialogContent
        class="sm:max-w-4xl bg-popover/85 backdrop-blur-2xl"
        overlay-class="bg-background/60 backdrop-blur-md"
        :data-testid="`${testid}-modal`"
      >
        <DialogHeader>
          <DialogTitle>Research plan diagram</DialogTitle>
        </DialogHeader>
        <div class="max-h-[70vh] overflow-auto">
          <div class="relative mx-auto" :style="{ width: `${totalWidth}px`, height: `${totalHeight}px` }">
            <svg
              class="pointer-events-none absolute inset-0 overflow-visible"
              :width="totalWidth"
              :height="totalHeight"
              :viewBox="`0 0 ${totalWidth} ${totalHeight}`"
              aria-hidden="true"
            >
              <defs>
                <marker
                  id="plan-arrow-modal"
                  viewBox="0 0 10 10"
                  refX="9"
                  refY="5"
                  markerWidth="7"
                  markerHeight="7"
                  orient="auto-start-reverse"
                >
                  <path d="M 0 0 L 10 5 L 0 10 z" fill="var(--plan-edge)" />
                </marker>
                <marker
                  id="plan-arrow-modal-glow"
                  viewBox="0 0 10 10"
                  refX="9"
                  refY="5"
                  markerWidth="7"
                  markerHeight="7"
                  orient="auto-start-reverse"
                >
                  <path d="M 0 0 L 10 5 L 0 10 z" fill="#60a5fa" />
                </marker>
              </defs>
              <g v-for="edge in layout?.edges ?? []" :key="`me-${edge.id}`" :opacity="edgeDimmed(edge) ? 0.2 : 1">
                <path
                  :d="pathFor(edge.points)"
                  fill="none"
                  :stroke="hoveredId === edge.id ? '#60a5fa' : 'var(--plan-edge)'"
                  :stroke-width="hoveredId === edge.id ? 1.8 : 1.4"
                  :marker-end="hoveredId === edge.id ? 'url(#plan-arrow-modal-glow)' : 'url(#plan-arrow-modal)'"
                  :style="hoveredId === edge.id ? 'filter: drop-shadow(0 0 2px rgba(59,130,246,0.9)) drop-shadow(0 0 5px rgba(59,130,246,0.5))' : ''"
                  :data-diagram-edge="`modal-${edge.id}`"
                />
              </g>
            </svg>
            <div
              v-for="edge in layout?.edges ?? []"
              v-show="edgeHitRect(edge)"
              :key="`mea-${edge.id}`"
              class="absolute cursor-default"
              :style="{
                left: `${edgeHitRect(edge)?.left ?? 0}px`,
                top: `${edgeHitRect(edge)?.top ?? 0}px`,
                width: `${edgeHitRect(edge)?.width ?? 0}px`,
                height: `${edgeHitRect(edge)?.height ?? 0}px`,
              }"
              :data-diagram-edge-area="`modal-${edge.id}`"
              @mouseenter="enterEdgeHit(edge.id)"
              @mouseleave="clearHover"
            />
            <div
              v-for="edge in layout?.edges ?? []"
              v-show="edge.label !== '' && edge.labelRect"
              :key="`mel-${edge.id}`"
              class="border-border bg-background text-muted-foreground absolute flex items-center justify-center rounded border px-1 text-[10px] leading-[14px] italic whitespace-nowrap transition-[box-shadow,border-color]"
              :class="hoveredId === edge.id ? 'border-blue-400 shadow-[0_0_0_2px_rgba(59,130,246,0.25)]' : ''"
              :style="{
                left: `${edge.labelRect?.x ?? 0}px`,
                top: `${edge.labelRect?.y ?? 0}px`,
                width: `${edge.labelRect?.width ?? 0}px`,
                height: `${edge.labelRect?.height ?? 0}px`,
                opacity: edgeDimmed(edge) ? 0.2 : 1,
              }"
              :data-diagram-label="`modal-${edge.id}`"
              @mouseenter="enterEdge(edge.id, $event.currentTarget as HTMLElement)"
              @mouseleave="clearHover"
            >
              {{ edge.label }}
            </div>
            <div
              v-for="node in layout?.nodes ?? []"
              :key="`mn-${node.id}`"
              :data-diagram-node="`modal-${node.id}`"
              class="border-border bg-background absolute flex cursor-default flex-col items-center justify-center rounded-md border px-2 py-1.5 text-center select-none transition-[box-shadow,border-color] hover:border-blue-400 hover:shadow-[0_0_0_2px_rgba(59,130,246,0.25)]"
              :style="{
                left: `${node.x}px`,
                top: `${node.y}px`,
                width: `${node.width}px`,
                height: `${node.height}px`,
                opacity: nodeDimmed(node.id) ? 0.2 : 1,
              }"
              @mouseenter="enterNode(node.id, $event.currentTarget as HTMLElement)"
              @mouseleave="clearHover"
            >
              <span class="text-[11px] leading-[14px] font-medium">{{ nodeInputById.get(node.id)?.title ?? node.id }}</span>
              <span
                v-if="nodeInputById.get(node.id)?.gloss"
                class="text-muted-foreground mt-0.5 text-[9px] leading-[12px]"
              >
                {{ nodeInputById.get(node.id)?.gloss }}
              </span>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <Teleport to="body">
      <div
        v-if="tooltip"
        class="bg-popover text-popover-foreground border-border pointer-events-none fixed z-[60] max-w-xs -translate-x-1/2 -translate-y-full rounded-md border px-2 py-1 text-xs shadow-md"
        :style="{ left: `${tooltip.x}px`, top: `${tooltip.y - 6}px` }"
        :data-testid="`${testid}-tooltip`"
        role="tooltip"
      >
        <p class="font-medium">{{ tooltip.title }}</p>
        <p class="text-muted-foreground mt-0.5">{{ tooltip.detail }}</p>
      </div>
    </Teleport>
  </div>
</template>

<style>
:root {
  --plan-edge: var(--muted-foreground);
}
</style>
