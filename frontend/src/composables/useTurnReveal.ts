import { computed, nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'

import TranscriptEdges from '@/components/TranscriptEdges.vue'
import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'

export function useTurnReveal(options: {
  messages: Ref<ChatMessage[]>
  isLoadingThread: () => boolean
  planSpent: (payload: ResearchTurnPayload) => boolean
  planStopped: (payload: ResearchTurnPayload) => boolean
}) {
  const { messages, isLoadingThread, planSpent, planStopped } = options

/** planFinishing holds the flow stack up for two seconds when planning ends, so the
 * last status line says the plan is about to be written before the plan animates in. */
const planFinishing = ref(false)
let planFinishingTimer: ReturnType<typeof setTimeout> | undefined
const PLAN_FINISHING_MS = 1400
const HANDOFF_PROGRESS_SHARE = 0.15
/** revealProgress is the live 0-1 progress of whichever plan or report is currently
 * revealing; the top progress bar shows it so the reader knows when scroll unlocks. */
const revealProgress = ref(0)
const revealActive = ref(false)
let handoffProgressTimer: ReturnType<typeof setInterval> | undefined
const HANDOFF_PROGRESS_STEP_MS = 50
const revealedLockKeys = new Set<string>()
const dismissedRevealKeys = new Set<string>()
const revealLockTimers = new Map<string, ReturnType<typeof setTimeout>>()
const REVEAL_LOCK_FALLBACK_MS = 12000
let scrollLockHolders = 0
let revealPinFrame: number | undefined

function stopRevealPin(): void {
  if (revealPinFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(revealPinFrame)
  }
  revealPinFrame = undefined
}

function startRevealPin(): void {
  if (revealPinFrame !== undefined || typeof requestAnimationFrame !== 'function') return
  const tick = () => {
    if (scrollLockHolders === 0) {
      revealPinFrame = undefined
      return
    }
    transcriptRef.value?.pinRevealHead()
    revealPinFrame = requestAnimationFrame(tick)
  }
  revealPinFrame = requestAnimationFrame(tick)
}

function clearHandoffProgress(): void {
  if (handoffProgressTimer !== undefined) clearInterval(handoffProgressTimer)
  handoffProgressTimer = undefined
}

function startHandoffProgress(): void {
  clearHandoffProgress()
  revealActive.value = true
  revealProgress.value = 0
  const start = typeof performance !== 'undefined' ? performance.now() : Date.now()
  handoffProgressTimer = setInterval(() => {
    const now = typeof performance !== 'undefined' ? performance.now() : Date.now()
    const elapsed = now - start
    revealProgress.value = Math.min(HANDOFF_PROGRESS_SHARE, (elapsed / PLAN_FINISHING_MS) * HANDOFF_PROGRESS_SHARE)
  }, HANDOFF_PROGRESS_STEP_MS)
}

function clearPlanFinishing(): void {
  if (planFinishingTimer !== undefined) clearTimeout(planFinishingTimer)
  planFinishingTimer = undefined
  planFinishing.value = false
  clearHandoffRelease()
  releaseRevealLock('handoff:plan')
  clearHandoffProgress()
}

function planHandoffActive(): boolean {
  if (import.meta.env.MODE === 'test') return false
  if (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  ) {
    return false
  }
  return true
}

function startPlanFinishing(): void {
  if (!planHandoffActive()) return
  clearPlanFinishing()
  planFinishing.value = true
  acquireRevealLock('handoff:plan')
  startHandoffProgress()
  planFinishingTimer = setTimeout(() => {
    planFinishingTimer = undefined
    planFinishing.value = false
    clearHandoffProgress()
    revealActive.value = true
    revealProgress.value = HANDOFF_PROGRESS_SHARE
  }, PLAN_FINISHING_MS)
}

const transcriptAtTop = ref(true)
const transcriptAtBottom = ref(true)
const transcriptAtHead = ref(true)

const revealedTurnKeys = ref(new Set<string>())
/** reportRevealReady stays false during the two-second done handoff so the finished
 * report does not mount and reveal until the flow stack has said it is ready. */
const reportRevealHold = ref(false)
const reportFinishing = ref(false)
let reportFinishingTimer: ReturnType<typeof setTimeout> | undefined
const REPORT_FINISHING_MS = 1400

function clearReportFinishing(): void {
  if (reportFinishingTimer !== undefined) clearTimeout(reportFinishingTimer)
  reportFinishingTimer = undefined
  clearReportFinishingSafety()
  reportFinishing.value = false
  reportRevealHold.value = false
  reportFinishingElapsed = false
  reportFlowSettled = false
  clearHandoffRelease()
  releaseRevealLock('handoff:report')
  clearHandoffProgress()
}

let reportFinishingElapsed = false
let reportFlowSettled = false
let reportFinishingSafetyTimer: ReturnType<typeof setTimeout> | undefined
const REPORT_FINISHING_SAFETY_MS = 5000

function clearReportFinishingSafety(): void {
  if (reportFinishingSafetyTimer !== undefined) clearTimeout(reportFinishingSafetyTimer)
  reportFinishingSafetyTimer = undefined
}

function releaseReportFinishing(): void {
  reportFinishing.value = false
  reportRevealHold.value = false
  reportFinishingElapsed = false
  reportFlowSettled = false
  clearHandoffProgress()
  revealActive.value = true
  revealProgress.value = 0.15
}

function maybeReleaseReportFinishing(): void {
  if (!reportFinishing.value) return
  if (!reportFinishingElapsed || !reportFlowSettled) return
  if (reportFinishingTimer !== undefined) clearTimeout(reportFinishingTimer)
  reportFinishingTimer = undefined
  clearReportFinishingSafety()
  releaseReportFinishing()
}

function noteReportFlowSettled(): void {
  reportFlowSettled = true
  maybeReleaseReportFinishing()
}

function startReportFinishing(): void {
  if (!planHandoffActive() || reportFinishing.value) return
  reportFinishing.value = true
  reportRevealHold.value = true
  reportFinishingElapsed = false
  acquireRevealLock('handoff:report')
  startHandoffProgress()
  reportFinishingTimer = setTimeout(() => {
    reportFinishingTimer = undefined
    reportFinishingElapsed = true
    maybeReleaseReportFinishing()
  }, REPORT_FINISHING_MS)
  clearReportFinishingSafety()
  reportFinishingSafetyTimer = setTimeout(() => {
    reportFinishingSafetyTimer = undefined
    reportFinishingElapsed = true
    reportFlowSettled = true
    maybeReleaseReportFinishing()
  }, REPORT_FINISHING_SAFETY_MS)
}

const revealBarVisible = computed(
  () => revealActive.value || planFinishing.value || reportFinishing.value,
)

function turnRevealKey(message: { id?: string; kind?: string }): string {
  return `${message.id ?? ''}:${message.kind ?? ''}`
}

function turnRevealKeys(): Set<string> {
  const keys = new Set<string>()
  for (const message of messages.value) {
    if (message.role === 'assistant') {
      keys.add(turnRevealKey(message))
    }
  }
  return keys
}

function suppressExistingTurnReveals(only?: Set<string>) {
  for (const key of only ?? turnRevealKeys()) {
    revealedTurnKeys.value.add(key)
  }
}

function isRevealableTurn(message: { role?: string; kind?: string; streaming?: boolean; payload?: ResearchTurnPayload }): boolean {
  if (message.streaming) return false
  if (message.role !== 'assistant') return false
  if (message.kind === 'research_progress') return false
  if (message.kind === 'research_plan' && message.payload) {
    if (planSpent(message.payload) || planStopped(message.payload)) return false
  }
  return true
}

function shouldRevealTurn(message: { id?: string; role?: string; kind?: string; streaming?: boolean; payload?: ResearchTurnPayload }): boolean {
  if (import.meta.env.MODE === 'test') return false
  if (isLoadingThread()) return false
  if (!isRevealableTurn(message)) return false
  if (reportRevealHold.value && message.kind === 'research_report') return false
  const key = turnRevealKey(message)
  if (revealedTurnKeys.value.has(key)) return false
  if (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  ) {
    return false
  }
  return true
}


function clearRevealLockTimer(key: string): void {
  const timer = revealLockTimers.get(key)
  if (timer === undefined) return
  clearTimeout(timer)
  revealLockTimers.delete(key)
}

function setRevealLockTimer(key: string): void {
  clearRevealLockTimer(key)
  revealLockTimers.set(
    key,
    setTimeout(() => {
      revealLockTimers.delete(key)
      if (!revealedLockKeys.delete(key)) return
      scrollLockHolders = Math.max(0, scrollLockHolders - 1)
      if (scrollLockHolders === 0) {
        stopRevealPin()
        transcriptRef.value?.setScrollLock(false)
        revealProgress.value = 1
        revealActive.value = false
      }
    }, REVEAL_LOCK_FALLBACK_MS),
  )
}

function releaseRevealLock(key: string) {
  clearRevealLockTimer(key)
  if (!revealedLockKeys.delete(key)) return
  scrollLockHolders = Math.max(0, scrollLockHolders - 1)
  if (scrollLockHolders === 0) {
    stopRevealPin()
    transcriptRef.value?.setScrollLock(false)
    revealProgress.value = 1
    revealActive.value = false
  }
}

let handoffReleaseTimer: ReturnType<typeof setTimeout> | undefined

function clearHandoffRelease(): void {
  if (handoffReleaseTimer !== undefined) clearTimeout(handoffReleaseTimer)
  handoffReleaseTimer = undefined
}

function scheduleHandoffRelease(key: string): void {
  clearHandoffRelease()
  handoffReleaseTimer = setTimeout(() => {
    handoffReleaseTimer = undefined
    releaseRevealLock(key)
  }, 4000)
}

type LockAcquisition = 'existing' | 'transferred' | 'fresh'

function acquireRevealLock(key: string): LockAcquisition {
  if (revealedLockKeys.has(key)) return 'existing'
  const handoffKey = key.startsWith('handoff:') ? key : null
  if (handoffKey === null) {
    clearHandoffRelease()
    for (const pending of ['handoff:plan', 'handoff:report']) {
      if (revealedLockKeys.delete(pending)) {
        revealedLockKeys.add(key)
        return 'transferred'
      }
    }
  } else if (revealedLockKeys.has(handoffKey)) {
    return 'existing'
  }
  revealedLockKeys.add(key)
  if (scrollLockHolders === 0) {
    transcriptRef.value?.setScrollLock(true)
  }
  scrollLockHolders += 1
  startRevealPin()
  if (handoffKey !== null) scheduleHandoffRelease(handoffKey)
  else setRevealLockTimer(key)
  return 'fresh'
}

function onRevealTick(message: { id?: string; kind?: string }) {
  const key = turnRevealKey(message)
  if (dismissedRevealKeys.has(key)) return
  clearHandoffProgress()
  const state = acquireRevealLock(key)
  revealActive.value = true
  if (state === 'fresh') revealProgress.value = 0
  void nextTick(() => transcriptRef.value?.pinRevealHead())
}

function onRevealProgress(message: { id?: string; kind?: string }, value: number) {
  const key = turnRevealKey(message)
  if (dismissedRevealKeys.has(key)) return
  clearHandoffProgress()
  const state = acquireRevealLock(key)
  revealActive.value = true
  const clamped = Math.max(0, Math.min(1, value))
  if (state === 'fresh') revealProgress.value = clamped
  else if (state === 'transferred') revealProgress.value = Math.max(0.15, clamped)
  else revealProgress.value = Math.max(revealProgress.value, clamped)
}

function onTranscriptUnlock() {
  for (const key of revealedLockKeys) dismissedRevealKeys.add(key)
  revealedLockKeys.clear()
  for (const timer of revealLockTimers.values()) clearTimeout(timer)
  revealLockTimers.clear()
  scrollLockHolders = 0
  revealProgress.value = 1
  revealActive.value = false
  clearHandoffProgress()
  stopRevealPin()
  transcriptRef.value?.setScrollLock(false)
}

function onRevealDone(message: { id?: string; kind?: string }) {
  const key = turnRevealKey(message)
  revealedTurnKeys.value.add(key)
  clearHandoffProgress()
  releaseRevealLock(key)
  if (scrollLockHolders === 0) {
    revealProgress.value = 1
    revealActive.value = false
  }
}

function releaseStaleRevealLocks() {
  for (const key of [...revealedLockKeys]) {
    if (key.startsWith('handoff:')) continue
    if (!messages.value.some((message) => turnRevealKey(message) === key)) {
      releaseRevealLock(key)
    }
  }
}

watch(() => messages.value.map((message) => turnRevealKey(message)), releaseStaleRevealLocks)

function onTranscriptEdge(edge: { atTop: boolean; atBottom: boolean; atHead: boolean }) {
  transcriptAtTop.value = edge.atTop
  transcriptAtBottom.value = edge.atBottom
  transcriptAtHead.value = edge.atHead
}

/** transcriptRef drives the scroll to a turn's first line. */
const transcriptRef = ref<InstanceType<typeof TranscriptEdges> | null>(null)

watch(transcriptRef, (value) => {
  if (value === null && scrollLockHolders > 0) {
    revealedLockKeys.clear()
    for (const timer of revealLockTimers.values()) clearTimeout(timer)
    revealLockTimers.clear()
    scrollLockHolders = 0
    stopRevealPin()
    clearHandoffRelease()
  }
})

  onBeforeUnmount(() => {
    clearPlanFinishing()
    clearReportFinishing()
    stopRevealPin()
    clearHandoffRelease()
  })

  return {
    planFinishing,
    revealProgress,
    startPlanFinishing,
    clearPlanFinishing,
    transcriptAtTop,
    transcriptAtBottom,
    transcriptAtHead,
    revealedTurnKeys,
    reportRevealHold,
    reportFinishing,
    clearReportFinishing,
    startReportFinishing,
    noteReportFlowSettled,
    revealBarVisible,
    turnRevealKey,
    turnRevealKeys,
    suppressExistingTurnReveals,
    shouldRevealTurn,
    onRevealTick,
    onRevealProgress,
    onTranscriptUnlock,
    onRevealDone,
    onTranscriptEdge,
    transcriptRef,
    stopRevealPin,
    clearHandoffRelease,
  }
}
