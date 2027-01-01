// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'
import { nextTick } from 'vue'

import {
  CAPSULE_INSET,
  CAPSULE_MARGIN,
  CHAT_COLUMN,
  QUESTION_INLINE_PAD,
  LEFT_CAPSULE,
  PANEL_BOUNDS,
  PANEL_STORAGE_KEYS,
  RIGHT_CAPSULE,
  capsuleQuestionGaps,
  chatColumnPads,
  leftPanelWidth,
  rightPanelWidth,
  usePanelLayout,
} from './usePanelLayout'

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
    expect(rightWidth.value).toBeGreaterThanOrEqual(0)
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
  const capsules = { leftCapsuleWidth: LEFT_CAPSULE, rightCapsuleWidth: RIGHT_CAPSULE }
  const wide = { viewport: 2200, leftWidth: 256, leftCollapsed: false, ...capsules }
  it('sizes the chat column to the 55rem research question measure', () => {
    expect(CHAT_COLUMN).toBe(880)
  })

  it('keeps half the former gap between a capsule and the question', () => {
    expect(CAPSULE_MARGIN).toBe(8)
  })

  it('clamps to the maximum on a wide viewport', () => {
    expect(rightPanelWidth(wide)).toBe(PANEL_BOUNDS.right.max)
  })

  it('keeps the full question measure when the viewport can spare it', () => {
    const input = { viewport: 1920, leftWidth: 256, leftCollapsed: false, ...capsules }
    const width = rightPanelWidth(input)
    const pads = chatColumnPads({ leftCollapsed: false, rightOpen: true, ...capsules })
    expect(input.leftWidth + pads.left + CHAT_COLUMN + pads.right + width).toBeLessThanOrEqual(input.viewport)
  })

  it('lets the right panel take the question card inset so the capsule sits 8px from that card', () => {
    const pads = chatColumnPads({ leftCollapsed: false, rightOpen: true, ...capsules })
    expect(pads.right).toBe(CAPSULE_INSET + RIGHT_CAPSULE + CAPSULE_MARGIN - QUESTION_INLINE_PAD)
    const narrowerPad = rightPanelWidth({ viewport: 1920, leftWidth: 256, leftCollapsed: false, ...capsules })
    expect(narrowerPad).toBe(616)
  })

  it('lets the left capsule sit 8px from the question card when both panels are open', () => {
    const pads = chatColumnPads({ leftCollapsed: false, rightOpen: true, ...capsules })
    expect(pads.left).toBe(CAPSULE_INSET + LEFT_CAPSULE + CAPSULE_MARGIN - QUESTION_INLINE_PAD)
  })

  it('keeps the left-only pad and width when the source panel is closed', () => {
    const pads = chatColumnPads({ leftCollapsed: false, rightOpen: false, ...capsules })
    expect(pads.left).toBe(CAPSULE_INSET + LEFT_CAPSULE + CAPSULE_MARGIN)
    expect(leftPanelWidth({
      viewport: 1920,
      rightCollapsed: true,
      preferred: 256,
      ...capsules,
    })).toBe(360)
  })

  it('keeps the question centred when the conversations panel is collapsed', () => {
    const pads = chatColumnPads({ leftCollapsed: true, rightOpen: false, ...capsules })
    expect(Math.abs(pads.left - pads.right)).toBeLessThanOrEqual(16)
  })

  it('keeps a usable right panel on a laptop by letting the question shrink', () => {
    const input = { viewport: 1440, leftWidth: 256, leftCollapsed: false, ...capsules }
    expect(rightPanelWidth(input)).toBe(PANEL_BOUNDS.right.min)
  })

  it('gives back the space a collapsed left panel frees', () => {
    const open = rightPanelWidth({ viewport: 1600, leftWidth: 256, leftCollapsed: false, ...capsules })
    const collapsed = rightPanelWidth({ viewport: 1600, leftWidth: 256, leftCollapsed: true, ...capsules })
    expect(collapsed).toBeGreaterThan(open)
  })

  it('shrinks as the left panel widens', () => {
    const narrowLeft = rightPanelWidth({ viewport: 1700, leftWidth: 180, leftCollapsed: false, ...capsules })
    const wideLeft = rightPanelWidth({ viewport: 1700, leftWidth: 256, leftCollapsed: false, ...capsules })
    expect(wideLeft).toBeLessThan(narrowLeft)
  })

  it('widens the left panel when the right panel is closed and the viewport can spare it', () => {
    const both = leftPanelWidth({
      viewport: 1920,
      rightCollapsed: false,
      preferred: 256,
      ...capsules,
    })
    const leftOnly = leftPanelWidth({
      viewport: 1920,
      rightCollapsed: true,
      preferred: 256,
      ...capsules,
    })
    expect(both).toBe(256)
    expect(leftOnly).toBeGreaterThan(both)
  })

  it('keeps three quarters of the left-only width and leaves the both-open width alone', () => {
    const both = leftPanelWidth({
      viewport: 1920,
      rightCollapsed: false,
      preferred: 256,
      ...capsules,
    })
    const leftOnly = leftPanelWidth({
      viewport: 1920,
      rightCollapsed: true,
      preferred: 256,
      ...capsules,
    })
    expect(both).toBe(256)
    expect(leftOnly).toBe(360)
  })

  it('never opens wider than the space beside the capsule lanes', () => {
    const width = rightPanelWidth({ viewport: 320, leftWidth: 256, leftCollapsed: false, ...capsules })
    expect(width).toBe(0)
  })
})

