// The colours last applied in the colour picker, most recent first,
// remembered per device (not per vault).
import { normalizeHex } from './color'

/** BRUV 1.0's key, kept so a device's recents carry over. */
export const RECENTS_KEY = 'bruv:colorPickerRecents'
export const MAX_RECENTS = 10

/** The remembered colours; an unreadable store reads as none. */
export function loadRecents(): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(RECENTS_KEY) ?? '[]')
    if (!Array.isArray(stored)) return []
    const colors = stored.flatMap((entry) => (typeof entry === 'string' ? (normalizeHex(entry) ?? []) : []))
    return [...new Set(colors)].slice(0, MAX_RECENTS)
  } catch {
    return []
  }
}

/** The recents with this colour moved (or added) to the front. */
export function withRecent(recents: readonly string[], color: string): string[] {
  const added = normalizeHex(color)
  if (!added) return [...recents]
  return [added, ...recents.filter((recent) => recent !== added)].slice(0, MAX_RECENTS)
}

/** Remembers a colour as the most recent, and returns the new list. */
export function rememberColor(color: string): string[] {
  const recents = withRecent(loadRecents(), color)
  try {
    localStorage.setItem(RECENTS_KEY, JSON.stringify(recents))
  } catch {
    // A full or blocked store: the colour is still applied, only not remembered.
  }
  return recents
}
