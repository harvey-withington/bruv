// What a test calls the computers the window knows. Tests that use it
// restore the mocks after each one.
import { vi } from 'vitest'
import { thisPC } from './serverNames'
import { session } from './session.svelte'

/** The window on another server by name, or on its own (null) in the desktop app on the computer `here`. */
export function usingServer(server: string | null, here = ''): void {
  vi.spyOn(session, 'local', 'get').mockReturnValue(server === null)
  vi.spyOn(session, 'localName', 'get').mockReturnValue(here)
  vi.spyOn(session, 'localPlace', 'get').mockReturnValue(thisPC(here))
  vi.spyOn(session, 'serverLabel', 'get').mockReturnValue(server ?? here)
  vi.spyOn(session, 'serverPlace', 'get').mockReturnValue(server ?? thisPC(here))
}
