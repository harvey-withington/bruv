// How the extension reaches a BRUV server: where its pairing is kept, the
// three ways it pairs, and the three kinds of request it sends (a call on
// the server, a call on a vault, a capture). What the calls are is in
// bruv.ts; nothing else in the extension builds a request.

import type { ClipperSettings } from './types'

const SETTINGS_KEY = 'bruv_settings'
const DEVICE_NAME = 'BRUV Clipper'

export async function loadSettings(): Promise<ClipperSettings | null> {
  const got = await chrome.storage.local.get(SETTINGS_KEY)
  const s = got[SETTINGS_KEY] as ClipperSettings | undefined
  return s && s.serverURL && s.deviceToken ? s : null
}

export async function saveSettings(s: ClipperSettings): Promise<void> {
  await chrome.storage.local.set({ [SETTINGS_KEY]: s })
}

export async function clearSettings(): Promise<void> {
  await chrome.storage.local.remove(SETTINGS_KEY)
}

export type EnrolResult = { serverURL: string; deviceToken: string; deviceID: string }

const cleanURL = (serverURL: string): string => serverURL.trim().replace(/\/+$/, '')

// A non-2xx answer. Carries the status so a gateway or overload answer (a
// proxy in front of a stopped server) counts as "unreachable" rather than
// as something the server decided.
export class HttpError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
    this.name = 'HttpError'
  }
}

// failure reads why a request was refused: the server's own words when it
// sent any ({error}), the status otherwise.
async function failure(res: Response, what: string): Promise<HttpError> {
  let detail = ''
  try {
    const body = (await res.json()) as { error?: string }
    if (typeof body?.error === 'string') detail = body.error
  } catch {
    /* not JSON: the status says what there is to say */
  }
  const fallback = chrome.i18n.getMessage('err_http').replace('{method}', what).replace('{status}', String(res.status))
  return new HttpError(res.status, detail || fallback)
}

