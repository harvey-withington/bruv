// Asking before something destructive: `await askConfirm({...})` resolves
// true or false. One ConfirmDialog, mounted by App, shows the question.
// Clicking a delete button always asks; removing a row inside something
// being edited (a checklist item, a tag chip) never does.

// 1.0 asked with one message and Cancel / Confirm; a title and a verb of
// its own are optional, for a question that reads better split in two.
export interface ConfirmOptions {
  /** What is about to happen: "Delete this card?" */
  title?: string
  /** What it means, or the whole question when there is no title. */
  message?: string
  /** The verb on the button that goes ahead; 1.0's Confirm when absent. */
  confirmLabel?: string
  /** Colours the button as destructive (default true). */
  danger?: boolean
}

interface Pending extends ConfirmOptions {
  resolve: (confirmed: boolean) => void
}

class ConfirmState {
  pending = $state<Pending | null>(null)

  ask(options: ConfirmOptions): Promise<boolean> {
    this.pending?.resolve(false) // a second question replaces the first
    return new Promise((resolve) => {
      this.pending = { ...options, resolve }
    })
  }

  answer(confirmed: boolean): void {
    const pending = this.pending
    this.pending = null
    pending?.resolve(confirmed)
  }
}

export const confirmState = new ConfirmState()

export const askConfirm = (options: ConfirmOptions): Promise<boolean> => confirmState.ask(options)
