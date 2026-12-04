// A list read from the backend and read again whenever something that
// could change it happens. Reads that would overlap are folded into one
// more; a failed read keeps what was there and says so.
import { errorMessage } from './toast.svelte'

export type ListState = 'idle' | 'loading' | 'ready' | 'error'

export class LiveList<T> {
  items = $state<T[]>([])
  state = $state<ListState>('idle')
  error = $state('')
  #read: () => Promise<T[]>
  #reading = false
  #again = false

  constructor(read: () => Promise<T[]>) {
    this.#read = read
  }

  /** True once it has been asked for: only then is it worth keeping current. */
  get wanted(): boolean {
    return this.state !== 'idle'
  }

  /** Back to nothing read: what it listed belongs to something no longer on show. */
  reset(): void {
    this.items = []
    this.state = 'idle'
  }

  async refresh(): Promise<void> {
    if (this.#reading) {
      this.#again = true
      return
    }
    this.#reading = true
    if (this.state === 'idle' || this.state === 'error') this.state = 'loading'
    do {
      this.#again = false
      try {
        this.items = await this.#read()
        this.state = 'ready'
      } catch (error) {
        this.error = errorMessage(error)
        this.state = 'error'
      }
    } while (this.#again)
    this.#reading = false
  }
}
