// A backend for tests: stub the methods a test uses; any other call
// rejects by name, so a missing stub is obvious. Built from the generated
// method lists, so it never needs editing when the API grows.
//
// Its event feed is driven by hand: `feed.emit('card.updated', …)` and
// `feed.reset()` reach every subscriber.
import { bind, type Backend } from './client'
import { methods, type RepoApi, type RepoEvents, type ServerApi, type ShellApi } from './contract.gen'
import type { FeedListener } from './events'

export interface Stubs {
  server?: Partial<ServerApi>
  repo?: Partial<RepoApi>
  shell?: Partial<ShellApi>
}

export interface MockFeed {
  emit<K extends keyof RepoEvents>(topic: K, payload: RepoEvents[K]): void
  reset(): void
  /** How many listeners are subscribed. */
  readonly listeners: number
}

export interface MockBackend extends Backend {
  feed: MockFeed
}

type Loose = Record<string, ((...params: unknown[]) => Promise<unknown>) | undefined>

function scope<T>(name: string, names: readonly string[], stubs: Partial<T> = {}): T {
  const unstubbed = bind<Loose>(names, (method) => Promise.reject(new Error(`mock backend: ${name}.${method} isn't stubbed`)))
  return { ...unstubbed, ...stubs } as T
}

export function mockBackend(stubs: Stubs = {}): MockBackend {
  const listeners = new Set<FeedListener>()
  const api = scope<RepoApi>('repo', methods.repo, stubs.repo)
  return {
    server: scope<ServerApi>('server', methods.server, stubs.server),
    shell: stubs.shell ? scope<ShellApi>('shell', methods.shell, stubs.shell) : null,
    repo: () => ({
      api,
      resolve: (path) => path,
      subscribe: (listener) => {
        listeners.add(listener)
        listener.onState?.('live')
        return () => listeners.delete(listener)
      },
    }),
    feed: {
      emit: (topic, payload) => listeners.forEach((listener) => listener.onEvent(topic, payload)),
      reset: () => listeners.forEach((listener) => listener.onReset()),
      get listeners() {
        return listeners.size
      },
    },
  }
}
