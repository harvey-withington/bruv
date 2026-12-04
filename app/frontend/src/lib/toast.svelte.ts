// Toasts: how the app tells the user something happened. An error stays
// until it is dismissed (it may need reading twice); anything else goes
// after a few seconds.

export type ToastKind = 'info' | 'success' | 'error'

export interface Toast {
  id: number
  kind: ToastKind
  message: string
}

export const TOAST_MS = 4000

class Toasts {
  items = $state<Toast[]>([])
  #nextId = 1

  show(message: string, kind: ToastKind = 'info'): number {
    const id = this.#nextId++
    this.items.push({ id, kind, message })
    if (kind !== 'error') setTimeout(() => this.dismiss(id), TOAST_MS)
    return id
  }

  dismiss(id: number): void {
    this.items = this.items.filter((toast) => toast.id !== id)
  }
}

export const toasts = new Toasts()

export const showToast = (message: string, kind: ToastKind = 'info'): number => toasts.show(message, kind)

/** The message of whatever was thrown, for a toast or an inline error. */
export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
