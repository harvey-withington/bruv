// One text file open in the editor: its draft, what is known to be on
// disk, saving, and what happens when another program changes the file.
//
// Every save carries the hash of the file as the editor last saw it. If
// the file has changed since, nothing is written and the user chooses:
// read the file again (their edits go), write over it, or keep editing
// (saving by itself stops until they save by hand, which asks again).
// The file is looked at again when the window gets the focus back.
import type { WorkspaceFileContent, WorkspaceFileStamp, WorkspaceSaveResult } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

/** Where a document is read from and written to. */
export interface DocumentSource {
  open(): Promise<WorkspaceFileContent>
  stamp(): Promise<WorkspaceFileStamp>
  /** An empty hash writes over whatever is there. */
  save(content: string, expectedHash: string): Promise<WorkspaceSaveResult>
  /**
   * Saves content as a new document called name, beside this one; the
   * editor carries on in the copy. Only where there is such a thing (a
   * card's text attachment); a workspace file has none.
   */
  saveAs?(name: string, content: string): Promise<SavedAs>
}

/** The copy Save as made: where it is read and written, and what it is called. */
export interface SavedAs {
  source: DocumentSource
  path: string
}

/** What to do about a file that changed on disk under unsaved edits. */
export type ConflictChoice = 'reload' | 'overwrite' | 'keep'

export interface DocumentHooks {
  /** The file changed on disk and the draft has edits: only the user can say which wins. */
  resolveConflict(): Promise<ConflictChoice>
  /** The file changed on disk, there was nothing to lose, and it was read again. */
  onReloaded?(): void
}

export type DocumentStatus = 'loading' | 'ready' | 'error'

export const AUTOSAVE_MS = 1000

export class DocumentSession {
  status = $state<DocumentStatus>('loading')
  loadError = $state('')
  /** The draft: what the editor shows. */
  text = $state('')
  /** What was last known to be on disk. */
  savedText = $state('')
  saving = $state(false)
  saveError = $state('')
  /** A read from disk after the file changed there failed; the draft is untouched. */
  syncError = $state('')
  /** Saving by itself is off until the user settles a change on disk. */
  paused = $state(false)

  readonly dirty = $derived(this.text !== this.savedText)

  /** The document as it was opened (or last read again): what Save as puts back, since saving by itself has been writing over it. */
  #openedText = ''
  #stamp: WorkspaceFileStamp | null = null
  #timer: ReturnType<typeof setTimeout> | null = null
  #inFlight: Promise<boolean> | null = null
  #asking = false
  #disposed = false
  readonly #source: DocumentSource
  readonly #hooks: DocumentHooks
  readonly #autosaveMs: number

  constructor(source: DocumentSource, hooks: DocumentHooks, autosaveMs = AUTOSAVE_MS) {
    this.#source = source
    this.#hooks = hooks
    this.#autosaveMs = autosaveMs
  }

