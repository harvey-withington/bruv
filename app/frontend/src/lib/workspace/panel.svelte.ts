// The Workspace panel beside the board: whether it is open, how wide it
// is, and which of its sections are folded. All kept on the device.

export const MIN_WIDTH = 300
export const MAX_WIDTH = 860
export const DEFAULT_WIDTH = 380

const OPEN_KEY = 'bruv-workspace-panel-open'
const WIDTH_KEY = 'bruv-workspace-panel-width'
const SECTIONS_KEY = 'bruv-workspace-panel-sections'

export type PanelSection = 'details' | 'settings' | 'publishing'

export function clampWidth(width: number): number {
  return Number.isFinite(width) ? Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, Math.round(width))) : DEFAULT_WIDTH
}

function readSections(): Partial<Record<PanelSection, boolean>> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(SECTIONS_KEY) ?? '{}')
    return typeof stored === 'object' && stored !== null ? (stored as Partial<Record<PanelSection, boolean>>) : {}
  } catch {
    return {}
  }
}

class WorkspacePanelLayout {
  open = $state(false)
  width = $state(DEFAULT_WIDTH)
  #sections = $state<Partial<Record<PanelSection, boolean>>>({})

  constructor() {
    this.reset()
  }

  toggle(): void {
    this.open = !this.open
    localStorage.setItem(OPEN_KEY, String(this.open))
  }

  /** Sets the width while dragging; `keep` when the drag ends. */
  resize(width: number): void {
    this.width = clampWidth(width)
  }

  keep(): void {
    localStorage.setItem(WIDTH_KEY, String(this.width))
  }

  /** Whether a section is unfolded. They start folded: the files are what the panel is for. */
  shows(section: PanelSection): boolean {
    return this.#sections[section] === true
  }

  setSection(section: PanelSection, open: boolean): void {
    if (this.shows(section) === open) return
    this.#sections = { ...this.#sections, [section]: open }
    localStorage.setItem(SECTIONS_KEY, JSON.stringify(this.#sections))
  }

  /** Reads the device's settings again: for tests. */
  reset(): void {
    this.open = localStorage.getItem(OPEN_KEY) === 'true'
    this.width = clampWidth(Number(localStorage.getItem(WIDTH_KEY) ?? DEFAULT_WIDTH))
    this.#sections = readSections()
  }
}

export const workspacePanel = new WorkspacePanelLayout()
