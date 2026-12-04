// "What would capturing this address do?", asked as the address is
// typed. A verdict is always about one address: a check that fails is
// its own state, never mistaken for "BRUV can't capture this", and an
// answer about an address since replaced is dropped.
import type { CapturePreview } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

export const PREFLIGHT_DELAY = 300

export class Preflight {
  checking = $state(false)
  /** Why the last check failed; "" when it didn't. */
  error = $state('')
  #preview = $state<CapturePreview | null>(null)
  #about = $state('')
  #seq = 0
  #timer: ReturnType<typeof setTimeout> | undefined
  readonly #read: (url: string) => Promise<CapturePreview>

  constructor(read: (url: string) => Promise<CapturePreview>) {
    this.#read = read
  }

  /** The verdict on this address, or null while there is none. */
  verdict(url: string): CapturePreview | null {
    return this.#about !== '' && this.#about === url.trim() ? this.#preview : null
  }

  /** Checks now. */
  async check(raw: string): Promise<void> {
    clearTimeout(this.#timer)
    const url = raw.trim()
    const mine = ++this.#seq
    this.#preview = null
    this.#about = ''
    this.error = ''
    this.checking = url !== ''
    if (!url) return
    try {
      const preview = await this.#read(url)
      if (mine !== this.#seq) return
      this.#preview = preview
      this.#about = url
    } catch (error) {
      if (mine === this.#seq) this.error = errorMessage(error)
    } finally {
      if (mine === this.#seq) this.checking = false
    }
  }

  /** Checks once typing has paused. */
  schedule(url: string): void {
    clearTimeout(this.#timer)
    this.checking = url.trim() !== ''
    this.#timer = setTimeout(() => void this.check(url), PREFLIGHT_DELAY)
  }

  cancel(): void {
    clearTimeout(this.#timer)
    this.#seq++
  }
}
