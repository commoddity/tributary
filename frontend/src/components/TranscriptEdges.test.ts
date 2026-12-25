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

  it('scrolls only as far as needed to fit the working panel and leaves it alone when it fits', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const { phase } = flowPanel(300, 700)
    setScroll(100)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(200)

    phase.getBoundingClientRect = () => rect(200, 500)
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(200)
    wrapper.unmount()
  })

  it('stays at the top when the working panel settles on a fresh turn', () => {
    vi.stubGlobal('ResizeObserver', ResizeObserverStub)
    const { phase } = flowPanel(0, 700)
    setScroll(0)

    const wrapper = mount(TranscriptEdges)
    const api = wrapper.vm as unknown as FlowApi
    api.ensureFlowPanelInView()
    expect(scroller.scrollTop).toBe(0)
    expect(phase.getBoundingClientRect().bottom).toBe(700)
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
