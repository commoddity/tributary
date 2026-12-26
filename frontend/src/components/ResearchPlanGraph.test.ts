// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanGraph from './ResearchPlanGraph.vue'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

afterEach(() => {
  vi.unstubAllGlobals()
})

const concepts = [
  { id: 'c1', term: 'resource extraction', kind: 'concept', sense: 'taking resources out' },
  { id: 'c2', term: 'export economy', kind: 'concept', sense: 'economy oriented to export' },
  { id: 'c3', term: 'post-transfer dependence', kind: 'concept', sense: 'control after sovereignty' },
]
const relations = [
  { from: 'c1', to: 'c2', relation: 'transforms_into', why: 'extraction turns the economy outward' },
  { from: 'c2', to: 'c3', relation: 'reproduces', why: 'export orientation keeps control abroad' },
]

async function mountGraph(props: Record<string, unknown> = {}) {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  const wrapper = mount(ResearchPlanGraph, {
    props: { concepts, relations, ...props },
    attachTo: document.body,
  })
  await flushPromises()
  for (let i = 0; i < 40; i += 1) {
    if (wrapper.find('[data-diagram-node]').exists() || !wrapper.find('[data-testid="research-plan-graph"]').exists()) break
    await new Promise((resolve) => setTimeout(resolve, 50))
    await flushPromises()
  }
  return wrapper
}

describe('ResearchPlanGraph', () => {
  it('renders one box per connected concept and one edge per relation after ELK resolves', async () => {
    const wrapper = await mountGraph()
    expect(wrapper.findAll('[data-diagram-node]')).toHaveLength(3)
    expect(wrapper.findAll('[data-diagram-edge]')).toHaveLength(2)
    expect(wrapper.text()).toContain('resource extraction')
    expect(wrapper.find('[data-testid="research-plan-graph"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('draws only concepts that a relation connects', async () => {
    const wrapper = await mountGraph({
      concepts: [...concepts, { id: 'c4', term: 'A. Writer', kind: 'actor' }],
    })
    expect(wrapper.findAll('[data-diagram-node]')).toHaveLength(3)
    expect(wrapper.text()).not.toContain('A. Writer')
    wrapper.unmount()
  })

  it('draws nothing when no relation resolves', async () => {
    const wrapper = await mountGraph({
      concepts: concepts.map(({ term, kind }) => ({ term, kind })),
    })
    expect(wrapper.find('[data-testid="research-plan-graph"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows a tooltip with the concept sense and dims unrelated nodes on hover', async () => {
    const wrapper = await mountGraph()
    await wrapper.find('[data-diagram-node="c1"]').trigger('mouseenter')
    const tooltip = document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')
    expect(tooltip).not.toBeNull()
    expect(tooltip!.textContent).toContain('taking resources out')
    const unrelated = wrapper.find('[data-diagram-node="c3"]').element as HTMLElement
    expect(unrelated.style.opacity).toBe('0.2')
    const related = wrapper.find('[data-diagram-node="c2"]').element as HTMLElement
    expect(related.style.opacity).toBe('1')
    await wrapper.find('[data-diagram-node="c1"]').trigger('mouseleave')
    expect(document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')).toBeNull()
    wrapper.unmount()
  })

  it('opens a modal dialog with the same diagram from the expand button', async () => {
    const wrapper = await mountGraph()
    await wrapper.find('[data-testid="research-plan-graph-expand"]').trigger('click')
    await flushPromises()
    const modal = document.body.querySelector('[data-testid="research-plan-graph-modal"]')
    expect(modal).not.toBeNull()
    expect(modal!.textContent).toContain('Research plan diagram')
    expect(modal!.querySelectorAll('svg path').length).toBeGreaterThan(0)
    wrapper.unmount()
  })

  it('expands the edge hit area across the full space between nodes and glows the arrow', async () => {
    const wrapper = await mountGraph()
    const areas = wrapper.findAll('[data-diagram-edge-area]')
    expect(areas).toHaveLength(2)
    const first = areas[0]!.element as HTMLElement
    expect(parseFloat(first.style.width)).toBeGreaterThan(100)
    expect(parseFloat(first.style.height)).toBeGreaterThan(10)
    await areas[0]!.trigger('mouseenter')
    const edge = wrapper.findAll('[data-diagram-edge]')[0]!.element as SVGPathElement
    expect(edge.getAttribute('stroke')).toBe('#60a5fa')
    expect((edge.getAttribute('style') ?? '')).toContain('drop-shadow')
    wrapper.unmount()
  })

  it('shares hover state between the arrow and its relation box', async () => {
    const wrapper = await mountGraph()
    const label = wrapper.find('[data-diagram-label]').element as HTMLElement
    expect(label.className).not.toContain('border-blue-400')

    await wrapper.findAll('[data-diagram-edge-area]')[0]!.trigger('mouseenter')
    expect(label.className).toContain('border-blue-400')
    wrapper.unmount()
  })

  it('gives the expanded diagram modal a frosted-glass overlay and panel', async () => {
    const wrapper = await mountGraph()
    await wrapper.find('[data-testid="research-plan-graph-expand"]').trigger('click')
    await flushPromises()
    const modal = document.body.querySelector('[data-testid="research-plan-graph-modal"]') as HTMLElement
    expect(modal.className).toContain('backdrop-blur-2xl')
    expect(modal.className).toContain('bg-popover/85')
    const overlay = modal.parentElement?.querySelector('[data-slot="dialog-overlay"]') as HTMLElement | null
    expect(overlay?.className).toContain('backdrop-blur-md')
    wrapper.unmount()
  })

  it('shows the relation why in the tooltip on hovering an edge label', async () => {
    const wrapper = await mountGraph()
    const label = wrapper.find('[data-diagram-label]')
    expect(label.exists()).toBe(true)
    await label.trigger('mouseenter')
    const tooltip = document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')
    expect(tooltip!.textContent).toMatch(/extraction turns|export orientation/)
    wrapper.unmount()
  })

  it('shows the same hover tooltip on the expanded diagram', async () => {
    const wrapper = await mountGraph()
    await wrapper.find('[data-testid="research-plan-graph-expand"]').trigger('click')
    await flushPromises()
    const node = document.body.querySelector('[data-diagram-node="modal-c1"]') as HTMLElement
    expect(node).not.toBeNull()
    node.dispatchEvent(new MouseEvent('mouseenter'))
    await flushPromises()
    const tooltip = document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')
    expect(tooltip).not.toBeNull()
    expect(tooltip!.textContent).toContain('taking resources out')
    const unrelated = document.body.querySelector('[data-diagram-node="modal-c3"]') as HTMLElement
    expect(unrelated.style.opacity).toBe('0.2')
    node.dispatchEvent(new MouseEvent('mouseleave'))
    await flushPromises()
    expect(document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')).toBeNull()

    const label = document.body.querySelector('[data-diagram-label^="modal-"]') as HTMLElement
    expect(label).not.toBeNull()
    label.dispatchEvent(new MouseEvent('mouseenter'))
    await flushPromises()
    const edgeTooltip = document.body.querySelector('[data-testid="research-plan-graph-tooltip"]')
    expect(edgeTooltip!.textContent).toMatch(/extraction turns|export orientation/)
    wrapper.unmount()
  })
})
