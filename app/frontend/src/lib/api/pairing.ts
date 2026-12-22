// What a device can ask the server before it is paired: what the server
// is, and the three ways of getting a device token.
//
//   POST /pair/request     {code, name}                   -> {id, claim}
//   POST /pair/claim       {id, claim}                    -> paired, or 202 while waiting
//   POST /auth/enrol       {bootstrap_token, device_name} -> paired
//   POST /auth/local-pair  {device_name}                  -> paired (this machine only)
//   GET  /version                                         -> ServerVersion
//
// None of these is in the generated contract (they are routes, not API
// methods), so their shapes are written here. A token only ever travels
// in a request or response body, never in an address.
import { t } from '../i18n'
import { ApiError } from './client'
import type { BuildInfo, ErrorCode } from './contract.gen'

/** The version of the API this client was built for; `/version` says the server's. */
export const PROTOCOL = 1

export interface ServerVersion extends BuildInfo {
  protocol: number
  capabilities: string[]
}

/** What a device is told when it gets in. The token is shown this once. */
export interface Paired {
  device_token: string
  device_id: string
  device_name: string
}

/** A request to pair that is waiting to be allowed; `claim` collects the token. */
export interface PairingTicket {
  id: string
  claim: string
}

export interface PairOptions {
  fetch?: typeof fetch
  timeoutMs?: number
  /** Stops waiting to be allowed. */
  signal?: AbortSignal
  /** Milliseconds to wait before asking again after the server could not be reached. */
  retryMs?: number
  /** A paired device's token, for a route that needs one. */
  token?: string
}

export interface Reply {
  status: number
  data: unknown
}

/** A string for each status a route is known to answer with. */
export type Refusals = Partial<Record<number, string>>

const DEFAULT_TIMEOUT_MS = 15_000
/** The server holds a claim for up to 25 s before saying "still waiting". */
export const CLAIM_TIMEOUT_MS = 40_000
const CLAIM_RETRY_MS = 2000
/** How many times in a row the server may be out of reach while waiting. */
const CLAIM_MAX_FAILURES = 5

const CODES: Partial<Record<number, ErrorCode>> = { 400: 'invalid', 401: 'unauthorized', 403: 'unauthorized', 404: 'not_found', 429: 'unavailable' }

export async function send(url: string, path: string, body: object | null, options: PairOptions): Promise<Reply> {
  const abort = new AbortController()
  const timer = setTimeout(() => abort.abort(), options.timeoutMs ?? DEFAULT_TIMEOUT_MS)
  const cancel = (): void => abort.abort()
  options.signal?.addEventListener('abort', cancel)
  try {
    const response = await (options.fetch ?? fetch)(url + path, {
      method: body ? 'POST' : 'GET',
      headers: { ...(body ? { 'Content-Type': 'application/json' } : {}), ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}) },
      body: body ? JSON.stringify(body) : undefined,
      cache: 'no-store',
      signal: abort.signal,
    })
    const data: unknown = await response.json().catch(() => null)
    return { status: response.status, data }
  } catch {
    throw new ApiError(t(abort.signal.aborted && !options.signal?.aborted ? 'error.timeout' : 'error.unreachable'), 'unavailable')
  } finally {
    clearTimeout(timer)
    options.signal?.removeEventListener('abort', cancel)
  }
}

export function field(data: unknown, name: string): string {
  if (typeof data !== 'object' || data === null) return ''
  const value = (data as Record<string, unknown>)[name]
  return typeof value === 'string' ? value : ''
}

/** Throws what a refusal means: the route's own sentence, else what the server said. */
export function refuse(reply: Reply, refusals: Refusals): never {
  const code = CODES[reply.status] ?? 'internal'
  const key = refusals[reply.status]
  if (key) throw new ApiError(t(key), code)
  const error = field(reply.data, 'error')
  throw new ApiError(error ? t('pair.error.said', { status: reply.status, error }) : t('pair.error.status', { status: reply.status }), code)
}

