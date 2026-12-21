// @vitest-environment node

import { describe, expect, it } from 'vitest'

import { layoutDiagram } from './diagram-layout'

const node = (id: string) => ({ id, width: 152, height: 44 })

function segmentHitsBox(
  a: { x: number; y: number },
  b: { x: number; y: number },
  box: { x: number; y: number; width: number; height: number },
): boolean {
  const left = Math.max(Math.min(a.x, b.x), box.x)
  const right = Math.min(Math.max(a.x, b.x), box.x + box.width)
  if (left > right) return false
  if (a.x === b.x) {
    const top = Math.min(a.y, b.y)
    const bottom = Math.max(a.y, b.y)
    return top <= box.y + box.height && bottom >= box.y
  }
  const at = (x: number) => a.y + ((b.y - a.y) * (x - a.x)) / (b.x - a.x)
  const y1 = at(left)
  const y2 = at(right)
  const top = Math.min(y1, y2)
  const bottom = Math.max(y1, y2)
  return top <= box.y + box.height && bottom >= box.y
}

describe('layoutDiagram', () => {
  it('places a chain top-down with no node overlaps and orthogonal edges', async () => {
    const layout = await layoutDiagram({
      nodes: [node('a'), node('b'), node('c')],
      edges: [
        { id: 'e1', source: 'a', target: 'b', label: 'transforms into' },
        { id: 'e2', source: 'b', target: 'c', label: 'reproduces' },
      ],
    })
    const a = layout.nodes.find((n) => n.id === 'a')!
    const b = layout.nodes.find((n) => n.id === 'b')!
    const c = layout.nodes.find((n) => n.id === 'c')!
    expect(a.y).toBeLessThan(b.y)
    expect(b.y).toBeLessThan(c.y)
    expect(layout.edges).toHaveLength(2)
    for (const edge of layout.edges) {
      expect(edge.points.length).toBeGreaterThanOrEqual(2)
      expect(edge.labelRect).not.toBeNull()
    }
    for (const edge of layout.edges) {
      for (const target of layout.nodes) {
        if (target.id === edge.source || target.id === edge.target) continue
        for (let i = 0; i + 1 < edge.points.length; i++) {
          expect(segmentHitsBox(edge.points[i]!, edge.points[i + 1]!, target)).toBe(false)
        }
      }
    }
  })

  it('routes parallel relations as separate edges with their own labels', async () => {
    const layout = await layoutDiagram({
      nodes: [node('a'), node('b')],
      edges: [
        { id: 'e1', source: 'a', target: 'b', label: 'transforms into' },
        { id: 'e2', source: 'a', target: 'b', label: 'presupposes' },
      ],
    })
    expect(layout.edges).toHaveLength(2)
    expect(layout.edges.map((e) => e.label).sort()).toEqual(['presupposes', 'transforms into'])
    expect(layout.edges[0]!.labelRect!.x).not.toBe(layout.edges[1]!.labelRect!.x)
  })

  it('honours the requested direction', async () => {
    const down = await layoutDiagram({
      nodes: [node('a'), node('b')],
      edges: [{ id: 'e1', source: 'a', target: 'b', label: 'mediates' }],
      direction: 'DOWN',
    })
    const right = await layoutDiagram({
      nodes: [node('a'), node('b')],
      edges: [{ id: 'e1', source: 'a', target: 'b', label: 'mediates' }],
      direction: 'RIGHT',
    })
    const downA = down.nodes.find((n) => n.id === 'a')!
    const downB = down.nodes.find((n) => n.id === 'b')!
    const rightA = right.nodes.find((n) => n.id === 'a')!
    const rightB = right.nodes.find((n) => n.id === 'b')!
    expect(downA.y).toBeLessThan(downB.y)
    expect(rightA.x).toBeLessThan(rightB.x)
  })
})
