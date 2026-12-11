// Back is Escape. While anything is open over the page (a dialog, a menu,
// an edit, the drawer: whatever is on the layer stack), Back (the phone's
// back button or gesture, the browser's) ends the topmost thing and the
// page stays where it is; with nothing open, Back goes back.
//
// While something is open there is one entry of ours on top of the
// history, at the same address, for Back to take away. Taking it is the
// signal. Nothing ever takes it away on its own (a history.back() of our
// own races whatever navigates next), so when things close some other way
// it stays, stale: the next Back that takes it finds nothing open and
// goes back once more itself, so each press is still one step.
//
// The router asks here to move through history, so a step it takes is not
// read as the user's Back.

const MARK = 'bruvBack'

export interface BackHooks {
  /** Whether anything is open. */
  open(): boolean
  /** Ends the topmost thing, as Escape would. */
  escape(): void
}

type EntryState = Record<string, unknown>

let hooks: BackHooks | null = null
/** The entry the window is on is ours. */
let onOurs = isOurs(history.state)
/** A step the router took is under way: its arrival is not Back. */
let passing = false

function isOurs(state: unknown): boolean {
  return typeof state === 'object' && state !== null && (state as EntryState)[MARK] === true
}

/** The state of the entry the window is on, as a record. */
export function entryState(): EntryState {
  const state: unknown = history.state
  return typeof state === 'object' && state !== null ? { ...(state as EntryState) } : {}
}

/** Whatever is open once this settles still needs Back to have something to take. */
function rearmSoon(): void {
  setTimeout(() => {
    if (hooks?.open()) arm()
  })
}

function onPopState(event: PopStateEvent): void {
  const wasOnOurs = onOurs
  onOurs = isOurs(event.state)
  if (passing) {
    passing = false
    rearmSoon()
    return
  }
  // Moving onto ours, or between the router's own entries, is ordinary navigation.
  if (onOurs || !wasOnOurs) return
  if (!hooks?.open()) {
    history.back()
    return
  }
  hooks.escape()
  if (!passing) rearmSoon()
}

/** Called by the layer stack, which is what Back closes things on. */
export function installBack(next: BackHooks): void {
  if (!hooks) window.addEventListener('popstate', onPopState)
  hooks = next
}

/** Something is open: give Back an entry to take. */
export function arm(): void {
  if (onOurs || passing) return
  history.pushState({ ...entryState(), [MARK]: true }, '', location.href)
  onOurs = true
}

/** A new entry for the router (opening a card, showing a project). */
export function pushEntry(url: string, state: EntryState = {}): void {
  history.pushState(state, '', url)
  onOurs = false
}

/** Corrects the address of the entry the window is on, keeping what it is (ours stays ours). */
export function replaceEntry(url: string, changes: EntryState = {}): void {
  history.replaceState({ ...entryState(), ...changes }, '', url)
}

/** Goes back to the router's entry under this one, past ours if it is on top. */
export function goBack(): void {
  passing = true
  history.go(onOurs ? -2 : -1)
}
