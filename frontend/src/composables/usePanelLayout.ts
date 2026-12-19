import { ref, watch, type Ref } from 'vue'

export const PANEL_STORAGE_KEYS = {
  leftWidth: 'tributary.panel.left_width',
  leftCollapsed: 'tributary.panel.left_collapsed',
  rightWidth: 'tributary.panel.right_width',
  rightCollapsed: 'tributary.panel.right_collapsed',
} as const

export type PanelSide = 'left' | 'right'

export const PANEL_BOUNDS: Record<PanelSide, { min: number; max: number; defaultWidth: number }> = {
  left: { min: 180, max: 480, defaultWidth: 256 },
  right: { min: 280, max: 720, defaultWidth: 384 },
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
  const rightWidth = ref(readWidth(PANEL_STORAGE_KEYS.rightWidth, bounds.right.defaultWidth, bounds.right.min, bounds.right.max))
  const rightCollapsed = ref(readCollapsed(PANEL_STORAGE_KEYS.rightCollapsed, isOverlayViewport()))

  // Watched rather than written from setCollapsed alone, because a view also assigns the
  // refs directly (a citation opening the pane, the strip's own toggle). A write that
  // only some callers perform left the stored state stale.
  watch(leftWidth, (width) => write(PANEL_STORAGE_KEYS.leftWidth, String(width)))
  watch(rightWidth, (width) => write(PANEL_STORAGE_KEYS.rightWidth, String(width)))
  watch(leftCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.leftCollapsed, String(collapsed)))
  watch(rightCollapsed, (collapsed) => write(PANEL_STORAGE_KEYS.rightCollapsed, String(collapsed)))

  function clamp(side: PanelSide, width: number): number {
    const { min, max } = bounds[side]
    return Math.min(max, Math.max(min, Math.round(width)))
  }

  function setWidth(side: PanelSide, width: number): void {
    const next = clamp(side, width)
    if (side === 'left') {
      leftWidth.value = next
      return
    }
    rightWidth.value = next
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

  const widths: Record<PanelSide, Ref<number>> = { left: leftWidth, right: rightWidth }
  const collapsed: Record<PanelSide, Ref<boolean>> = { left: leftCollapsed, right: rightCollapsed }

  return { leftWidth, leftCollapsed, rightWidth, rightCollapsed, widths, collapsed, bounds, clamp, setWidth, setCollapsed, toggle }
}
