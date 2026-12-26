// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'
import { nextTick } from 'vue'

import { PANEL_BOUNDS, PANEL_STORAGE_KEYS, rightPanelWidth, usePanelLayout } from './usePanelLayout'

beforeEach(() => localStorage.clear())

describe('usePanelLayout', () => {
  it('opens both panels by default, since nothing has been remembered yet', () => {
    const { leftCollapsed, rightCollapsed } = usePanelLayout()
    expect(leftCollapsed.value).toBe(false)
    expect(rightCollapsed.value).toBe(false)
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.leftCollapsed)).toBeNull()
  })

  it('remembers a collapsed left panel across a reload', async () => {
    const first = usePanelLayout()
    first.setCollapsed('left', true)
    await nextTick()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.leftCollapsed)).toBe('true')

    const second = usePanelLayout()
    expect(second.leftCollapsed.value).toBe(true)
    expect(second.rightCollapsed.value, 'the two panels are remembered apart').toBe(false)
  })

  it('remembers a reopened panel, not only that it was closed once', async () => {
    const first = usePanelLayout()
    first.setCollapsed('right', true)
    await nextTick()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.rightCollapsed)).toBe('true')

    const second = usePanelLayout()
    second.setCollapsed('right', false)
    await nextTick()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.rightCollapsed)).toBe('false')

    expect(usePanelLayout().rightCollapsed.value).toBe(false)
  })

  it('records a panel a caller assigns directly, which is how a citation opens the pane', async () => {
    const { rightCollapsed } = usePanelLayout()
    rightCollapsed.value = true
    await nextTick()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.rightCollapsed)).toBe('true')
  })

  it("remembers the left panel's width, clamped to its bounds", async () => {
    const first = usePanelLayout()
    first.setWidth('left', 10)
    await nextTick()
    first.setWidth('left', 9999)
    await nextTick()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.leftWidth)).toBe(String(PANEL_BOUNDS.left.max))

    const second = usePanelLayout()
    expect(second.leftWidth.value).toBe(PANEL_BOUNDS.left.max)
  })

  it('keeps no stored width for the right panel', async () => {
    const { rightWidth } = usePanelLayout()
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.rightWidth)).toBeNull()
    expect(rightWidth.value).toBeGreaterThan(0)
  })

  it('toggles against what is stored, so a reopened panel stays open', async () => {
    const first = usePanelLayout()
    first.toggle('left')
    await nextTick()
    expect(first.leftCollapsed.value).toBe(true)

    const second = usePanelLayout()
    second.toggle('left')
    await nextTick()
    expect(second.leftCollapsed.value).toBe(false)
    expect(localStorage.getItem(PANEL_STORAGE_KEYS.leftCollapsed)).toBe('false')
  })

  it('falls back to the defaults when storage cannot be read', () => {
    const read = Storage.prototype.getItem
    Storage.prototype.getItem = () => {
      throw new Error('storage disabled')
    }
    try {
      const { leftCollapsed, leftWidth } = usePanelLayout()
      expect(leftCollapsed.value).toBe(false)
      expect(leftWidth.value).toBe(PANEL_BOUNDS.left.defaultWidth)
    } finally {
      Storage.prototype.getItem = read
    }
  })

  it('keeps working when storage cannot be written', async () => {
    const set = Storage.prototype.setItem
    Storage.prototype.setItem = () => {
      throw new Error('storage disabled')
    }
    try {
      const { rightCollapsed } = usePanelLayout()
      rightCollapsed.value = true
      await nextTick()
      expect(rightCollapsed.value, 'the panel still closes for this page').toBe(true)
    } finally {
      Storage.prototype.setItem = set
    }
  })
})

describe('rightPanelWidth', () => {
  const wide = { viewport: 2200, leftWidth: 256, leftCollapsed: false }
  const narrow = { viewport: 1024, leftWidth: 256, leftCollapsed: false }

  it('clamps to the maximum on a wide viewport', () => {
    expect(rightPanelWidth(wide)).toBe(PANEL_BOUNDS.right.max)
  })

  it('clamps to the minimum when the viewport cannot spare the width', () => {
    expect(rightPanelWidth(narrow)).toBe(PANEL_BOUNDS.right.min)
  })

  it('gives back the space a collapsed left panel frees', () => {
    const open = rightPanelWidth({ viewport: 1400, leftWidth: 256, leftCollapsed: false })
    const collapsed = rightPanelWidth({ viewport: 1400, leftWidth: 256, leftCollapsed: true })
    expect(collapsed).toBeGreaterThan(open)
  })

  it('shrinks as the left panel widens', () => {
    const narrowLeft = rightPanelWidth({ viewport: 1500, leftWidth: 180, leftCollapsed: false })
    const wideLeft = rightPanelWidth({ viewport: 1500, leftWidth: 256, leftCollapsed: false })
    expect(wideLeft).toBeLessThan(narrowLeft)
  })

  it('never falls below the minimum, however small the viewport', () => {
    expect(rightPanelWidth({ viewport: 320, leftWidth: 256, leftCollapsed: false })).toBe(PANEL_BOUNDS.right.min)
  })
})
