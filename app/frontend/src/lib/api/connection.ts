// Finding the backend. In the desktop app the window asks its shell where
// the app's own server is; in a browser the page's own server is the
// backend, with the token this device was given when it was paired.
import { bind, httpBackend, type Backend, type Call } from './client'
import { methods, type ShellApi } from './contract.gen'

export const TOKEN_KEY = 'bruv-device-token'

type Bound = Record<string, (...params: unknown[]) => Promise<unknown>>

interface WailsWindow {
  go?: { bridge?: { Shell?: Bound } }
}

/** The desktop shell Wails binds to the window, or null in a browser. */
export function desktopShell(win: WailsWindow = window as WailsWindow): ShellApi | null {
  const shell = win.go?.bridge?.Shell
  if (!shell) return null
  const call: Call = (method, params) => {
    const fn = shell[method]
    return fn ? fn(...params) : Promise.reject(new Error(`the desktop shell has no ${method}`))
  }
  return bind<ShellApi>(methods.shell, call)
}

export async function connect(): Promise<Backend> {
  const shell = desktopShell()
  if (shell) {
    const local = await shell.getLocalServer()
    return httpBackend({ url: local.url, token: local.token }, shell)
  }
  return httpBackend({ url: location.origin, token: localStorage.getItem(TOKEN_KEY) ?? '' }, null)
}
