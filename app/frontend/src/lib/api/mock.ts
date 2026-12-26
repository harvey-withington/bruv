// A backend for tests: stub the methods a test uses; any other call
// rejects by name, so a missing stub is obvious. Built from the generated
// method lists, so it never needs editing when the API grows.
//
// Its event feeds are driven by hand: `feed.emit('card.updated', …)` and
// `feed.reset()` reach every subscriber of the vault's feed, and
// `serverFeed` does the same for the server's own.
import { bind, type Backend } from './client'
import { methods, type RepoApi, type RepoEvents, type ServerApi, type ServerEvents, type ShellApi } from './contract.gen'
import type { FeedListener, FeedState, Subscribe } from './events'
import { PROTOCOL, type ServerVersion } from './pairing'

export interface Stubs {
  server?: Partial<ServerApi>
  repo?: Partial<RepoApi>
  shell?: Partial<ShellApi>
  /** What `/version` says; the client's own protocol unless given. */
  version?: () => Promise<ServerVersion>
  /** Where the server is said to be. */
  url?: string
  /** Whether the server is the desktop app's own; true with a shell unless said otherwise. */
  local?: boolean
  /** What the saved server in use is called. */
  serverName?: string
  /** Which saved server it is. */
  connectionId?: string
  /** What the desktop app's own server is called. */
  localName?: string
}

export interface MockFeed<E = RepoEvents> {
  emit<K extends keyof E>(topic: K, payload: E[K]): void
  reset(): void
  /** Tells every listener the feed is in this state. */
  state(state: FeedState): void
  /** How many listeners are subscribed. */
  readonly listeners: number
}

export interface MockBackend extends Backend {
  feed: MockFeed
  serverFeed: MockFeed<ServerEvents>
  /** How many times `reconnect` was asked for. */
  readonly reconnects: number
}

type Loose = Record<string, ((...params: unknown[]) => Promise<unknown>) | undefined>

function scope<T>(name: string, names: readonly string[], stubs: Partial<T> = {}): T {
  const unstubbed = bind<Loose>(names, (method) => Promise.reject(new Error(`mock backend: ${name}.${method} isn't stubbed`)))
  return { ...unstubbed, ...stubs } as T
}

/** A feed that is live as soon as it is subscribed to, and says only what it is told to. */
function mockFeed<E>(): { subscribe: Subscribe<E>; feed: MockFeed<E> } {
  const listeners = new Set<FeedListener<E>>()
  return {
    subscribe: (listener) => {
      listeners.add(listener)
      listener.onState?.('live')
      return () => listeners.delete(listener)
    },
    feed: {
      emit: (topic, payload) => listeners.forEach((listener) => listener.onEvent(topic, payload)),
      reset: () => listeners.forEach((listener) => listener.onReset()),
      state: (state) => listeners.forEach((listener) => listener.onState?.(state)),
      get listeners() {
        return listeners.size
      },
    },
  }
}

export function mockBackend(stubs: Stubs = {}): MockBackend {
  const repo = mockFeed<RepoEvents>()
  const server = mockFeed<ServerEvents>()
  const api = scope<RepoApi>('repo', methods.repo, stubs.repo)
  let reconnects = 0
  return {
    server: scope<ServerApi>('server', methods.server, stubs.server),
    shell: stubs.shell ? scope<ShellApi>('shell', methods.shell, stubs.shell) : null,
    repo: () => ({ api, resolve: (path) => path, subscribe: repo.subscribe }),
    subscribe: server.subscribe,
    version: stubs.version ?? (async () => ({ version: 'test', desktop: false, protocol: PROTOCOL, capabilities: [] })),
    reconnect: () => void reconnects++,
    url: stubs.url ?? 'http://bruv.test',
    token: 'test-token',
    local: stubs.local ?? stubs.shell != null,
    serverName: stubs.serverName ?? '',
    connectionId: stubs.connectionId ?? '',
    localName: stubs.localName ?? '',
    feed: repo.feed,
    serverFeed: server.feed,
    get reconnects() {
      return reconnects
    },
  }
}
