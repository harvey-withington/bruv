// The one panel beside the board, as 1.0's: the project chat and the
// Workspace are its two tabs. Whether it is open, which tab is in front
// and how wide it is are kept on the device.

export const MIN_WIDTH = 300
export const MAX_WIDTH = 860
export const DEFAULT_WIDTH = 380

/** The panel's tabs, in 1.0's order: the chat, then the workspace. */
export const SIDE_TABS = ['chat', 'workspace'] as const
export type SideTab = (typeof SIDE_TABS)[number]

const OPEN_KEY = 'bruv-side-panel-open'
const TAB_KEY = 'bruv-side-panel-tab'
const WIDTH_KEY = 'bruv-side-panel-width'

export function clampWidth(width: number): number {
  return Number.isFinite(width) ? Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, Math.round(width))) : DEFAULT_WIDTH
}

class SidePanelLayout {
  open = $state(false)
  tab = $state<SideTab>('chat')
  width = $state(DEFAULT_WIDTH)

  constructor() {
    this.#read()
  }

  /** Whether the panel is open on this tab: its top bar button is pressed. */
  showing(tab: SideTab): boolean {
    return this.open && this.tab === tab
  }

  /** 1.0's top bar buttons and P / W: open the panel on the tab, or close it when that tab is already in front. */
  toggle(tab: SideTab): void {
    if (this.showing(tab)) this.close()
    else this.show(tab)
  }

  show(tab: SideTab): void {
    this.tab = tab
    this.open = true
    this.#save()
  }

  close(): void {
    this.open = false
    this.#save()
  }

  /** Sets the width while dragging; `keep` when the drag ends. */
  resize(width: number): void {
    this.width = clampWidth(width)
  }

  keep(): void {
    localStorage.setItem(WIDTH_KEY, String(this.width))
  }

  /** Reads the device's settings again: for tests. */
  reset(): void {
    this.#read()
  }

  #save(): void {
    localStorage.setItem(OPEN_KEY, String(this.open))
    localStorage.setItem(TAB_KEY, this.tab)
  }

  #read(): void {
    this.open = localStorage.getItem(OPEN_KEY) === 'true'
    this.tab = SIDE_TABS.find((tab) => tab === localStorage.getItem(TAB_KEY)) ?? 'chat'
    this.width = clampWidth(Number(localStorage.getItem(WIDTH_KEY) ?? DEFAULT_WIDTH))
  }
}

export const sidePanel = new SidePanelLayout()
