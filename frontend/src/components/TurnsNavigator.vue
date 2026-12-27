<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ChevronDownIcon, ChevronUpIcon } from '@lucide/vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { researchReportHeading, roundWord } from '@/lib/continue-prompt'
import { methodShowsPlan } from '@/lib/method-label'

export type NavigatorTurn = {
  jobId: string
  /** question is what this turn asked, so its tooltip names the section it opens. */
  question?: string
  /** summary is what its report concluded, shown under the report line's tooltip. */
  summary?: string
  /** method is the job's research method, so a turn with no plan can omit that line. */
  method?: string
}

const props = withDefaults(defineProps<{
  turns: NavigatorTurn[]
  /** left is the rail's inset from the viewport, tracking the open conversations panel. */
  left?: string
}>(), {
  left: '0.5rem',
})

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
    if (methodShowsPlan(turn.method)) {
      out.push({
        jobId: turn.jobId,
        phase: 'plan',
        anchor: `phase-${turn.jobId}-plan`,
        label: n <= 1 ? 'Research plan' : `Research plan - Round ${roundWord(n)}`,
        detail:
          shortQuestion === ''
            ? 'The research plan this turn proposed, with its questions and focus works.'
            : `The plan this turn proposed: ${shortQuestion}`,
      })
    }
    out.push({
      jobId: turn.jobId,
      phase: 'report',
      anchor: `phase-${turn.jobId}-report`,
      label: researchReportHeading(n),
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

const active = ref('')
const revealed = ref(false)

const READING_LINE_SHARE = 0.35

let scroller: HTMLElement | null = null
let detachScroll: (() => void) | undefined
let measureFrame: number | undefined

function transcriptScroller(): HTMLElement | null {
  const root = document.querySelector<HTMLElement>('[role="log"]')
  if (root === null) return null
  const inner = root.querySelector<HTMLElement>('div[style*="overflow"]')
  return inner ?? root
}

function readingLineTop(box: DOMRect): number {
  return box.top + box.height * READING_LINE_SHARE
}

function lineElement(entry: Line): HTMLElement | null {
  const primary = document.getElementById(entry.anchor)
  if (primary !== null) return primary
  if (entry.phase !== 'plan') return null
  return (
    document.getElementById(`phase-${entry.jobId}-reading`) ??
    document.getElementById(`phase-${entry.jobId}-start`)
  )
}

function measure() {
  const box = scroller?.getBoundingClientRect()
  if (!scroller || !box) return
  const line = readingLineTop(box)
  let current = ''
  for (const entry of lines.value) {
    const element = lineElement(entry)
    if (element === null) continue
    if (element.getBoundingClientRect().top <= line) current = entry.anchor
  }
  if (current === '') current = lines.value[0]?.anchor ?? ''
  if (current !== '' && current !== active.value) active.value = current
}

function scheduleMeasure() {
  measure()
  if (measureFrame !== undefined || typeof requestAnimationFrame !== 'function') return
  measureFrame = requestAnimationFrame(() => {
    measureFrame = undefined
    measure()
  })
}

function attach() {
  detachScroll?.()
  detachScroll = undefined
  scroller = transcriptScroller()
  scroller?.addEventListener('scroll', scheduleMeasure, { passive: true })
  detachScroll = () => scroller?.removeEventListener('scroll', scheduleMeasure)
  measure()
}

function scrollTo(line: Line) {
  active.value = line.anchor
  emit('scroll-to', line.jobId, line.phase)
}

const activeIndex = computed(() => lines.value.findIndex((line) => line.anchor === active.value))

const canStep = computed(() => activeIndex.value >= 0)

function step(delta: -1 | 1) {
  const list = lines.value
  if (list.length === 0) return
  const from = activeIndex.value
  const next = from < 0 ? (delta > 0 ? 0 : list.length - 1) : from + delta
  if (next < 0 || next >= list.length) return
  const line = list[next]!
  scrollTo(line)
}

onMounted(async () => {
  await nextTick()
  revealed.value = true
  attach()
})

watch(lines, async () => {
  await nextTick()
  attach()
})

onBeforeUnmount(() => {
  detachScroll?.()
  detachScroll = undefined
  if (measureFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(measureFrame)
    measureFrame = undefined
  }
})
</script>

<template>
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <nav
      v-if="lines.length > 0"
      class="fixed top-1/2 z-30 hidden max-h-[70vh] w-12 -translate-y-1/2 flex-col items-center justify-center gap-2 overflow-y-auto py-2 transition-[left,opacity] duration-500 ease-in-out motion-reduce:transition-none lg:flex"
      :class="revealed ? 'opacity-100' : 'opacity-0'"
      :style="{ left: props.left }"
      aria-label="Research turns"
      data-testid="turns-navigator"
    >
      <button
        type="button"
        class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 inline-flex size-8 shrink-0 items-center justify-center rounded-full focus-visible:ring-2 focus-visible:outline-none disabled:opacity-30"
        :disabled="!canStep || activeIndex <= 0"
        aria-label="Previous section"
        data-testid="turns-navigator-prev"
        @click="step(-1)"
      >
        <ChevronUpIcon aria-hidden="true" class="size-[1.4rem]" />
      </button>
      <Tooltip v-for="line in lines" :key="line.anchor">
        <TooltipTrigger as-child>
          <button
            type="button"
            class="hover:bg-foreground/40 focus-visible:ring-ring/50 h-2 w-9 shrink-0 rounded-full transition-colors focus-visible:ring-2 focus-visible:outline-none"
            :class="active === line.anchor ? 'bg-foreground' : 'bg-foreground/20'"
            :data-anchor="line.anchor"
            :data-active="active === line.anchor ? 'true' : 'false'"
            :aria-label="`${line.label}. ${line.detail}`"
            :data-label="line.label"
            :aria-current="active === line.anchor ? 'location' : undefined"
            data-testid="turns-navigator-line"
            @click="scrollTo(line)"
          />
        </TooltipTrigger>
        <TooltipContent side="right" class="max-w-72">
          <p class="leading-snug font-medium">{{ line.label }}</p>
          <p class="text-background/70 text-xs leading-snug">{{ line.detail }}</p>
        </TooltipContent>
      </Tooltip>
      <button
        type="button"
        class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 inline-flex size-8 shrink-0 items-center justify-center rounded-full focus-visible:ring-2 focus-visible:outline-none disabled:opacity-30"
        :disabled="!canStep || activeIndex >= lines.length - 1"
        aria-label="Next section"
        data-testid="turns-navigator-next"
        @click="step(1)"
      >
        <ChevronDownIcon aria-hidden="true" class="size-[1.4rem]" />
      </button>
    </nav>
  </TooltipProvider>
</template>
