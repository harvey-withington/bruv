// Single-key shortcuts (?, P, W) stand down while a field has the
// keyboard, so typing the letter types it.

/** Embedded apps that own every key pressed in them: UNCLI's chat, whose
 *  fields are in its shadow root, and its session list. */
const OWNS_KEYS = 'uncli-chat, uncli-session-list'

/** Whether a key went to somewhere text is typed, or to an embedded app.
 *  The key's own target is read through shadow roots (composedPath): the
 *  event's target there is only the element hosting them. */
export function typingIn(event: Event): boolean {
  const target = event.composedPath()[0] ?? event.target
  if (target instanceof HTMLElement && (target.isContentEditable || target.closest('input, textarea, select') !== null)) return true
  return inEmbeddedApp(event)
}

/** Whether a key was pressed inside an embedded app, which handles its own
 *  Escape and Enter (UNCLI's chat offers them to the host first, as
 *  uncli-escape and uncli-submit). Asked while the key is dispatched. */
export function inEmbeddedApp(event: Event): boolean {
  return event.composedPath().some((node) => node instanceof Element && node.matches(OWNS_KEYS))
}

/** A key pressed on its own: no Ctrl, Cmd or Alt held with it. */
export function bare(event: KeyboardEvent): boolean {
  return !event.ctrlKey && !event.metaKey && !event.altKey
}