function paired(reply: Reply, refusals: Refusals): Paired {
  if (reply.status !== 200) refuse(reply, refusals)
  const device: Paired = { device_token: field(reply.data, 'device_token'), device_id: field(reply.data, 'device_id'), device_name: field(reply.data, 'device_name') }
  if (!device.device_token) throw new ApiError(t('pair.error.no_token'), 'internal')
  return device
}

/** What the server at an address is. Needs no token. */
export async function getVersion(url: string, options: PairOptions = {}): Promise<ServerVersion> {
  const reply = await send(url, '/version', null, options)
  if (reply.status !== 200 || typeof reply.data !== 'object' || reply.data === null) refuse(reply, {})
  return reply.data as ServerVersion
}

/** Gives a pairing code and a name; the device then waits to be allowed. */
export async function requestPairing(url: string, code: string, name: string, options: PairOptions = {}): Promise<PairingTicket> {
  const reply = await send(url, '/pair/request', { code, name }, options)
  if (reply.status !== 200) refuse(reply, { 403: 'pair.error.code', 429: 'pair.error.limited' })
  const ticket: PairingTicket = { id: field(reply.data, 'id'), claim: field(reply.data, 'claim') }
  if (!ticket.id || !ticket.claim) throw new ApiError(t('pair.error.no_token'), 'internal')
  return ticket
}

/** Asks once whether the device has been allowed; null means not yet. */
export async function claimPairing(url: string, ticket: PairingTicket, options: PairOptions = {}): Promise<Paired | null> {
  const reply = await send(url, '/pair/claim', ticket, { timeoutMs: CLAIM_TIMEOUT_MS, ...options })
  if (reply.status === 202) return null
  return paired(reply, { 403: 'pair.error.denied', 404: 'pair.error.expired', 429: 'pair.error.limited' })
}

/**
 * Waits until the device is allowed, turned away or out of time, asking
 * again each time the server says "not yet". Being out of reach for a
 * moment is not the end: the phone may only have changed networks.
 */
export async function awaitPairing(url: string, ticket: PairingTicket, options: PairOptions = {}): Promise<Paired> {
  return keepAsking(() => claimPairing(url, ticket, options), options)
}

/** Asks until the answer is in (null is "not yet"), as awaitPairing does. */
export async function keepAsking<T>(ask: () => Promise<T | null>, options: PairOptions): Promise<T> {
  const retryMs = options.retryMs ?? CLAIM_RETRY_MS
  for (let failures = 0; ; ) {
    if (options.signal?.aborted) throw new Error('pairing cancelled')
    const asked = Date.now()
    try {
      const answer = await ask()
      if (answer !== null) return answer
      failures = 0
      // A server that answers at once instead of holding the call must not be hammered.
      if (Date.now() - asked >= retryMs) continue
    } catch (error) {
      if (!(error instanceof ApiError) || error.code !== 'unavailable' || ++failures >= CLAIM_MAX_FAILURES) throw error
    }
    await new Promise((resolve) => setTimeout(resolve, retryMs))
  }
}

/** Pairs with the server's connection token: the first device of a headless server. */
export async function enrol(url: string, token: string, name: string, options: PairOptions = {}): Promise<Paired> {
  const reply = await send(url, '/auth/enrol', { bootstrap_token: token, device_name: name }, options)
  return paired(reply, { 401: 'pair.error.token', 429: 'pair.error.limited' })
}

/** Pairs a browser on the server's own machine, with no code and no token. */
export async function localPair(url: string, name: string, options: PairOptions = {}): Promise<Paired> {
  const reply = await send(url, '/auth/local-pair', { device_name: name }, options)
  // Turned off, the route is not there: 404, or 405 where the page is served from the same address.
  return paired(reply, { 403: 'pair.error.local', 404: 'pair.error.local_off', 405: 'pair.error.local_off', 429: 'pair.error.limited' })
}
