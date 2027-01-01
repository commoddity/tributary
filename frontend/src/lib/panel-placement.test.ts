// @vitest-environment jsdom

import { describe, expect, it } from 'vitest'

import { placePanelBesideAnchor, measureCitationPlacement, type PanelGeometry } from './panel-placement'

const base: PanelGeometry = {
  anchorLeft: 300,
  anchorTop: 200,
  anchorRight: 330,
  anchorBottom: 220,
  panelWidth: 512,
  panelHeight: 400,
  viewportWidth: 1400,
  viewportHeight: 900,
  margin: 8,
}

describe('placePanelBesideAnchor', () => {
  it('opens to the right of the column right edge when rightBound is given', () => {
    const point = placePanelBesideAnchor({
      ...base,
      columnRight: 700,
      rightBound: 1400,
    })
    expect(point.left).toBe(708)
    expect(point.top).toBe(200)
  })

  it('pushes the panel against an open right panel left edge', () => {
    const point = placePanelBesideAnchor({
      ...base,
      columnRight: 700,
      rightBound: 1000,
    })
    expect(point.left).toBe(1000 - 512 - 8)
    expect(point.left + 512).toBeLessThanOrEqual(1000 - 8)
  })

  it('clamps left and top to the viewport', () => {
    const point = placePanelBesideAnchor({
      ...base,
      columnRight: 1300,
      rightBound: 1400,
      anchorTop: 20,
    })
    expect(point.left).toBeLessThanOrEqual(1400 - 512 - 8)
    expect(point.top).toBeGreaterThanOrEqual(8)
  })

  it('keeps the legacy below-anchor placement without rightBound', () => {
    const point = placePanelBesideAnchor(base)
    expect(point.left).toBe(300)
    expect(point.top).toBe(220 + 8)
  })
})

describe('measureCitationPlacement', () => {
  it('reads the column right edge and the right slot left edge', () => {
    const column = document.createElement('div')
    column.setAttribute('data-conversation-column', '')
    column.getBoundingClientRect = () => ({
      top: 0,
      bottom: 100,
      left: 200,
      right: 1080,
      width: 880,
      height: 100,
      x: 200,
      y: 0,
      toJSON() {},
    }) as DOMRect
    const slot = document.createElement('div')
    slot.setAttribute('data-testid', 'source-slot')
    slot.getBoundingClientRect = () => ({
      top: 0,
      bottom: 900,
      left: 1016,
      right: 1400,
      width: 384,
      height: 900,
      x: 1016,
      y: 0,
      toJSON() {},
    }) as DOMRect
    const anchor = document.createElement('button')
    column.appendChild(anchor)
    document.body.append(column, slot)

    const result = measureCitationPlacement(anchor, { viewportWidth: 1400 })
    expect(result.columnRight).toBe(1080)
    expect(result.rightBound).toBe(1016)

    column.remove()
    slot.remove()
  })

  it('falls back to the viewport when no right panel is mounted', () => {
    const anchor = document.createElement('button')
    document.body.append(anchor)
    const result = measureCitationPlacement(anchor, { viewportWidth: 1400 })
    expect(result.columnRight).toBeUndefined()
    expect(result.rightBound).toBe(1400)
    anchor.remove()
  })
})
