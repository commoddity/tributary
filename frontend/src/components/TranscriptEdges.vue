<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useStickToBottomContext } from 'vue-stick-to-bottom'

const emit = defineEmits<{
  edge: [edge: { atTop: boolean; atBottom: boolean; atHead: boolean }]
  position: [position: { atBottom: boolean; scrollTop: number }]
  unlock: []
}>()

const { scrollRef, contentRef, stopScroll } = useStickToBottomContext()

const locked = ref(false)
const SCROLL_KEYS = new Set(['ArrowUp', 'ArrowDown', 'PageUp', 'PageDown', 'Home', 'End', ' ', 'Spacebar'])

/** theHeadScrollTop is where the scroller must sit for the element marked
 * `data-turn-head` to meet its top edge, clamped by the scroller's own range. */
function theHeadScrollTop(head: HTMLElement): number {
  const scroller = scrollRef.value
  if (!scroller) return 0
  const offset = head.getBoundingClientRect().top - scroller.getBoundingClientRect().top
  const max = Math.max(0, scroller.scrollHeight - scroller.clientHeight)
  return Math.min(max, Math.max(0, offset + scroller.scrollTop))
}

function pinRevealHead() {
  stopScroll()
  const scroller = scrollRef.value
  if (!scroller) return
  const head =
    (scroller.querySelector('[data-reveal-head]') as HTMLElement | null) ??
    (scroller.querySelector('[data-turn-head]') as HTMLElement | null)
  scroller.scrollTop = head === null ? 0 : theHeadScrollTop(head)
}

function scrollToBottom(behavior: 'smooth' | 'instant' | 'auto' = 'smooth') {
  const scroller = scrollRef.value
  if (!scroller) return
  scroller.scrollTo?.({ top: scroller.scrollHeight, behavior })
  if (typeof scroller.scrollTo !== 'function') {
    scroller.scrollTop = scroller.scrollHeight
  }
}

function scrollToTop() {
  stopScroll()
  const scroller = scrollRef.value
  if (!scroller) return
  scroller.scrollTop = 0
}

/** pinElementTop positions the scroller so `target` sits at its top edge,
 * keeping the view fixed on that element while content below resizes. */
const ANCHOR_TOP_CLEARANCE_PX = 40
const ANCHOR_EASE_MS = 780

let anchorFrame: number | undefined

function easeInOut(t: number): number {
  return t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2
}

