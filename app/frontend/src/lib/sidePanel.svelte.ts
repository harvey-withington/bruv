// A panel beside the board: whether it is open and how wide it is, both
// kept on the device. The Workspace panel and the project chat are each
// one of these.

export const MIN_WIDTH = 300
export const MAX_WIDTH = 860
export const DEFAULT_WIDTH = 380

export function clampWidth(width: number): number {
  return Number.isFinite(width) ? Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, Math.round(width))) : DEFAULT_WIDTH
}

export class SidePanelLayout {
  open = $state(false)
  width = $state(DEFAULT_WIDTH)
  readonly #openKey: string
  readonly #widthKey: string

  /** `name` tells the panels apart in what the device keeps. */
  constructor(name: string) {
    this.#openKey = `bruv-${name}-panel-open`
    this.#widthKey = `bruv-${name}-panel-width`
    this.#read()
  }

  toggle(): void {
    this.open = !this.open
    localStorage.setItem(this.#openKey, String(this.open))
  }

  /** Sets the width while dragging; `keep` when the drag ends. */
  resize(width: number): void {
    this.width = clampWidth(width)
  }

  keep(): void {
    localStorage.setItem(this.#widthKey, String(this.width))
  }

  /** Reads the device's settings again: for tests. */
  reset(): void {
    this.#read()
  }

  #read(): void {
    this.open = localStorage.getItem(this.#openKey) === 'true'
    this.width = clampWidth(Number(localStorage.getItem(this.#widthKey) ?? DEFAULT_WIDTH))
  }
}
