import { describe, expect, it, vi } from 'vitest'
import { actionClass, actionPill, useChatPanelLayout, useRaiseToast } from './useChatPanelLayout'

vi.mock('@/composables/usePanelLayout', async () => {
  const actual = await vi.importActual<typeof import('./usePanelLayout')>('./usePanelLayout')
  return {
    ...actual,
    usePanelLayout: () => ({
      leftWidth: { value: 280 },
      leftCollapsed: { value: false },
      rightWidth: { value: 420 },
      rightCollapsed: { value: true },
      setWidth: vi.fn(),
    }),
  }
})

describe('useChatPanelLayout', () => {
  it('exposes sourceOpen derived from rightCollapsed', () => {
    const layout = useChatPanelLayout()
    expect(layout.sourceOpen.value).toBe(false)
  })

  it('returns the width for each side', () => {
    const layout = useChatPanelLayout()
    expect(layout.sideWidth('left')).toBe(280)
    expect(layout.sideWidth('right')).toBe(420)
  })

  it('toggles the source panel', () => {
    const layout = useChatPanelLayout()
    layout.toggleSourcePanel()
    expect(layout.rightCollapsed.value).toBe(false)
  })

  it('collapses both side panels', () => {
    const layout = useChatPanelLayout()
    layout.leftCollapsed.value = false
    layout.rightCollapsed.value = false
    layout.collapseSidePanels()
    expect(layout.leftCollapsed.value).toBe(true)
    expect(layout.rightCollapsed.value).toBe(true)
  })

  it('provides stable action pill class and selection classes', () => {
    expect(actionPill).toContain('inline-flex')
    expect(actionClass(true)).toContain('bg-primary')
    expect(actionClass(false)).toContain('text-muted-foreground')
  })

  it('raises a toast from an unknown error', () => {
    const showToast = vi.fn()
    const raise = useRaiseToast(showToast)
    raise(new Error('nope'), 'fallback message')
    expect(showToast).toHaveBeenCalledOnce()
    expect(showToast.mock.calls[0]?.[0]).toHaveProperty('message')
  })
})
