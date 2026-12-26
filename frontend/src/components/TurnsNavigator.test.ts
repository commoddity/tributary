// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import TurnsNavigator from './TurnsNavigator.vue'

type ObserverCallback = (entries: IntersectionObserverEntry[]) => void

let observers: { callback: ObserverCallback; elements: Element[] }[] = []

function stubObserver() {
  observers = []
  class FakeObserver {
    callback: ObserverCallback
    elements: Element[] = []
    constructor(callback: ObserverCallback) {
      this.callback = callback
      observers.push(this)
    }
    observe(element: Element) {
      this.elements.push(element)
    }
    unobserve() {}
    disconnect() {}
    takeRecords() {
      return []
    }
    root = null
    rootMargin = ''
    thresholds = []
  }
  vi.stubGlobal('IntersectionObserver', FakeObserver)
}

const turns = [
  { jobId: 'job-a', planTitle: 'The plan', reportTitle: 'The report' },
  { jobId: 'job-b', planTitle: 'The plan', reportTitle: 'The report' },
]

function anchor(id: string) {
  const section = document.createElement('section')
  section.id = id
  section.setAttribute('data-phase', id.endsWith('plan') ? 'plan' : 'report')
  section.setAttribute('data-job-id', id.replace(/^phase-/, '').replace(/-(plan|report)$/, ''))
  document.body.appendChild(section)
  return section
}

describe('TurnsNavigator', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    stubObserver()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('lists every turn plan and report anchor as one flat series', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    anchor('phase-job-b-plan')
    anchor('phase-job-b-report')
    const wrapper = mount(TurnsNavigator, { props: { turns } })
    expect(wrapper.findAll('[data-testid="turns-navigator-line"]').map((line) => line.attributes('data-anchor')))
      .toEqual(['phase-job-a-plan', 'phase-job-a-report', 'phase-job-b-plan', 'phase-job-b-report'])
  })

  it('describes what each anchor actually opens', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, {
      props: {
        turns: [
          {
            jobId: 'job-a',
            question: 'What are the causes of the conflict in Sudan?',
            summary: 'A struggle over state power and resources.',
          },
        ],
      },
    })
    const labels = wrapper.findAll('[data-testid="turns-navigator-line"]').map((line) => line.attributes('aria-label'))
    expect(labels[0]).toContain('The plan this turn proposed')
    expect(labels[0]).toContain('What are the causes of the conflict in Sudan?')
    expect(labels[1]).toContain('The report this turn wrote')
    expect(labels[1]).toContain('A struggle over state power and resources.')
  })

  it('magnifies the hovered line and its neighbours, like a dock', async () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, {
      props: { turns: [{ jobId: 'job-a' }, { jobId: 'job-b' }, { jobId: 'job-c' }] },
    })
    const line = (index: number) => wrapper.findAll('[data-testid="turns-navigator-line"]')[index]!
    expect(line(2).attributes('style')).toContain('scale(1)')

    await line(2).trigger('mouseenter')
    expect(line(2).attributes('style')).toContain('scale(2.1)')
    expect(line(1).attributes('style')).toContain('scale(1.55)')
    expect(line(3).attributes('style')).toContain('scale(1.55)')
    expect(line(0).attributes('style')).toContain('scale(1.2)')
    expect(line(5).attributes('style')).toContain('scale(1)')

    await line(2).trigger('mouseleave')
    expect(line(2).attributes('style')).toContain('scale(1)')
  })

  it('renders no rail when there is nothing to navigate', () => {
    anchor('phase-job-a-plan')
    const wrapper = mount(TurnsNavigator, { props: { turns: [] } })
    expect(wrapper.find('[data-testid="turns-navigator"]').exists()).toBe(false)
  })

  it('stays desktop-only so it cannot crowd a narrow viewport', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.classes()).toContain('hidden')
    expect(rail.classes()).toContain('lg:flex')
  })

  it('draws each line at double the height and one and a half times the width', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    const line = wrapper.get('[data-testid="turns-navigator-line"]')
    expect(line.classes()).toContain('h-2')
    expect(line.classes()).toContain('w-9')
  })

  it('positions itself on the left of the chat, not after it', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.classes()).toContain('absolute')
    expect(rail.classes()).toContain('left-1')
    expect(rail.classes()).not.toContain('right-0')
  })

  it('is vertically centred, matching the export rail', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.classes()).toContain('top-1/2')
    expect(rail.classes()).toContain('-translate-y-1/2')
  })

  it('asks the view to scroll to the anchor it was clicked for', async () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await wrapper.findAll('[data-testid="turns-navigator-line"]')[1]!.trigger('click')
    expect(wrapper.emitted('scroll-to')?.[0]).toEqual(['job-a', 'report'])
  })

  it('highlights the anchor the reader is nearest as the transcript moves', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await flushPromises()

    const observer = observers[0]!
    observer.callback([
      { target: second, isIntersecting: true, boundingClientRect: { top: 10 } } as unknown as IntersectionObserverEntry,
    ])
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-report')

    observer.callback([
      { target: first, isIntersecting: true, boundingClientRect: { top: 4 } } as unknown as IntersectionObserverEntry,
    ])
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-plan')
  })
})
