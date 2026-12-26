// Finding the backend. In the desktop app the window asks its shell which
// server is in use: the app's own, or another it has been paired with. In
// a browser the page's own server is the backend, with the token this
// device was given when it was paired.
//
// The token is kept in localStorage: a phone's installed app must still
// be paired the next time it is opened, which rules out sessionStorage
// and memory, and the server reads a token only from the Authorization
// header, which rules out a cookie (and the forged requests a cookie
// invites). It is never put in an address.
import { bind, httpBackend, type Backend, type Call } from './client'
import { methods, type ShellApi } from './contract.gen'
import type { Paired } from './pairing'

export const TOKEN_KEY = 'bruv-device-token'

// Where BRUV 1.0's page kept a browser's pairing. A 2.0 server given 1.0's
// devices still knows that token, so a browser paired with 1.0 stays paired.
export const V1_TOKEN_KEY = 'bruv:device_token'
export const V1_SERVER_KEY = 'bruv:server_url'

function sameOrigin(url: string | null): boolean {
  try {
    return url !== null && new URL(url).origin === location.origin
  } catch {
    return false
  }
}

/**
 * This browser's token: its own, or one BRUV 1.0 gave it for this same
 * server, which is moved under 2.0's name the first time it is read.
 */
export function savedToken(): string {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) return token
  const v1 = localStorage.getItem(V1_TOKEN_KEY)
  if (!v1 || !sameOrigin(localStorage.getItem(V1_SERVER_KEY))) return ''
  localStorage.setItem(TOKEN_KEY, v1)
  localStorage.removeItem(V1_TOKEN_KEY)
  localStorage.removeItem(V1_SERVER_KEY)
  return v1
}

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

/** Keeps the token a browser was given when it was paired. */
export function saveDevice(device: Paired): void {
  localStorage.setItem(TOKEN_KEY, device.device_token)
}

/** Forgets this browser's token: it is no longer a paired device. */
export function forgetDevice(): void {
  localStorage.removeItem(TOKEN_KEY)
}

/** Whether an address names the machine the page itself is on. */
export function isLoopback(url: string): boolean {
  let host: string
  try {
    host = new URL(url).hostname
  } catch {
    return false
  }
  return host === 'localhost' || host === '[::1]' || /^127(\.\d{1,3}){3}$/.test(host)
}

let current: Backend | null = null
let listening = false

/** Coming back online is the moment to reconnect, not the end of a wait. */
function reconnectWhenOnline(backend: Backend): void {
  current = backend
  if (listening) return
  listening = true
  window.addEventListener('online', () => current?.reconnect())
}

/**
 * The backend for this window, or null in a browser that has not been
 * paired. `onUnauthorized` is called when the server stops knowing this
 * device's token: a browser's, or the desktop app's with another server.
 * The desktop window's token with its own server is the app's business.
 */
export async function connect(onUnauthorized?: () => void, shell: ShellApi | null = desktopShell()): Promise<Backend | null> {
  let backend: Backend
  if (shell) {
    const active = await shell.getActiveServer()
    backend = httpBackend({ url: active.url, token: active.token, local: active.local, name: active.name, connectionId: active.connection_id, localName: active.local_name, onUnauthorized: active.local ? undefined : onUnauthorized }, shell)
  } else {
    const token = savedToken()
    if (!token) return null
    backend = httpBackend({ url: location.origin, token, onUnauthorized }, null)
  }
  reconnectWhenOnline(backend)
  return backend
}
