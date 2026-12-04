// What the dialogs with a form in them share.

/**
 * A dialog's Enter handler that submits its form. Plain Enter is left
 * alone where the key already means something: a new line in a textarea,
 * pressing the focused button, opening a select. Ctrl+Enter always submits.
 */
export function submitOnEnter(submit: () => void): (event: KeyboardEvent) => boolean | void {
  return (event) => {
    const { target } = event
    const own = target instanceof HTMLTextAreaElement || target instanceof HTMLButtonElement || target instanceof HTMLSelectElement
    if (own && !event.ctrlKey && !event.metaKey) return false
    submit()
  }
}