  #take(file: WorkspaceFileContent): void {
    this.text = file.content
    this.savedText = file.content
    this.#openedText = file.content
    this.#stamp = file.stamp
    this.saveError = ''
    this.syncError = ''
    this.paused = false
  }

  async load(): Promise<void> {
    this.status = 'loading'
    try {
      const file = await this.#source.open()
      if (this.#disposed) return
      this.#take(file)
      this.status = 'ready'
    } catch (error) {
      this.loadError = errorMessage(error)
      this.status = 'error'
    }
  }

  /** Every change the editor makes; a save follows once typing has stopped for a second. */
  edit(text: string): void {
    this.text = text
    this.saveError = ''
    this.#schedule()
  }

  #unschedule(): void {
    if (this.#timer) clearTimeout(this.#timer)
    this.#timer = null
  }

  #schedule(): void {
    this.#unschedule()
    if (this.paused) return
    this.#timer = setTimeout(() => {
      this.#timer = null
      void this.#save(false)
    }, this.#autosaveMs)
  }

  async #settle(): Promise<void> {
    while (this.#inFlight) await this.#inFlight
  }

  /** Saves now if there is anything to save. Resolves true when the draft is on disk afterwards. */
  async flush(): Promise<boolean> {
    // A save already running carries the text as it was when it started:
    // wait for it, then save whatever was typed since.
    await this.#settle()
    this.#unschedule()
    return this.dirty ? this.#save(false) : true
  }

  #save(overwrite: boolean): Promise<boolean> {
    if (this.status !== 'ready' || this.saving) return Promise.resolve(false)
    const run = this.#runSave(overwrite)
    this.#inFlight = run
    void run.finally(() => {
      if (this.#inFlight === run) this.#inFlight = null
    })
    return run
  }

  async #runSave(overwrite: boolean): Promise<boolean> {
    const text = this.text
    this.saving = true
    let failed = false
    try {
      const result = await this.#source.save(text, overwrite ? '' : (this.#stamp?.hash ?? ''))
      if (this.#disposed) return false
      if (result.diverged) {
        this.saving = false
        return await this.#conflict()
      }
      this.#stamp = result.stamp
      this.savedText = text
      this.saveError = ''
      this.paused = false
      return true
    } catch (error) {
      failed = true
      this.saveError = errorMessage(error)
      return false
    } finally {
      this.saving = false
      // Typed during the save: go again. Not after a failure, which would
      // try every second for ever on a full disk; the next edit tries.
      if (!failed && !this.#disposed && this.dirty && !this.paused && !this.#asking) this.#schedule()
    }
  }

  /** Asks which version wins, and does it. Resolves true when the draft and the disk agree afterwards. */
  async #conflict(): Promise<boolean> {
    if (this.#asking) return false
    this.#asking = true
    this.paused = true
    this.#unschedule()
    let choice: ConflictChoice
    try {
      choice = await this.#hooks.resolveConflict()
    } finally {
      this.#asking = false
    }
    if (this.#disposed || choice === 'keep') return false
    return choice === 'overwrite' ? this.#save(true) : this.#reload()
  }

  /** When the window gets the focus back: did another program change the file? A check that fails is let go; the next save says what is wrong. */
  async checkExternal(): Promise<void> {
    if (this.status !== 'ready' || this.saving || this.#asking || !this.#stamp) return
    let current: WorkspaceFileStamp
    try {
      current = await this.#source.stamp()
    } catch {
      return
    }
    if (this.#disposed || this.#asking || this.saving || current.hash === this.#stamp?.hash) return
    if (this.dirty) await this.#conflict()
    else if (await this.#reload()) this.#hooks.onReloaded?.()
  }

  /** Puts what is on disk now in place of the draft. A failure is shown beside the editor, never thrown. */
  async #reload(): Promise<boolean> {
    this.#unschedule()
    try {
      const file = await this.#source.open()
      if (!this.#disposed) this.#take(file)
      return true
    } catch (error) {
      if (!this.#disposed) this.syncError = errorMessage(error)
      return false
    }
  }

  /** Throws the draft away: what was last on disk is what the editor shows. */
  discard(): void {
    this.#unschedule()
    this.text = this.savedText
  }

  /** Whether this document can be saved as a copy (a text attachment can; a workspace file can't). */
  get canSaveAs(): boolean {
    return this.#source.saveAs !== undefined
  }

  /**
   * Save as, as 1.0 did it: the draft becomes a new document called name,
   * and this one goes back to how it was when it was opened. The put-back
   * names the stamp of the last save, so a change made elsewhere meanwhile
   * is never written over; the copy is safe either way. This session is
   * done afterwards: open the copy in a new one.
   */
  async saveAs(name: string): Promise<SavedAs> {
    if (!this.#source.saveAs) throw new Error('this document has no copies')
    await this.#settle()
    this.#unschedule()
    const saved = await this.#source.saveAs(name, this.text)
    const hash = this.#stamp?.hash
    if (this.savedText !== this.#openedText && hash) {
      try {
        await this.#source.save(this.#openedText, hash)
      } catch {
        // The original keeps what was saved by itself; the copy is what matters.
      }
    }
    this.text = this.savedText = this.#openedText
    this.dispose()
    return saved
  }

  /**
   * The editor went away without being closed (the card closed under it):
   * saves a draft if saving by itself may, then stops. Resolves false when
   * a draft was left unsaved, for the host to say so.
   */
  async close(): Promise<boolean> {
    if (this.#disposed) return true
    await this.#settle()
    this.#unschedule()
    let saved = !this.dirty
    if (!saved && this.status === 'ready' && !this.paused && !this.#asking) saved = await this.#save(false)
    this.dispose()
    return saved
  }

  /** Stops the timer; an answer still on its way is dropped. */
  dispose(): void {
    this.#disposed = true
    this.#unschedule()
  }
}
