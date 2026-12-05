// For tests of what only the desktop app can do: a session connected to a
// backend that has a shell, so `thisComputer.available` is true.
import type { BuildInfo, ShellApi } from './api/contract.gen'
import { mockBackend, type MockBackend } from './api/mock'
import { session } from './session.svelte'

/** Starts the session as the desktop app would, with these shell calls stubbed. */
export async function desktopSession(shell: Partial<ShellApi> = {}, build: BuildInfo = { version: '2.0.0', desktop: true }): Promise<MockBackend> {
  const backend = mockBackend({
    server: { getBuildInfo: async () => build, listRepos: async () => [] },
    shell: { getUIPreferences: () => Promise.reject(new Error('no preferences in this test')), ...shell },
  })
  await session.start(backend)
  return backend
}
