// For tests of what only the desktop app can do: a session connected to a
// backend that has a shell, so `thisComputer.available` is true. Unless
// told otherwise the server is the app's own, so `thisComputer.local` is
// true too.
import type { BuildInfo, ShellApi } from './api/contract.gen'
import { mockBackend, type MockBackend, type Stubs } from './api/mock'
import { session } from './session.svelte'

/** Starts the session as the desktop app would, with these shell calls stubbed. */
export async function desktopSession(shell: Partial<ShellApi> = {}, rest: Omit<Stubs, 'shell'> = {}, build: BuildInfo = { version: '2.0.0', desktop: true }): Promise<MockBackend> {
  const backend = mockBackend({
    ...rest,
    server: { getBuildInfo: async () => build, listRepos: async () => [], ...rest.server },
    shell: { getUIPreferences: () => Promise.reject(new Error('no preferences in this test')), ...shell },
  })
  await session.start(backend)
  return backend
}

/** The desktop app using another server: it has a shell, but the vaults' files are not on this computer. */
export const elsewhere: Omit<Stubs, 'shell'> = { local: false, serverName: 'Home', url: 'http://ripped:9870' }
