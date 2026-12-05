// For tests of offline cards in the app: the app's own engine attached to
// a vault that keeps revisions, with one card in it.
import { bind } from './api/client'
import { methods, type RepoApi } from './api/contract.gen'
import { mockBackend, type MockBackend, type Stubs } from './api/mock'
import { offline, offlineView, withOffline } from './offline.svelte'
import { card, FakeServer } from './offline/fixtures'

let vaults = 0

/** A backend whose vault is a fake server's, at an address of its own so tests never share what a device keeps. */
export function fakeVault(server: FakeServer, stubs: Stubs = {}): MockBackend {
  return mockBackend({ url: `http://vault-${++vaults}.test`, ...stubs, repo: bind<RepoApi>(methods.repo, server.send) })
}

/** The app's engine attached to a fake vault holding the card `c1`, "Post". */
export function offlineVault(stubs: Stubs = {}) {
  const server = new FakeServer()
  server.add(card({ description: 'intro' }))
  const backend = fakeVault(server, stubs)
  offline.detach()
  offlineView.close()
  const repo = withOffline(backend, 'r1')
  return { server, backend, repo, api: repo.api }
}

/** The same, with the card kept on this device. */
export async function keptVault(stubs: Stubs = {}) {
  const made = offlineVault(stubs)
  await offline.mark('c1')
  return made
}

/** The server goes out of reach and the device works from what it keeps. */
export function goOffline(server: FakeServer): void {
  server.down = true
  offline.setWorking(true)
}
