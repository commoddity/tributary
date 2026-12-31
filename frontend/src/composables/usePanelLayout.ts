import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'

export const PANEL_STORAGE_KEYS = {
  leftWidth: 'ui.panel.left_width',
  leftCollapsed: 'ui.panel.left_collapsed',
  rightWidth: 'ui.panel.right_width',
  rightCollapsed: 'ui.panel.right_collapsed',
} as const

export type PanelSide = 'left' | 'right'

export const PANEL_BOUNDS: Record<PanelSide, { min: number; max: number; defaultWidth: number }> = {
  left: { min: 180, max: 256, defaultWidth: 256 },
  right: { min: 280, max: 720, defaultWidth: 384 },
}

/** The chat column's reading measure (`max-w-[55rem]`), in pixels. */
export const CHAT_COLUMN = 880

/** Typical width of the two-icon left capsule. */
export const LEFT_CAPSULE = 84

/** Typical width of the two-icon right capsule. */
export const RIGHT_CAPSULE = 84

/** Inset of an open-side capsule from its panel or the viewport edge (`0.5rem`). */
export const CAPSULE_INSET = 8

/** Left offset of the left capsule when the conversations panel is closed (`2.75rem + 1rem`). */
export const LEFT_COLLAPSED_CAPSULE_LEFT = 60

/** Breathing room between a capsule and the centred research question. */
export const CAPSULE_MARGIN = 8

/** Inline pad on the research question card (`px-4`), so a capsule can sit 8px from the card itself. */
export const QUESTION_INLINE_PAD = 16

/** Widest the conversations panel may grow when the source panel is closed. */
export const LEFT_WIDE_MAX = 480

/** Share of that spare-room width kept when only the conversations panel is open. */
export const LEFT_ONLY_WIDTH_RATIO = 0.75

export function leftCapsuleLane(input: {
  leftCollapsed: boolean
  leftCapsuleWidth: number
  rightOpen?: boolean
}): number {
  const start = input.leftCollapsed ? LEFT_COLLAPSED_CAPSULE_LEFT : CAPSULE_INSET
  const lane = start + input.leftCapsuleWidth + CAPSULE_MARGIN
  if (!input.leftCollapsed && input.rightOpen) {
    return lane - QUESTION_INLINE_PAD
  }
  return lane
}

export function rightCapsuleLane(rightCapsuleWidth: number, leftCollapsed = false): number {
  const start = leftCollapsed ? LEFT_COLLAPSED_CAPSULE_LEFT : CAPSULE_INSET
  return start + rightCapsuleWidth + CAPSULE_MARGIN - QUESTION_INLINE_PAD
}

/** Pads that keep the centred question the same gap from both capsules. */
export function chatColumnPads(input: {
  leftCollapsed: boolean
  leftCapsuleWidth: number
  rightCapsuleWidth: number
  rightOpen?: boolean
}): { left: number; right: number } {
  return {
    left: leftCapsuleLane(input),
    right: rightCapsuleLane(input.rightCapsuleWidth, input.leftCollapsed),
  }
}

/** The left panel's open width: the stored preference, or the spare room when the source panel is closed. */
export function leftPanelWidth(input: {
  viewport: number
  rightCollapsed: boolean
  preferred: number
  leftCapsuleWidth?: number
  rightCapsuleWidth?: number
}): number {
  const preferred = Math.min(
    PANEL_BOUNDS.left.max,
    Math.max(PANEL_BOUNDS.left.min, Math.round(input.preferred)),
  )
  if (!input.rightCollapsed) return preferred
  const pads = chatColumnPads({
    leftCollapsed: false,
    rightOpen: false,
    leftCapsuleWidth: input.leftCapsuleWidth ?? LEFT_CAPSULE,
    rightCapsuleWidth: input.rightCapsuleWidth ?? RIGHT_CAPSULE,
  })
  const spare = Math.round(input.viewport - pads.left - pads.right - CHAT_COLUMN)
  const wide = Math.min(LEFT_WIDE_MAX, Math.max(preferred, spare))
  return Math.max(preferred, Math.round(wide * LEFT_ONLY_WIDTH_RATIO))
}

/** The right panel's one width: what the viewport can spare beside the question and both capsule lanes. */
export function rightPanelWidth(input: {
  viewport: number
  leftWidth: number
  leftCollapsed: boolean
  leftCapsuleWidth?: number
  rightCapsuleWidth?: number
}): number {
  const left = input.leftCollapsed ? 0 : input.leftWidth
  const pads = chatColumnPads({
    leftCollapsed: input.leftCollapsed,
    rightOpen: true,
    leftCapsuleWidth: input.leftCapsuleWidth ?? LEFT_CAPSULE,
    rightCapsuleWidth: input.rightCapsuleWidth ?? RIGHT_CAPSULE,
  })
  const room = input.viewport - left - pads.left - pads.right
  const { min, max } = PANEL_BOUNDS.right
  if (room >= CHAT_COLUMN + min) {
    return Math.min(max, Math.round(room - CHAT_COLUMN))
  }
  if (room >= min) {
    return min
  }
  return Math.max(0, Math.round(room))
}

