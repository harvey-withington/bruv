// A backend for tests: stub the methods a test uses; any other call
// rejects by name, so a missing stub is obvious. Built from the generated
// method lists, so it never needs editing when the API grows.
import { bind, type Backend } from './client'
import { methods, type ServerApi, type ShellApi } from './contract.gen'

export interface Stubs {
  server?: Partial<ServerApi>
  shell?: Partial<ShellApi>
}

type Loose = Record<string, ((...params: unknown[]) => Promise<unknown>) | undefined>

function scope<T>(name: string, names: readonly string[], stubs: Partial<T> = {}): T {
  const unstubbed = bind<Loose>(names, (method) => Promise.reject(new Error(`mock backend: ${name}.${method} isn't stubbed`)))
  return { ...unstubbed, ...stubs } as T
}

export function mockBackend(stubs: Stubs = {}): Backend {
  return {
    server: scope<ServerApi>('server', methods.server, stubs.server),
    shell: stubs.shell ? scope<ShellApi>('shell', methods.shell, stubs.shell) : null,
  }
}
