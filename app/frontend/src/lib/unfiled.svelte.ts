// The vault's unfiled cards: the ones filed in no category, which is what
// the Inbox shows. The list is read again whenever something that could
// change it happens; reads that would overlap are folded into one more.
import type { CardSummary } from './api/contract.gen'
import { errorMessage } from './toast.svelte'

export class UnfiledCards {
  cards = $state<CardSummary[]>([])
  state = $state<'idle' | 'loading' | 'ready' | 'error'>('idle')
  error = $state('')
  #read: () => Promise<CardSummary[]>
  #reading = false
  #again = false

  constructor(read: () => Promise<CardSummary[]>) {
    this.#read = read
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
        this.cards = await this.#read()
        this.state = 'ready'
      } catch (error) {
        this.error = errorMessage(error)
        this.state = 'error'
      }
    } while (this.#again)
    this.#reading = false
  }
}