export function capsuleQuestionGaps(input: {
  viewport: number
  leftWidth: number
  leftCollapsed: boolean
  rightOpen: boolean
  rightWidth: number
  leftCapsuleWidth: number
  rightCapsuleWidth: number
  questionWidth: number
}): { left: number; right: number } {
  const leftPanel = input.leftCollapsed ? 0 : input.leftWidth
  const rightPanel = input.rightOpen ? input.rightWidth : 0
  const chatLeft = leftPanel
  const chatWidth = input.viewport - leftPanel - rightPanel
  const pads = chatColumnPads(input)
  const contentLeft = chatLeft + pads.left
  const contentWidth = Math.max(0, chatWidth - pads.left - pads.right)
  const question = Math.min(input.questionWidth, contentWidth)
  const questionLeft = contentLeft + (contentWidth - question) / 2
  const questionRight = questionLeft + question
  const leftCapsuleRight =
    (input.leftCollapsed ? LEFT_COLLAPSED_CAPSULE_LEFT : leftPanel + CAPSULE_INSET) +
    input.leftCapsuleWidth
  const rightCapsuleLeft =
    input.viewport - rightPanel - CAPSULE_INSET - input.rightCapsuleWidth
  return {
    left: questionLeft - leftCapsuleRight,
    right: rightCapsuleLeft - questionRight,
  }
}

function readWidth(key: string, fallback: number, min: number, max: number): number {
  try {
    const raw = localStorage.getItem(key)
    if (raw === null) {
      return fallback
    }
    const parsed = Number(raw)
    if (!Number.isFinite(parsed)) {
      return fallback
    }
    return Math.min(max, Math.max(min, Math.round(parsed)))
  } catch {
    return fallback
  }
}

function readCollapsed(key: string, fallback = false): boolean {
  try {
    const raw = localStorage.getItem(key)
    if (raw === null) {
      return fallback
    }
    return raw === 'true'
  } catch {
    return fallback
  }
}

function write(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    // Storage can be unavailable (private mode, quota, test stubs).
  }
}

function isOverlayViewport(): boolean {
  return typeof window !== 'undefined' && typeof window.matchMedia === 'function' && !window.matchMedia('(min-width: 1024px)').matches
}

export function usePanelLayout() {
  const bounds = PANEL_BOUNDS

  const leftPreferred = ref(readWidth(PANEL_STORAGE_KEYS.leftWidth, bounds.left.defaultWidth, bounds.left.min, bounds.left.max))
  const leftCollapsed = ref(readCollapsed(PANEL_STORAGE_KEYS.leftCollapsed))
  const viewportWidth = ref(typeof window === 'undefined' ? 0 : window.innerWidth)
  const rightCollapsed = ref(readCollapsed(PANEL_STORAGE_KEYS.rightCollapsed, isOverlayViewport()))
  const leftWidth = computed(() => leftPanelWidth({
    viewport: viewportWidth.value,
    rightCollapsed: rightCollapsed.value,
    preferred: leftPreferred.value,
    leftCapsuleWidth: LEFT_CAPSULE,
    rightCapsuleWidth: RIGHT_CAPSULE,
  }))
  const rightWidth = computed(() => rightPanelWidth({
    viewport: viewportWidth.value,
    leftWidth: leftWidth.value,
    leftCollapsed: leftCollapsed.value,
    leftCapsuleWidth: LEFT_CAPSULE,
    rightCapsuleWidth: RIGHT_CAPSULE,
  }))

  // Watched rather than written from setCollapsed alone, because a view also assigns the
  // refs directly (a citation opening the pane, the strip's own toggle). A write that
  // only some callers perform left the stored state stale.
  watch(leftPreferred, (width) => write(PANEL_STORAGE_KEYS.leftWidth, String(width)))
  watch(leftCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.leftCollapsed, String(collapsed)))
  watch(rightCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.rightCollapsed, String(collapsed)))

  function clamp(side: PanelSide, width: number): number {
    const { min, max } = bounds[side]
    return Math.min(max, Math.max(min, Math.round(width)))
  }

  function setWidth(side: PanelSide, width: number): void {
    if (side === 'left') {
      leftPreferred.value = clamp(side, width)
    }
  }

  function setCollapsed(side: PanelSide, collapsed: boolean): void {
    if (side === 'left') {
      leftCollapsed.value = collapsed
      return
    }
    rightCollapsed.value = collapsed
  }

  function toggle(side: PanelSide): void {
    setCollapsed(side, !(side === 'left' ? leftCollapsed.value : rightCollapsed.value))
  }

  function onViewportResize() {
    viewportWidth.value = window.innerWidth
  }

  onMounted(() => {
    window.addEventListener('resize', onViewportResize)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('resize', onViewportResize)
  })

  const widths: Record<PanelSide, Ref<number>> = { left: leftPreferred, right: rightWidth }
  const collapsed: Record<PanelSide, Ref<boolean>> = { left: leftCollapsed, right: rightCollapsed }

  return { leftWidth, leftCollapsed, rightWidth, rightCollapsed, widths, collapsed, bounds, clamp, setWidth, setCollapsed, toggle }
}
