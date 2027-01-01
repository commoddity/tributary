export type PanelGeometry = {
  anchorLeft: number
  anchorTop: number
  anchorRight?: number
  anchorBottom?: number
  panelWidth: number
  panelHeight: number
  viewportWidth: number
  viewportHeight: number
  margin: number
  rightBound?: number
  columnRight?: number
}

export type PanelPoint = { left: number; top: number }

export function clampPanelToViewport(
  left: number,
  top: number,
  input: {
    panelWidth: number
    panelHeight: number
    viewportWidth: number
    viewportHeight: number
    margin: number
    rightBound?: number
  },
): PanelPoint {
  const bound =
    input.rightBound !== undefined
      ? Math.min(input.rightBound, input.viewportWidth)
      : input.viewportWidth
  const maxLeft = Math.max(input.margin, bound - input.panelWidth - input.margin)
  const maxTop = Math.max(input.margin, input.viewportHeight - input.panelHeight - input.margin)
  return {
    left: Math.min(Math.max(input.margin, left), maxLeft),
    top: Math.min(Math.max(input.margin, top), maxTop),
  }
}

export function placePanelBesideAnchor(geometry: PanelGeometry): PanelPoint {
  if (geometry.rightBound !== undefined) {
    const desired = (geometry.columnRight ?? geometry.anchorRight ?? geometry.anchorLeft) + geometry.margin
    const bound = Math.min(geometry.rightBound, geometry.viewportWidth)
    const left = Math.min(desired, bound - geometry.panelWidth - geometry.margin)
    return clampPanelToViewport(left, geometry.anchorTop, geometry)
  }
  const bottom = geometry.anchorBottom ?? geometry.anchorTop
  const below = bottom + geometry.margin
  const above = geometry.anchorTop - geometry.panelHeight - geometry.margin
  const top =
    below + geometry.panelHeight > geometry.viewportHeight - geometry.margin && above >= geometry.margin
      ? above
      : below
  return clampPanelToViewport(geometry.anchorLeft, top, geometry)
}

export function placePanelCentred(input: {
  panelWidth: number
  panelHeight: number
  viewportWidth: number
  viewportHeight: number
  margin: number
  rightBound?: number
}): PanelPoint {
  return clampPanelToViewport(
    (input.viewportWidth - input.panelWidth) / 2,
    (input.viewportHeight - input.panelHeight) / 2,
    input,
  )
}

export type CitationAnchor = {
  anchor: HTMLElement | null
  columnSelector?: string
  rightSlotSelector?: string
}

export type CitationPlacement = {
  columnRight: number | undefined
  rightBound: number
}

/** Measures the conversation column's right edge and the right panel's left edge. */
export function measureCitationPlacement(
  anchor: HTMLElement | null,
  input: { columnSelector?: string; rightSlotSelector?: string; viewportWidth: number } = {
    viewportWidth: typeof window !== 'undefined' ? window.innerWidth : 0,
  },
): CitationPlacement {
  const columnSelector = input.columnSelector ?? '[data-conversation-column]'
  const rightSlotSelector = input.rightSlotSelector ?? '[data-testid="source-slot"]'
  const column = anchor?.closest<HTMLElement>(columnSelector) ?? document.querySelector<HTMLElement>(columnSelector)
  const columnRight = column ? column.getBoundingClientRect().right : undefined
  const slot = document.querySelector<HTMLElement>(rightSlotSelector)
  let rightBound = input.viewportWidth
  if (slot) {
    const rect = slot.getBoundingClientRect()
    if (rect.width > 0 && rect.left > 0) {
      rightBound = rect.left
    }
  }
  return { columnRight, rightBound }
}
