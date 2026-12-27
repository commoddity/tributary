// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import TurnsNavigator from './TurnsNavigator.vue'
import { METHOD_ORDER, methodShowsPlan } from '@/lib/method-label'

let log: HTMLElement

function stubLog() {
  const root = document.createElement('div')
  root.setAttribute('role', 'log')
  log = document.createElement('div')
  log.style.overflow = 'auto'
  log.getBoundingClientRect = () => ({ top: 0, bottom: 600, height: 600, left: 0, right: 0, width: 0, x: 0, y: 0, toJSON() {} }) as DOMRect
  root.appendChild(log)
  document.body.appendChild(root)
}

function placeAnchor(section: HTMLElement, top: number) {
  section.getBoundingClientRect = () => ({ top, bottom: top + 400, height: 400, left: 0, right: 0, width: 0, x: 0, y: 0, toJSON() {} }) as DOMRect
}

function scrollLog() {
  log.dispatchEvent(new Event('scroll'))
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
  log.appendChild(section)
  return section
}

describe('TurnsNavigator', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    stubLog()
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
    expect(labels[0]).toContain('Research plan')
    expect(labels[0]).toContain('The plan this turn proposed')
    expect(labels[0]).toContain('What are the causes of the conflict in Sudan?')
    expect(labels[1]).toContain('Research report')
    expect(labels[1]).toContain('The report this turn wrote')
    expect(labels[1]).toContain('A struggle over state power and resources.')
  })

  it.each(METHOD_ORDER)('lists the plan line on a %s turn only when the method has a plan', (method) => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, {
      props: {
        turns: [{ jobId: 'job-a', method, question: 'What does the corpus say?' }],
      },
    })
    const labels = wrapper.findAll('[data-testid="turns-navigator-line"]').map((line) => line.attributes('data-label'))
    if (methodShowsPlan(method)) {
      expect(labels).toEqual(['Research plan', 'Research report'])
    } else {
      expect(labels).toEqual(['Research report'])
      expect(wrapper.text()).not.toContain('Research plan')
    }
  })

  it('names report anchors the way the report heading does', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    anchor('phase-job-b-plan')
    anchor('phase-job-b-report')
    const wrapper = mount(TurnsNavigator, { props: { turns } })
    const tips = wrapper.findAll('[data-testid="turns-navigator-line"]')
    expect(tips[1]!.attributes('data-label')).toBe('Research report')
    expect(tips[3]!.attributes('data-label')).toBe('Research report - Round two')
  })

  it('keeps a plain hover state with no size change', () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    for (const line of wrapper.findAll('[data-testid="turns-navigator-line"]')) {
      expect(line.classes()).toContain('hover:bg-foreground/40')
      expect(line.attributes('style')).toBeUndefined()
      expect(line.classes().join(' ')).not.toContain('scale')
    }
  })

  it('renders no rail when there is nothing to navigate', () => {
    anchor('phase-job-a-plan')
    const wrapper = mount(TurnsNavigator, { props: { turns: [] } })
    expect(wrapper.find('[data-testid="turns-navigator"]').exists()).toBe(false)
  })

  it('fades the rail in rather than popping it onto the page', async () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!, turns[1]!] } })
    const rail = wrapper.get('[data-testid="turns-navigator"]')
    expect(rail.classes()).toContain('opacity-0')
    await flushPromises()
    expect(wrapper.get('[data-testid="turns-navigator"]').classes()).toContain('opacity-100')
    expect(rail.classes()).toContain('transition-[left,opacity]')
    expect(rail.classes()).toContain('duration-500')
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
    expect(rail.classes()).toContain('fixed')
    expect(rail.attributes('style')).toContain('left:')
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

  it('steps to the next and previous anchor with the chevrons', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    placeAnchor(first, -900)
    placeAnchor(second, 10)
    const wrapper = mount(TurnsNavigator, {
      props: { turns: [{ jobId: 'job-a' }, { jobId: 'job-b' }] },
      attachTo: document.body,
    })
    await flushPromises()

    await wrapper.get('[data-testid="turns-navigator-next"]').trigger('click')
    expect(wrapper.emitted('scroll-to')?.at(-1)).toEqual(['job-b', 'plan'])

    await wrapper.get('[data-testid="turns-navigator-prev"]').trigger('click')
    expect(wrapper.emitted('scroll-to')?.at(-1)).toEqual(['job-a', 'report'])
    wrapper.unmount()
  })

  it('disables the chevrons at the ends of the rail', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    placeAnchor(first, 10)
    placeAnchor(second, 500)
    const wrapper = mount(TurnsNavigator, { props: { turns: [{ jobId: 'job-a' }] } })
    await flushPromises()

    expect(wrapper.get('[data-testid="turns-navigator-prev"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="turns-navigator-next"]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('asks the view to scroll to the anchor it was clicked for', async () => {
    anchor('phase-job-a-plan')
    anchor('phase-job-a-report')
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await wrapper.findAll('[data-testid="turns-navigator-line"]')[1]!.trigger('click')
    expect(wrapper.emitted('scroll-to')?.[0]).toEqual(['job-a', 'report'])
  })

  it('highlights the section the reader has scrolled into, not the first one still on screen', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    placeAnchor(first, 20)
    placeAnchor(second, 400)
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-plan')

    placeAnchor(first, -500)
    placeAnchor(second, 60)
    scrollLog()
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-report')

    placeAnchor(first, 10)
    placeAnchor(second, 900)
    scrollLog()
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-plan')
    wrapper.unmount()
  })

  it('listens to the element that scrolls, not the log wrapper around it', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    placeAnchor(first, 20)
    placeAnchor(second, 400)
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await flushPromises()

    placeAnchor(first, -500)
    placeAnchor(second, 60)
    document.querySelector('[role="log"]')!.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-plan')

    scrollLog()
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-report')
    wrapper.unmount()
  })

  it('treats a follow-up with no plan card as that turn\'s plan line', async () => {
    const first = anchor('phase-job-a-plan')
    const report = anchor('phase-job-a-report')
    const start = anchor('phase-job-b-start')
    const later = anchor('phase-job-b-report')
    placeAnchor(first, -900)
    placeAnchor(report, -400)
    placeAnchor(start, 40)
    placeAnchor(later, 500)
    const wrapper = mount(TurnsNavigator, { props: { turns } })
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-b-plan')
    wrapper.unmount()
  })

  it('highlights a line the moment it is clicked', async () => {
    const first = anchor('phase-job-a-plan')
    const second = anchor('phase-job-a-report')
    placeAnchor(first, 10)
    placeAnchor(second, 500)
    const wrapper = mount(TurnsNavigator, { props: { turns: [turns[0]!] } })
    await flushPromises()
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-plan')

    await wrapper.findAll('[data-testid="turns-navigator-line"]')[1]!.trigger('click')
    expect(wrapper.get('[data-active="true"]').attributes('data-anchor')).toBe('phase-job-a-report')
    wrapper.unmount()
  })
})
