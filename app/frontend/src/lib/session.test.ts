import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import type { RepoInfo } from './api/contract.gen'
import { notifications } from './notifications.svelte'
import { LAST_REPO_KEY, session } from './session.svelte'
import { toasts } from './toast.svelte'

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

  it('turns a vault off and on, moving off it when it is the one open', async () => {
    const updateRepo = vi.fn(async (id: string, edit: { disabled?: boolean | null }) => ({ ...repos.find((repo) => repo.id === id)!, disabled: edit.disabled ?? false }))
    await session.start(mockBackend({ server: { getBuildInfo: async () => build, listRepos: async () => repos, updateRepo }, repo: { getTree: async () => tree } }))
    await session.setRepoDisabled('r1', true)
    expect(updateRepo).toHaveBeenCalledWith('r1', { disabled: true })
    expect(session.vault?.repoId).toBe('r2')
    await session.setRepoDisabled('r1', false)
    expect(session.repos.find((repo) => repo.id === 'r1')?.disabled).toBe(false)
    expect(session.vault?.repoId).toBe('r2')
  })

  it('removes a vault from the list, and has none open once the last that is on goes', async () => {
    const deleteRepo = vi.fn(async () => {})
    await session.start(mockBackend({ server: { getBuildInfo: async () => build, listRepos: async () => repos.slice(0, 1), deleteRepo }, repo: { getTree: async () => tree } }))
    await session.removeRepo('r1')
    expect(deleteRepo).toHaveBeenCalledWith('r1')
    expect(session.repos).toEqual([])
    expect(session.vault).toBeNull()
    expect(localStorage.getItem(LAST_REPO_KEY)).toBeNull()
  })

  it('closes the open vault when another opens', async () => {
    const b = backend()
    await session.start(b)
    session.open('r2')
    expect(b.feed.listeners).toBe(1)
  })

  it("attaches to the server's own feed, and lets go of it when closed", async () => {
    const b = backend()
    await session.start(b)
    expect(b.serverFeed.listeners).toBe(1)
    session.close()
    expect(b.serverFeed.listeners).toBe(0)
  })

  it('signs out: forgets the token, closes everything, and says the browser is unpaired', async () => {
    localStorage.setItem('bruv-device-token', 'tok')
    const b = backend()
    await session.start(b)
    session.signOut()
    expect(localStorage.getItem('bruv-device-token')).toBeNull()
    expect(session.unpaired).toBe(true)
    expect(session.vault).toBeNull()
    expect(b.serverFeed.listeners).toBe(0)

    await session.start(backend())
    expect(session.unpaired).toBe(false)
  })

  it("reads the server's notifications, announces a new one, and tells who asked when settings change", async () => {
    const note = { id: 'n1', title: 'Due in 1 hour: Buy eggs', body: '', source: 'due_date', created_at: '2027-01-01T00:00:00Z', read: false }
    const b = mockBackend({ server: { getBuildInfo: async () => build, listRepos: async () => repos, listNotifications: async () => [] }, repo: { getTree: async () => tree } })
    await session.start(b)
    expect(session.server).toBe(b.server)
    expect(session.shell).toBeNull()
    await vi.waitFor(() => expect(notifications.state).toBe('ready'))
    b.serverFeed.emit('notification.created', { notification: note, unread: 1 })
    expect(notifications.unread).toBe(1)
    expect(toasts.items.at(-1)?.message).toBe('Due in 1 hour: Buy eggs')

    const changed = vi.fn()
    const stop = session.onSettingsChanged(changed)
    b.serverFeed.emit('settings.changed', { kind: 'profile' })
    expect(changed).toHaveBeenCalledWith('profile')
    stop()
    b.serverFeed.emit('settings.changed', { kind: 'preferences' })
    expect(changed).toHaveBeenCalledTimes(1)
  })

  it('reads the notifications and every group of settings again when some of the feed was missed', async () => {
    const listNotifications = vi.fn(async () => [])
    const b = mockBackend({ server: { getBuildInfo: async () => build, listRepos: async () => repos, listNotifications }, repo: { getTree: async () => tree } })
    await session.start(b)
    await vi.waitFor(() => expect(notifications.state).toBe('ready'))
    const changed = vi.fn()
    const stop = session.onSettingsChanged(changed)
    b.serverFeed.reset()
    expect(changed.mock.calls.map(([kind]) => kind).sort()).toEqual(['llm_accounts', 'llm_config', 'llm_routing', 'notify_config', 'preferences', 'profile'])
    await vi.waitFor(() => expect(listNotifications).toHaveBeenCalledTimes(2))
    stop()
  })
})
