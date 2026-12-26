import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'

export const PANEL_STORAGE_KEYS = {
  leftWidth: 'tributary.panel.left_width',
  leftCollapsed: 'tributary.panel.left_collapsed',
  rightWidth: 'tributary.panel.right_width',
  rightCollapsed: 'tributary.panel.right_collapsed',
} as const

export type PanelSide = 'left' | 'right'

export const PANEL_BOUNDS: Record<PanelSide, { min: number; max: number; defaultWidth: number }> = {
  left: { min: 180, max: 256, defaultWidth: 256 },
  right: { min: 280, max: 720, defaultWidth: 384 },
}

/** The chat column's reading measure (`max-w-3xl`), in pixels. */
export const CHAT_COLUMN = 768

/** Room the top right capsule needs beside the chat column. */
export const CAPSULE = 200

/** Breathing room between the capsule and the chat column. */
export const CAPSULE_MARGIN = 16

/** The right panel's one width: what the viewport can spare beside the chat column. */
export function rightPanelWidth(input: {
  viewport: number
  leftWidth: number
  leftCollapsed: boolean
}): number {
  const left = input.leftCollapsed ? 0 : input.leftWidth
  const spare = input.viewport - left - CHAT_COLUMN - CAPSULE - CAPSULE_MARGIN
  const { min, max } = PANEL_BOUNDS.right
  return Math.min(max, Math.max(min, Math.round(spare)))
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

  const leftWidth = ref(readWidth(PANEL_STORAGE_KEYS.leftWidth, bounds.left.defaultWidth, bounds.left.min, bounds.left.max))
  const leftCollapsed = ref(readCollapsed(PANEL_STORAGE_KEYS.leftCollapsed))
  const viewportWidth = ref(typeof window === 'undefined' ? 0 : window.innerWidth)
  const rightWidth = computed(() => rightPanelWidth({
    viewport: viewportWidth.value,
    leftWidth: leftWidth.value,
    leftCollapsed: leftCollapsed.value,
  }))
  const rightCollapsed = ref(readCollapsed(PANEL_STORAGE_KEYS.rightCollapsed, isOverlayViewport()))

  // Watched rather than written from setCollapsed alone, because a view also assigns the
  // refs directly (a citation opening the pane, the strip's own toggle). A write that
  // only some callers perform left the stored state stale.
  watch(leftWidth, (width) => write(PANEL_STORAGE_KEYS.leftWidth, String(width)))
  watch(leftCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.leftCollapsed, String(collapsed)))
  watch(rightCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.rightCollapsed, String(collapsed)))

  function clamp(side: PanelSide, width: number): number {
    const { min, max } = bounds[side]
    return Math.min(max, Math.max(min, Math.round(width)))
  }

  function setWidth(side: PanelSide, width: number): void {
    if (side === 'left') {
      leftWidth.value = clamp(side, width)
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

  const widths: Record<PanelSide, Ref<number>> = { left: leftWidth, right: rightWidth }
  const collapsed: Record<PanelSide, Ref<boolean>> = { left: leftCollapsed, right: rightCollapsed }

  return { leftWidth, leftCollapsed, rightWidth, rightCollapsed, widths, collapsed, bounds, clamp, setWidth, setCollapsed, toggle }
}