// ask sends one of the calls a device makes before it has a token.
async function ask(serverURL: string, path: string, body: Record<string, string>): Promise<Response> {
  const res = await fetch(`${serverURL}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!res.ok) throw await failure(res, path)
  return res
}

async function paired(serverURL: string, res: Response): Promise<EnrolResult> {
  const device = (await res.json()) as { device_token?: string; device_id?: string }
  if (!device.device_token || !device.device_id) throw new Error(chrome.i18n.getMessage('err_malformed_enrol'))
  return { serverURL, deviceToken: device.device_token, deviceID: device.device_id }
}

async function pair(serverURL: string, path: string, body: Record<string, string>): Promise<EnrolResult> {
  return paired(serverURL, await ask(serverURL, path, body))
}

// A pairing code is ten letters and digits, with the ones that read alike
// (0/O, 1/I/L) left out. It may be typed in lower case, or in groups.
const CODE_SHAPE = /^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{10}$/
const cleanCode = (value: string): string => value.replace(/[\s-]/g, '').toUpperCase()

// isPairingCode tells a pairing code from a connection token, so one field
// can take either.
export function isPairingCode(value: string): boolean {
  return CODE_SHAPE.test(cleanCode(value))
}

const HTTP_ACCEPTED = 202
// How long somebody is given to allow this device on one already paired.
export const PAIR_WAIT_MS = 5 * 60_000
const PAIR_RETRY_MS = 2000

// enrolWithCode pairs with a code a paired device shows (BRUV's Settings,
// Devices). The server holds each claim open until somebody allows this
// device there, turns it away, or the wait runs out; "not yet" (202) is
// asked again.
export async function enrolWithCode(serverURL: string, code: string): Promise<EnrolResult> {
  const url = cleanURL(serverURL)
  if (!url) throw new Error(chrome.i18n.getMessage('options_err_url_required'))
  const ticket = (await (await ask(url, '/pair/request', { code: cleanCode(code), name: DEVICE_NAME })).json()) as { id?: string; claim?: string }
  if (!ticket.id || !ticket.claim) throw new Error(chrome.i18n.getMessage('err_malformed_enrol'))
  const deadline = Date.now() + PAIR_WAIT_MS
  while (Date.now() < deadline) {
    const asked = Date.now()
    const res = await ask(url, '/pair/claim', { id: ticket.id, claim: ticket.claim })
    if (res.status !== HTTP_ACCEPTED) return paired(url, res)
    // A server that answers at once instead of holding the call must not be hammered.
    const wait = PAIR_RETRY_MS - (Date.now() - asked)
    if (wait > 0) await new Promise((resolve) => setTimeout(resolve, wait))
  }
  throw new Error(chrome.i18n.getMessage('options_err_pair_timeout'))
}

// enrol pairs with the server's connection token: the proof of whoever can
// read the token file on the server's own disk.
export async function enrol(serverURL: string, connectionToken: string): Promise<EnrolResult> {
  const url = cleanURL(serverURL)
  const token = connectionToken.trim()
  if (!url || !token) throw new Error(chrome.i18n.getMessage('options_err_url_and_token'))
  return pair(url, '/auth/enrol', { bootstrap_token: token, device_name: DEVICE_NAME })
}

// enrolLocal pairs with a server on this machine, with no token. The
// server allows it only for a request that starts on its own machine and
// comes from a browser extension (see the server's remote/pair.go);
// Options offers it only when the address typed is a loopback one.
export async function enrolLocal(serverURL: string): Promise<EnrolResult> {
  const url = cleanURL(serverURL)
  if (!url) throw new Error(chrome.i18n.getMessage('options_err_url_required'))
  return pair(url, '/auth/local-pair', { device_name: DEVICE_NAME })
}

async function post(s: ClipperSettings, path: string, body: unknown, what: string): Promise<unknown> {
  const res = await fetch(`${s.serverURL}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${s.deviceToken}` },
    body: JSON.stringify(body),
  })
  if (!res.ok) throw await failure(res, what)
  return res.json()
}

type RPCResponse<T> = { result?: T; error?: { code: number; message: string } }

const METHOD_NOT_FOUND = -32601
let rpcID = 0

async function rpc<T>(s: ClipperSettings, path: string, method: string, params: unknown[]): Promise<T> {
  const payload = (await post(s, path, { jsonrpc: '2.0', method, params, id: ++rpcID }, method)) as RPCResponse<T>
  if (payload.error) {
    if (payload.error.code === METHOD_NOT_FOUND) {
      throw new Error(chrome.i18n.getMessage('err_server_too_old').replace('{method}', method))
    }
    throw new Error(payload.error.message)
  }
  return payload.result as T
}

function vaultPath(s: ClipperSettings, route: string): string {
  if (!s.repoID) throw new Error(chrome.i18n.getMessage('err_no_repo'))
  return `/repos/${encodeURIComponent(s.repoID)}/${route}`
}

// serverRPC calls the server itself: what is true of every vault on it.
export function serverRPC<T = unknown>(s: ClipperSettings, method: string, params: unknown[]): Promise<T> {
  return rpc<T>(s, '/server/rpc', method, params)
}

// repoRPC calls the paired vault.
export async function repoRPC<T = unknown>(s: ClipperSettings, method: string, params: unknown[]): Promise<T> {
  return rpc<T>(s, vaultPath(s, 'rpc'), method, params)
}

// postCapture sends a capture to the paired vault. It has a route of its
// own because of its size: the media travels inside the JSON, and a video
// doesn't fit in what the RPC route takes.
export async function postCapture<T>(s: ClipperSettings, body: unknown): Promise<T> {
  return (await post(s, vaultPath(s, 'capture'), body, 'capture')) as T
}

const TRANSIENT_HTTP = new Set([408, 429, 502, 503, 504])

// fetch() rejects with TypeError when the server was never reached: that
// is the "queue it and try again" signal, as opposed to an answer the
// server gave, which trying again alone won't change.
export function isNetworkError(err: unknown): boolean {
  return err instanceof TypeError || (err instanceof HttpError && TRANSIENT_HTTP.has(err.status))
}

// errorText is what the user reads for a failure (the queue's list,
// toasts): localized when the server couldn't be reached, the server's
// own message otherwise.
export function errorText(err: unknown): string {
  if (isNetworkError(err)) return chrome.i18n.getMessage('err_unreachable')
  return err instanceof Error ? err.message : String(err)
}
