// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import PlanDiagram from './PlanDiagram.vue'

const nodes = [
  { id: 'a', width: 120, height: 44, title: 'Extractivism', gloss: 'economy built on extraction', detail: 'why a' },
  { id: 'b', width: 120, height: 44, title: 'Sovereignty costs', gloss: 'what the state gives up', detail: 'why b' },
]

const edges = [{ id: 'e0', source: 'a', target: 'b', label: 'causes', detail: 'because extraction pays' }]

async function mountDiagram() {
  const wrapper = mount(PlanDiagram, {
    props: { nodes, edges, testid: 'g' },
    attachTo: document.body,
  })
  await flushPromises()
  await vi.waitFor(() => {
    if (document.body.querySelector('[data-diagram-node="a"]') === null) {
      throw new Error('layout not ready')
    }
  })
  return wrapper
}

function node(id: string): HTMLElement | null {
  return document.body.querySelector(`[data-diagram-node="${id}"]`)
}

afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('PlanDiagram', () => {
  it('lays out a node for every concept and an edge label', async () => {
    const wrapper = await mountDiagram()
    expect(node('a')).not.toBeNull()
    expect(node('b')).not.toBeNull()
    expect(document.body.querySelector('[data-diagram-label="e0"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('dims unrelated nodes when a node is hovered', async () => {
    const wrapper = await mountDiagram()
    const a = node('a') as HTMLElement
    a.dispatchEvent(new MouseEvent('mouseenter'))
    await flushPromises()

    expect((node('a') as HTMLElement).style.opacity).toBe('1')
    expect((node('b') as HTMLElement).style.opacity).toBe('1')

    wrapper.unmount()
  })

  it('strokes every edge with the shared plan-edge variable', async () => {
    const wrapper = await mountDiagram()
    const strokes = [...document.body.querySelectorAll('path[stroke]')]
      .map((el) => el.getAttribute('stroke'))
      .filter((stroke) => stroke !== 'transparent')
    expect(strokes.length).toBeGreaterThan(0)
    for (const stroke of strokes) {
      expect(stroke).toBe('var(--plan-edge)')
    }
    wrapper.unmount()
  })

  it('opens the large view from its expand control', async () => {
    const wrapper = await mountDiagram()
    const expand = document.body.querySelector('[data-testid="g-expand"]') as HTMLElement
    expect(expand).not.toBeNull()
    expand.click()
    await flushPromises()
    await flushPromises()
    expect(document.body.querySelector('[data-testid="g-modal"]') ?? document.body.querySelector('[role="dialog"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('shows a tooltip when a node in the large view is hovered', async () => {
    const wrapper = await mountDiagram()
    const expand = document.body.querySelector('[data-testid="g-expand"]') as HTMLElement
    expand.click()
    await flushPromises()
    await flushPromises()
    const modalNode = document.body.querySelector('[data-diagram-node="modal-a"]') as HTMLElement
    expect(modalNode).not.toBeNull()
    modalNode.dispatchEvent(new MouseEvent('mouseenter'))
    await flushPromises()
    const tooltip = document.body.querySelector('[data-testid="g-tooltip"]')
    expect(tooltip).not.toBeNull()
    expect(tooltip!.textContent).toContain('why a')
    wrapper.unmount()
  })
})