function prefersReducedMotion(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

/** glideTo eases the scroller to `top` on an ease-in-out curve. The platform's
 * `behavior: 'smooth'` uses its own curve, which reads as a snap-and-stop here. */
function glideTo(scroller: HTMLElement, targetOf: () => number) {
  if (anchorFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(anchorFrame)
    anchorFrame = undefined
  }
  if (prefersReducedMotion() || typeof requestAnimationFrame !== 'function') {
    scroller.scrollTop = targetOf()
    return
  }
  const from = scroller.scrollTop
  const started = performance.now()
  const tick = (now: number) => {
    const progress = Math.min(1, (now - started) / ANCHOR_EASE_MS)
    const top = targetOf()
    scroller.scrollTop = from + (top - from) * easeInOut(progress)
    if (progress < 1) {
      anchorFrame = requestAnimationFrame(tick)
      return
    }
    scroller.scrollTop = targetOf()
    anchorFrame = undefined
  }
  anchorFrame = requestAnimationFrame(tick)
}

/** scrollToAnchor eases the transcript to an element by id, leaving enough clearance
 * that the target's top border lands below the transcript's top fade (32px) rather
 * than inside it, where it would read as dimmed rather than drawn. */
function scrollToAnchor(id: string, behavior: 'smooth' | 'instant' = 'smooth'): boolean {
  const scroller = scrollRef.value
  const target = scroller?.querySelector<HTMLElement>(`[id="${id}"]`) ?? document.getElementById(id)
  if (!scroller || target === null) return false
  stopScroll()
  const targetOf = () => Math.max(0, theHeadScrollTop(target) - ANCHOR_TOP_CLEARANCE_PX)
  if (behavior === 'instant') {
    scroller.scrollTop = targetOf()
    return true
  }
  glideTo(scroller, targetOf)
  return true
}

function pinElementTop(target: HTMLElement | null) {
  stopScroll()
  const scroller = scrollRef.value
  if (!scroller || target === null) return
  scroller.scrollTop = theHeadScrollTop(target)
}

/** pinFlowTop pins the plan row at the top of the scroller when it opens so
 * the expanded plan pushes content below without moving the view. */
function pinFlowTop() {
  const scroller = scrollRef.value
  if (!scroller) return
  const planRow =
    (scroller.querySelector('[data-testid="research-plan-fold-trigger"]') as HTMLElement | null) ??
    (scroller.querySelector('[data-testid="research-plan"]') as HTMLElement | null)
  if (planRow !== null) {
    pinElementTop(planRow)
    return
  }
  scrollToFlowTop()
}

function scrollToFlowTop(): boolean {
  const scroller = scrollRef.value
  if (!scroller) return false
  const flow = scroller.querySelector('[data-testid="research-flow-area"]') as HTMLElement | null
  if (flow === null) return false
  stopScroll()
  scroller.scrollTop = theHeadScrollTop(flow)
  return true
}

const BOTTOM_FADE_CLEARANCE_PX = 64

/** ensureInView scrolls the scroller down by the smallest amount that brings
 * `target` fully inside its viewport above the bottom fade, and leaves it alone when it already fits. */
function ensureInView(target: HTMLElement | null, bottomClearance = 0) {
  const scroller = scrollRef.value
  if (!scroller || target === null) return
  const scrollerRect = scroller.getBoundingClientRect()
  const targetRect = target.getBoundingClientRect()
  if (targetRect.height <= 0 || scrollerRect.height <= 0) return
  const overflowBottom = targetRect.bottom - (scrollerRect.bottom - bottomClearance)
  if (overflowBottom <= 0) return
  const max = Math.max(0, scroller.scrollHeight - scroller.clientHeight)
  const top = Math.min(max, scroller.scrollTop + overflowBottom)
  stopScroll()
  scroller.scrollTo?.({ top, behavior: 'smooth' })
  if (typeof scroller.scrollTo !== 'function') scroller.scrollTop = top
}

function ensureFlowPanelInView() {
  const scroller = scrollRef.value
  if (!scroller) return
  ensureInView(scroller.querySelector('.phase-wrap') as HTMLElement | null, BOTTOM_FADE_CLEARANCE_PX)
}

function pauseAutoScroll() {
  stopScroll()
}

let holdingAutoScroll = false
let holdFrame: number | undefined
let holdExpiry: ReturnType<typeof setTimeout> | undefined
let holdDeadline = 0
const HOLD_SAFETY_MS = 2500

function clearHoldTimers(): void {
  if (holdFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(holdFrame)
  }
  holdFrame = undefined
  if (holdExpiry !== undefined) clearTimeout(holdExpiry)
  holdExpiry = undefined
}

function scheduleHoldRelease(): void {
  if (holdExpiry !== undefined) clearTimeout(holdExpiry)
  const remaining = Math.max(0, holdDeadline - Date.now())
  holdExpiry = setTimeout(() => {
    holdExpiry = undefined
    if (Date.now() >= holdDeadline) releaseAutoScroll()
    else scheduleHoldRelease()
  }, remaining)
}

function holdAutoScroll(durationMs = HOLD_SAFETY_MS): void {
  holdingAutoScroll = true
  stopScroll()
  holdDeadline = Math.max(holdDeadline, Date.now() + durationMs)
  scheduleHoldRelease()
  if (holdFrame !== undefined || typeof requestAnimationFrame !== 'function') return
  const tick = () => {
    holdFrame = undefined
    if (!holdingAutoScroll) return
    stopScroll()
    holdFrame = requestAnimationFrame(tick)
  }
  holdFrame = requestAnimationFrame(tick)
}

function releaseAutoScroll(): void {
  holdingAutoScroll = false
  holdDeadline = 0
  clearHoldTimers()
}

function setScrollLock(value: boolean) {
  locked.value = value
  if (value) stopScroll()
}

/** restorePosition restores the reader's saved position; a saved bottom lands at the
 * newest line, any other position escapes the stick lock first, and the target is
 * reapplied on each content resize until interaction or expiry. */
const RESTORE_WINDOW_MS = 2500
let restoreTarget: { atBottom: boolean; scrollTop: number } | null = null
let restoreUntil = 0

function applyRestore() {
  if (restoreTarget === null) return
  const scroller = scrollRef.value
  if (!scroller) return
  if (restoreTarget.atBottom) {
    // A saved bottom stays in stick mode, so a turn still streaming follows its own lines.
    scroller.scrollTo?.({ top: scroller.scrollHeight, behavior: 'auto' })
    if (typeof scroller.scrollTo !== 'function') scroller.scrollTop = scroller.scrollHeight
    return
  }
  stopScroll()
  scroller.scrollTop = restoreTarget.scrollTop
}

function cancelRestore() {
  restoreTarget = null
  restoreUntil = 0
}

function restorePosition(position: { atBottom: boolean; scrollTop: number }) {
  restoreTarget = { atBottom: position.atBottom, scrollTop: Math.max(0, position.scrollTop) }
  restoreUntil = Date.now() + RESTORE_WINDOW_MS
  applyRestore()
  if (typeof requestAnimationFrame !== 'function') return
  let frames = 0
  const tick = () => {
    if (restoreTarget === null || Date.now() > restoreUntil) {
      cancelRestore()
      return
    }
    applyRestore()
    frames += 1
    if (frames < 120) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
}

defineExpose({
  pinRevealHead,
  scrollToBottom,
  scrollToTop,
  scrollToFlowTop,
  pinFlowTop,
  pinElementTop,
  scrollToAnchor,
  ensureInView,
  ensureFlowPanelInView,
  pauseAutoScroll,
  holdAutoScroll,
  releaseAutoScroll,
  restorePosition,
  setScrollLock,
  scrollRef,
})

let removeScroll: (() => void) | undefined
let removeLock: (() => void) | undefined
let resize: ResizeObserver | undefined

function read() {
  const el = scrollRef.value
  if (!el) return
  const atTop = el.scrollTop <= 2
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight <= 2
  const head =
    (el.querySelector('[data-reveal-head]') as HTMLElement | null) ??
    (el.querySelector('[data-turn-head]') as HTMLElement | null)
  const headRect = head?.getBoundingClientRect()
  const atHead =
    headRect !== undefined &&
    el.clientWidth > 0 &&
    headRect.height > 0 &&
    Math.abs(headRect.top - el.getBoundingClientRect().top) <= 2
  emit('edge', { atTop, atBottom, atHead })
}

function attachLock(el: HTMLElement) {
  removeLock?.()
  const onWheel = (event: WheelEvent) => {
    cancelRestore()
    if (!locked.value) return
    event.preventDefault()
  }
  const onTouch = (event: TouchEvent) => {
    cancelRestore()
    if (!locked.value) return
    event.preventDefault()
  }
  const onKey = (event: KeyboardEvent) => {
    if (SCROLL_KEYS.has(event.key)) cancelRestore()
    if (!locked.value || !SCROLL_KEYS.has(event.key)) return
    event.preventDefault()
  }
  const onPointerDown = () => cancelRestore()
  el.addEventListener('wheel', onWheel, { passive: false, capture: true })
  el.addEventListener('touchmove', onTouch, { passive: false, capture: true })
  el.addEventListener('pointerdown', onPointerDown, { capture: true })
  el.addEventListener('keydown', onKey, { capture: true })
  removeLock = () => {
    el.removeEventListener('wheel', onWheel, true)
    el.removeEventListener('touchmove', onTouch, true)
    el.removeEventListener('pointerdown', onPointerDown, true)
    el.removeEventListener('keydown', onKey, true)
  }
}

function attach() {
  removeScroll?.()
  removeLock?.()
  removeLock = undefined
  resize?.disconnect()
  const el = scrollRef.value
  const content = contentRef.value
  if (!el) return
  const onScroll = () => {
    read()
    if (locked.value || restoreTarget !== null) return
    emit('position', {
      atBottom: el.scrollHeight - el.scrollTop - el.clientHeight <= 2,
      scrollTop: el.scrollTop,
    })
  }
  el.addEventListener('scroll', onScroll, { passive: true })
  removeScroll = () => el.removeEventListener('scroll', onScroll)
  attachLock(el)
  if (content) {
    resize = new ResizeObserver(() => {
      if (holdingAutoScroll) stopScroll()
      read()
      if (restoreTarget !== null) applyRestore()
    })
    resize.observe(content)
  }
  read()
}

watch([scrollRef, contentRef], attach, { immediate: true })

onBeforeUnmount(() => {
  if (anchorFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(anchorFrame)
    anchorFrame = undefined
  }
  clearHoldTimers()
  removeScroll?.()
  removeLock?.()
  resize?.disconnect()
})
</script>

<template>
  <span class="hidden" :data-scroll-locked="locked ? 'true' : undefined" />
</template>
