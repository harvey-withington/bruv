// The typed client: each scope's interface from the generated contract,
// built from its list of method names, so a method added in Go is callable
// here after `npm run generate` with nothing written by hand.
import { t } from '../i18n'
import { methods, type ErrorCode, type RepoApi, type ServerApi, type ServerEvents, type ShellApi } from './contract.gen'
import { eventFeed, repoFeedPath, SERVER_FEED_PATH, type FeedOptions, type Subscribe } from './events'
import { getVersion, type ServerVersion } from './pairing'

/** A failed call. `code` is the kind of failure; `message` is for the user. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: ErrorCode,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/** One vault: its API and its feed of what changes. */
export interface RepoBackend {
  api: RepoApi
  subscribe: Subscribe
  /** Makes an address the server gave, relative to itself, into one the browser can open. */
  resolve: (path: string) => string
}

/** Everything the UI can ask for. `shell` is null outside the desktop app. */
export interface Backend {
  server: ServerApi
  shell: ShellApi | null
  repo(id: string): RepoBackend
  /** The server's own feed: its devices, and who is waiting to be paired. */
  subscribe: Subscribe<ServerEvents>
  /** What the server says it is; compare its `protocol` with PROTOCOL. */
  version(): Promise<ServerVersion>
  /** Reconnects every feed that is waiting to, now. */
  reconnect(): void
  /** Where the server is. */
  url: string
  /** This device's token with the server, for what it serves beside the API (its UNCLI). */
  token: string
  /** True when the server is the desktop app's own: its vaults are on this computer. */
  local: boolean
  /** What the saved server in use is called; '' for the app's own server and in a browser. */
  serverName: string
  /** Which of the desktop app's saved servers it is; '' for the app's own and in a browser. */
  connectionId: string
  /** What the desktop app's own server is called, whichever is in use; '' in a browser. */
  localName: string
}

/** Sends one call by its wire name and resolves with its result. */
export type Call = (method: string, params: unknown[]) => Promise<unknown>

/** Builds a scope's interface: getCard(id) sends 'GetCard' with [id]. */
export function bind<T>(names: readonly string[], call: Call): T {
  const api: Record<string, (...params: unknown[]) => Promise<unknown>> = {}
  for (const name of names) {
    api[name.charAt(0).toLowerCase() + name.slice(1)] = (...params) => call(name, params)
  }
  return api as T
}

export interface Connection {
  url: string
  token: string
  /** Called when the server no longer knows the token: the device was unpaired. */
  onUnauthorized?: () => void
  /** The server is the desktop app's own. */
  local?: boolean
  /** What the saved server is called. */
  name?: string
  connectionId?: string
  localName?: string
}

export interface RpcOptions {
  fetch?: typeof fetch
  timeoutMs?: number
}

interface RpcReply {
  result?: unknown
  error?: { code?: number; message: string; data?: { code: ErrorCode } }
}

// JSON-RPC's "method not found": a server older than this page, which may not say so itself.
const METHOD_NOT_FOUND = -32601

const DEFAULT_TIMEOUT_MS = 30_000
let nextId = 1

/** JSON-RPC over HTTP to one of the server's endpoints, such as /server/rpc. */
export function rpc(connection: Connection, path: string, options: RpcOptions = {}): Call {
  const send = options.fetch ?? fetch
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  return async (method, params) => {
    const abort = new AbortController()
    const timer = setTimeout(() => abort.abort(), timeoutMs)
    let response: Response
    try {
      response = await send(connection.url + path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${connection.token}` },
        body: JSON.stringify({ jsonrpc: '2.0', id: nextId++, method, params }),
        signal: abort.signal,
      })
    } catch {
      throw new ApiError(t(abort.signal.aborted ? 'error.timeout' : 'error.unreachable'), 'unavailable')
    } finally {
      clearTimeout(timer)
    }
    if (response.status === 401) {
      connection.onUnauthorized?.()
      throw new ApiError(t('error.unauthorized'), 'unauthorized')
    }
    let reply: RpcReply
    try {
      reply = (await response.json()) as RpcReply
    } catch {
      throw new ApiError(t('error.unreachable'), 'unavailable')
    }
    if (reply.error) {
      const fallback = reply.error.code === METHOD_NOT_FOUND ? 'unsupported' : 'internal'
      throw new ApiError(reply.error.message, reply.error.data?.code ?? fallback)
    }
    return reply.result
  }
}

/** The backend at a connection, with the desktop shell if there is one. */
export function httpBackend(connection: Connection, shell: ShellApi | null, options: RpcOptions = {}): Backend {
  const wake = new EventTarget()
  const feed: FeedOptions = { fetch: options.fetch, wake }
  return {
    server: bind<ServerApi>(methods.server, rpc(connection, '/server/rpc', options)),
    shell,
    repo: (id) => ({
      api: bind<RepoApi>(methods.repo, rpc(connection, `/repos/${encodeURIComponent(id)}/rpc`, options)),
      subscribe: eventFeed(connection, repoFeedPath(id), feed),
      resolve: (path) => new URL(path, connection.url).href,
    }),
    subscribe: eventFeed<ServerEvents>(connection, SERVER_FEED_PATH, feed),
    version: () => getVersion(connection.url, { fetch: options.fetch }),
    reconnect: () => void wake.dispatchEvent(new Event('wake')),
    url: connection.url,
    token: connection.token,
    local: connection.local ?? false,
    serverName: connection.name ?? '',
    connectionId: connection.connectionId ?? '',
    localName: connection.localName ?? '',
  }
}
