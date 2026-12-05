// The Workspace panel beside the board: whether it is open, how wide it
// is, and which of its sections are folded. All kept on the device.
import { SidePanelLayout } from '../sidePanel.svelte'

export { clampWidth, DEFAULT_WIDTH, MAX_WIDTH, MIN_WIDTH } from '../sidePanel.svelte'

const SECTIONS_KEY = 'bruv-workspace-panel-sections'

/** 1.0's two folds under the files: what this device does with them, and what BRUV knows of the folder. */
export type PanelSection = 'device' | 'details'

function readSections(): Partial<Record<PanelSection, boolean>> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(SECTIONS_KEY) ?? '{}')
    return typeof stored === 'object' && stored !== null ? (stored as Partial<Record<PanelSection, boolean>>) : {}
  } catch {
    return {}
  }
}

class WorkspacePanelLayout extends SidePanelLayout {
  #sections = $state<Partial<Record<PanelSection, boolean>>>({})

  constructor() {
    super('workspace')
    this.#sections = readSections()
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

  override reset(): void {
    super.reset()
    this.#sections = readSections()
  }
}

export const workspacePanel = new WorkspacePanelLayout()
