<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

export type NavigatorTurn = {
  jobId: string
  /** question is what this turn asked, so its tooltip names the section it opens. */
  question?: string
  /** summary is what its report concluded, shown under the report line's tooltip. */
  summary?: string
}

const props = defineProps<{
  turns: NavigatorTurn[]
}>()

const emit = defineEmits<{
  'scroll-to': [jobId: string, phase: 'plan' | 'report']
}>()

type Line = {
  jobId: string
  phase: 'plan' | 'report'
  anchor: string
  label: string
  detail: string
}

const SHORT_QUESTION = 120

function clip(text: string, limit: number): string {
  const trimmed = text.trim()
  if (trimmed.length <= limit) return trimmed
  return `${trimmed.slice(0, limit).trimEnd()}…`
}

const lines = computed<Line[]>(() => {
  const out: Line[] = []
  props.turns.forEach((turn, index) => {
    const n = index + 1
    const question = (turn.question ?? '').trim()
    const summary = (turn.summary ?? '').trim()
    const shortQuestion = question === '' ? '' : clip(question, SHORT_QUESTION)
    out.push({
      jobId: turn.jobId,
      phase: 'plan',
      anchor: `phase-${turn.jobId}-plan`,
      label: `Plan — turn ${n}`,
      detail:
        shortQuestion === ''
          ? 'The research plan this turn proposed, with its questions and focus works.'
          : `The plan this turn proposed: ${shortQuestion}`,
    })
    out.push({
      jobId: turn.jobId,
      phase: 'report',
      anchor: `phase-${turn.jobId}-report`,
      label: `Report — turn ${n}`,
      detail:
        summary !== ''
          ? `The report this turn wrote. It concluded: ${clip(summary, SHORT_QUESTION)}`
          : shortQuestion === ''
            ? 'The report this turn wrote from the passages it read.'
            : `The report this turn wrote, answering: ${shortQuestion}`,
    })
  })
  return out
})

/** hovered is the line under the pointer, which the dock magnification centres on. */
const hovered = ref(-1)

function magnification(index: number): number {
  if (hovered.value < 0) return 1
  const distance = Math.abs(index - hovered.value)
  if (distance === 0) return 2.1
  if (distance === 1) return 1.55
  if (distance === 2) return 1.2
  return 1
}

const active = ref('')

let observer: IntersectionObserver | null = null
const tops = new Map<Element, number>()

function pickActive() {
  let best = ''
  let bestTop = Number.POSITIVE_INFINITY
  for (const [element, top] of tops) {
    if (top < bestTop) {
      bestTop = top
      best = element.id
    }
  }
  if (best !== '') {
    active.value = best
  }
}

function observe() {
  observer?.disconnect()
  tops.clear()
  if (typeof IntersectionObserver === 'undefined') {
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          tops.set(entry.target, entry.boundingClientRect.top)
        } else {
          tops.delete(entry.target)
        }
      }
      pickActive()
    },
    { rootMargin: '-10% 0px -70% 0px' },
  )
  for (const line of lines.value) {
    const element = document.getElementById(line.anchor)
    if (element) {
      observer.observe(element)
    }
  }
}

function scrollTo(line: Line) {
  emit('scroll-to', line.jobId, line.phase)
}

onMounted(async () => {
  await nextTick()
  observe()
})

watch(lines, async () => {
  await nextTick()
  observe()
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})
</script>

<template>
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <nav
      v-if="lines.length > 0"
      class="absolute top-1/2 left-1 hidden max-h-[70vh] w-12 -translate-y-1/2 flex-col items-center justify-center gap-2 overflow-y-auto py-2 lg:flex"
      aria-label="Research turns"
      data-testid="turns-navigator"
    >
      <Tooltip v-for="(line, index) in lines" :key="line.anchor">
        <TooltipTrigger as-child>
          <button
            type="button"
            class="hover:bg-foreground/40 focus-visible:ring-ring/50 h-2 w-9 shrink-0 rounded-full transition-[transform,background-color] duration-150 ease-out will-change-transform focus-visible:ring-2 focus-visible:outline-none motion-reduce:transition-colors"
            :class="active === line.anchor ? 'bg-foreground' : 'bg-foreground/20'"
            :style="{ transform: `scale(${magnification(index)})` }"
            :data-anchor="line.anchor"
            :data-active="active === line.anchor ? 'true' : 'false'"
            :aria-label="line.detail"
            :aria-current="active === line.anchor ? 'location' : undefined"
            data-testid="turns-navigator-line"
            @mouseenter="hovered = index"
            @mouseleave="hovered = -1"
            @focus="hovered = index"
            @blur="hovered = -1"
            @click="scrollTo(line)"
          />
        </TooltipTrigger>
        <TooltipContent side="right" class="max-w-72">
          <p class="leading-snug font-medium">{{ line.label }}</p>
          <p class="text-background/70 text-xs leading-snug">{{ line.detail }}</p>
        </TooltipContent>
      </Tooltip>
    </nav>
  </TooltipProvider>
</template>
