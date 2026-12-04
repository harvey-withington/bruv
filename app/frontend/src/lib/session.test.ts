import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import type { RepoInfo } from './api/contract.gen'
import { LAST_REPO_KEY, session } from './session.svelte'

const build = { version: '2.0.0', desktop: false }
const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
  { id: 'r3', name: 'Off', path: '/vaults/off', disabled: true },
]
const tree = { brands: [] }

function backend(list = repos) {
  return mockBackend({
    server: { getBuildInfo: async () => build, listRepos: async () => list, createRepo: vi.fn(async (draft) => ({ id: 'r9', name: draft.name, path: draft.path })) },
    repo: { getTree: async () => tree },
  })
}

describe('session', () => {
  beforeEach(() => {
    session.close()
    localStorage.clear()
  })

  it('opens the first vault, then the one used last', async () => {
    await session.start(backend())
    expect(session.vault?.repoId).toBe('r1')
    expect(session.repo?.name).toBe('Home')

    session.open('r2')
    expect(localStorage.getItem(LAST_REPO_KEY)).toBe('r2')
    await session.start(backend())
    expect(session.vault?.repoId).toBe('r2')
  })

  it('never opens a vault that is turned off', async () => {
    localStorage.setItem(LAST_REPO_KEY, 'r3')
    await session.start(backend())
    expect(session.vault?.repoId).toBe('r1')
  })

  it('has no vault open when there are none', async () => {
    await session.start(backend([]))
    expect(session.vault).toBeNull()
    expect(session.build).toEqual(build)
  })

  it('adds a vault and opens it', async () => {
    await session.start(backend([]))
    const made = await session.createRepo({ name: 'New', path: '/vaults/new' })
    expect(made.id).toBe('r9')
    expect(session.repos).toHaveLength(1)
    expect(session.vault?.repoId).toBe('r9')
  })

  it('closes the open vault when another opens', async () => {
    const b = backend()
    await session.start(b)
    session.open('r2')
    expect(b.feed.listeners).toBe(1)
  })
})
