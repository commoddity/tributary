// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import TranscriptEdges from './TranscriptEdges.vue'

const scroller = document.createElement('div')
scroller.style.overflowY = 'auto'
const scrollRef = { value: scroller as HTMLElement | null }
const contentRef = { value: null as HTMLElement | null }
const stopScroll = vi.fn()

vi.mock('vue-stick-to-bottom', () => ({
  useStickToBottomContext: () => ({ scrollRef, contentRef, stopScroll }),
}))

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

function rect(top: number, bottom: number): DOMRect {
  return {
    top,
    bottom,
    height: bottom - top,
    left: 0,
    right: 0,
    width: 0,
    x: 0,
    y: 0,
    toJSON() {},
  } as DOMRect
}

function flowPanel(panelTop: number, panelBottom: number) {
  const flow = document.createElement('div')
  flow.dataset.testid = 'research-flow-area'
  const phase = document.createElement('div')
  phase.className = 'phase-wrap'
  phase.getBoundingClientRect = () => rect(panelTop, panelBottom)
  flow.appendChild(phase)
  scroller.appendChild(flow)
  return { flow, phase }
}

function setScroll(scrollTop: number, scrollHeight = 1400, clientHeight = 600) {
  Object.defineProperty(scroller, 'scrollTop', { value: scrollTop, writable: true, configurable: true })
  Object.defineProperty(scroller, 'scrollHeight', { value: scrollHeight, configurable: true })
  Object.defineProperty(scroller, 'clientHeight', { value: clientHeight, configurable: true })
  scroller.getBoundingClientRect = () => rect(0, clientHeight)
}

type FlowApi = {
  ensureFlowPanelInView: () => void
  scrollToFlowTop: () => void
  pinFlowTop: () => void
  pauseAutoScroll: () => void
  holdAutoScroll: () => void
  releaseAutoScroll: () => void
  scrollToAnchor: (id: string, behavior?: 'smooth' | 'instant') => boolean
}

class TriggerableResizeObserver extends ResizeObserverStub {
  static callbacks: (() => void)[] = []
  callback: () => void
  constructor(callback: () => void) {
    super()
    this.callback = callback
    TriggerableResizeObserver.callbacks.push(callback)
  }
}

function fireResize() {
  for (const callback of TriggerableResizeObserver.callbacks) callback()
}

describe('TranscriptEdges scroll helpers', () => {
  afterEach(() => {
    scroller.innerHTML = ''
    stopScroll.mockClear()
    vi.unstubAllGlobals()
  })

  it('scrolls the working panel above the bottom fade and leaves it alone when it fits', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const { phase } = flowPanel(300, 700)
    setScroll(100)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(264)

    phase.getBoundingClientRect = () => rect(200, 500)
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(264)
    wrapper.unmount()
  })

  it('scrolls a new working panel that extends below the bottom into view from the top', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    flowPanel(0, 700)
    setScroll(0)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(164)
    wrapper.unmount()
  })

  it('aligns the research flow with the top of the scroller', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const { flow } = flowPanel(0, 0)
    flow.getBoundingClientRect = () => rect(200, 200)
    setScroll(120)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.scrollToFlowTop()
    expect(scroller.scrollTop).toBe(320)
    expect(stopScroll).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('leaves the transcript where it is when the working flow is not mounted yet', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    setScroll(180)
    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.scrollToFlowTop()
    expect(scroller.scrollTop).toBe(180)
    wrapper.unmount()
  })

  it('pauses stick-to-bottom auto scrolling', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.pauseAutoScroll()
    expect(stopScroll).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('pins the plan row to the top of the scroller when the plan opens', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const planRow = document.createElement('button')
    planRow.dataset.testid = 'research-flow-collapsed-plan'
    planRow.getBoundingClientRect = () => rect(180, 210)
    scroller.appendChild(planRow)
    setScroll(100)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.pinFlowTop()
    expect(scroller.scrollTop).toBe(280)
    expect(stopScroll).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('scrolls to an anchor after releasing the stick lock, and reports a missing one', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    setScroll(0)
    const target = document.createElement('section')
    target.id = 'phase-job-1-report'
    target.getBoundingClientRect = () => rect(900, 1300)
    scroller.appendChild(target)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi

    stopScroll.mockClear()
    expect(api.scrollToAnchor('phase-job-1-report', 'instant')).toBe(true)
    expect(stopScroll).toHaveBeenCalled()
    expect(scroller.scrollTop).toBeGreaterThan(0)

    expect(api.scrollToAnchor('phase-missing')).toBe(false)
    wrapper.unmount()
  })

  it('lands an anchor clear of the transcript top fade, not under it', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    setScroll(0, 2400, 600)
    const target = document.createElement('section')
    target.id = 'phase-job-1-report'
    target.getBoundingClientRect = () => rect(900, 1300)
    scroller.appendChild(target)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi

    api.scrollToAnchor('phase-job-1-report', 'instant')
    expect(scroller.scrollTop).toBe(900 - 40)
    wrapper.unmount()
  })

  it('follows a target that moves while the glide is still running', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    setScroll(0, 2400, 600)
    const frames: FrameRequestCallback[] = []
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
      frames.push(cb)
      return frames.length
    })
    vi.stubGlobal('cancelAnimationFrame', () => {})
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
    let top = 900
    const target = document.createElement('section')
    target.id = 'phase-job-1-report'
    target.getBoundingClientRect = () => {
      const visible = top - scroller.scrollTop
      return rect(visible, visible + 400)
    }
    scroller.appendChild(target)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi

    api.scrollToAnchor('phase-job-1-report')
    top = 1200
    frames.at(-1)!(performance.now() + 10000)
    expect(scroller.scrollTop).toBe(1200 - 40)
    wrapper.unmount()
    vi.unstubAllGlobals()
  })

  it('eases an anchor scroll instead of assigning the final position at once', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    setScroll(0, 2400, 600)
    const frames: FrameRequestCallback[] = []
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
      frames.push(cb)
      return frames.length
    })
    vi.stubGlobal('cancelAnimationFrame', () => {})
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
    const target = document.createElement('section')
    target.id = 'phase-job-1-report'
    target.getBoundingClientRect = () => rect(900, 1300)
    scroller.appendChild(target)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi

    expect(api.scrollToAnchor('phase-job-1-report')).toBe(true)
    expect(frames.length).toBeGreaterThan(0)
    expect(scroller.scrollTop).toBe(0)

    frames[0]!(performance.now() + 1000)
    expect(scroller.scrollTop).toBeGreaterThan(0)
    wrapper.unmount()
    vi.unstubAllGlobals()
  })

  it('re-stops stick-to-bottom on content resizes while scroll is held', () => {
    TriggerableResizeObserver.callbacks = []
    vi.stubGlobal('ResizeObserver', TriggerableResizeObserver)
    contentRef.value = document.createElement('div')
    setScroll(100)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.holdAutoScroll()
    stopScroll.mockClear()
    fireResize()
    expect(stopScroll).toHaveBeenCalledTimes(1)

    api.releaseAutoScroll()
    stopScroll.mockClear()
    fireResize()
    expect(stopScroll).not.toHaveBeenCalled()
    contentRef.value = null
    wrapper.unmount()
  })
})