describe('capsuleQuestionGaps', () => {
  const capsules = { leftCapsuleWidth: LEFT_CAPSULE, rightCapsuleWidth: RIGHT_CAPSULE }

  function gaps(input: {
    viewport: number
    leftWidth: number
    leftCollapsed: boolean
    rightOpen: boolean
  }) {
    const rightWidth = input.rightOpen
      ? rightPanelWidth({
          viewport: input.viewport,
          leftWidth: input.leftWidth,
          leftCollapsed: input.leftCollapsed,
          ...capsules,
        })
      : 0
    return capsuleQuestionGaps({
      ...input,
      ...capsules,
      rightWidth,
      questionWidth: CHAT_COLUMN,
    })
  }

  it.each([
    { name: 'left only', leftCollapsed: false, rightOpen: false },
    { name: 'right only', leftCollapsed: true, rightOpen: true },
    { name: 'both', leftCollapsed: false, rightOpen: true },
    { name: 'neither', leftCollapsed: true, rightOpen: false },
  ])('keeps the capsule clear of the question when $name', ({ leftCollapsed, rightOpen }) => {
    const result = gaps({
      viewport: 1920,
      leftWidth: 256,
      leftCollapsed,
      rightOpen,
    })
    const cardLeft = result.left + QUESTION_INLINE_PAD
    const cardRight = result.right + QUESTION_INLINE_PAD
    if (!leftCollapsed && rightOpen) {
      expect(cardLeft).toBeGreaterThanOrEqual(CAPSULE_MARGIN)
      expect(cardRight).toBeGreaterThanOrEqual(CAPSULE_MARGIN)
    } else {
      expect(result.left).toBeGreaterThanOrEqual(CAPSULE_MARGIN)
      expect(result.right).toBeGreaterThanOrEqual(CAPSULE_MARGIN - QUESTION_INLINE_PAD)
    }
  })

  it('puts both capsules 8px from the question card when both panels are open', () => {
    const result = gaps({
      viewport: 1920,
      leftWidth: 256,
      leftCollapsed: false,
      rightOpen: true,
    })
    expect(result.left + QUESTION_INLINE_PAD).toBe(CAPSULE_MARGIN)
    expect(result.right + QUESTION_INLINE_PAD).toBe(CAPSULE_MARGIN)
  })

  it('keeps the left gap on a laptop when both panels are open', () => {
    const result = gaps({
      viewport: 1440,
      leftWidth: 256,
      leftCollapsed: false,
      rightOpen: true,
    })
    expect(result.left + QUESTION_INLINE_PAD).toBeGreaterThanOrEqual(CAPSULE_MARGIN)
    expect(result.right + QUESTION_INLINE_PAD).toBeGreaterThanOrEqual(CAPSULE_MARGIN)
  })
})
