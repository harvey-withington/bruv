// Saves to one thing, one at a time. While a save is in flight, later
// edits merge into a single one that goes next, so a burst of changes
// (ticking down a checklist) costs two requests, not twenty, and they can
// never arrive out of order.

/** How a save ended: null when it worked, otherwise what was thrown. */
export type SaveFailure = { error: unknown } | null

export class SaveQueue<E> {
  readonly #send: (edit: E) => Promise<void>
  readonly #merge: (earlier: E, later: E) => E
  #waiting: { edit: E; done: ((failure: SaveFailure) => void)[] } | null = null
  #running = false
  #idle: (() => void)[] = []

  constructor(send: (edit: E) => Promise<void>, merge: (earlier: E, later: E) => E) {
    this.#send = send
    this.#merge = merge
  }

  /** Whether a save is in flight or waiting. */
  get busy(): boolean {
    return this.#running || this.#waiting !== null
  }

  /** Whether an edit is waiting behind the save in flight. */
  get hasWaiting(): boolean {
    return this.#waiting !== null
  }

  /** Queues an edit. Resolves once the save carrying it has ended, with how it failed if it did. */
  push(edit: E): Promise<SaveFailure> {
    return new Promise((done) => {
      if (this.#waiting) {
        this.#waiting.edit = this.#merge(this.#waiting.edit, edit)
        this.#waiting.done.push(done)
      } else {
        this.#waiting = { edit, done: [done] }
      }
      if (!this.#running) void this.#run()
    })
  }

  /** Resolves when nothing is in flight or waiting. */
  settled(): Promise<void> {
    return this.busy ? new Promise((resolve) => this.#idle.push(resolve)) : Promise.resolve()
  }

  async #run(): Promise<void> {
    this.#running = true
    while (this.#waiting) {
      const { edit, done } = this.#waiting
      this.#waiting = null
      let failure: SaveFailure = null
      try {
        await this.#send(edit)
      } catch (error) {
        failure = { error }
      }
      done.forEach((resolve) => resolve(failure))
    }
    this.#running = false
    this.#idle.splice(0).forEach((resolve) => resolve())
  }
}
