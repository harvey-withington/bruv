// Single-key shortcuts (?, P, W) stand down while a field has the
// keyboard, so typing the letter types it.

/** Whether the key went to somewhere text is typed. */
export function typingIn(target: EventTarget | null): boolean {
  return target instanceof HTMLElement && (target.isContentEditable || target.closest('input, textarea, select') !== null)
}

/** A key pressed on its own: no Ctrl, Cmd or Alt held with it. */
export function bare(event: KeyboardEvent): boolean {
  return !event.ctrlKey && !event.metaKey && !event.altKey
}
