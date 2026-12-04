// The wide layout's sidebar: how wide it is, and whether it is folded
// down to a rail of icons. Both are kept on the device.

export const MIN_WIDTH = 160
export const MAX_WIDTH = 500
export const DEFAULT_WIDTH = 260
export const RAIL_WIDTH = 48

/** v1's key, so the width carries over. */
const WIDTH_KEY = 'bruv-sidebar-width'
const COLLAPSED_KEY = 'bruv-sidebar-collapsed'

export function clampWidth(width: number): number {
  return Number.isFinite(width) ? Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, Math.round(width))) : DEFAULT_WIDTH
}

class SidebarLayout {
  width = $state(clampWidth(Number(localStorage.getItem(WIDTH_KEY) ?? DEFAULT_WIDTH)))
  collapsed = $state(localStorage.getItem(COLLAPSED_KEY) === 'true')

  /** Sets the width while dragging; `keep` when the drag ends. */
  resize(width: number): void {
    this.width = clampWidth(width)
  }

  keep(): void {
    localStorage.setItem(WIDTH_KEY, String(this.width))
  }

  toggle(): void {
    this.collapsed = !this.collapsed
    localStorage.setItem(COLLAPSED_KEY, String(this.collapsed))
  }

  /** Reads the device's settings again: for tests. */
  reset(): void {
    this.width = clampWidth(Number(localStorage.getItem(WIDTH_KEY) ?? DEFAULT_WIDTH))
    this.collapsed = localStorage.getItem(COLLAPSED_KEY) === 'true'
  }
}

export const sidebarLayout = new SidebarLayout()
