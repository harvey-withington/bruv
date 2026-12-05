import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoInfo } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { appScreens } from '../lib/appScreens.svelte'
import { session } from '../lib/session.svelte'
import VaultChip from './VaultChip.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
  { id: 'r3', name: 'Off', path: '/vaults/off', disabled: true },
]

async function start(list = repos, options: { serverName?: string; local?: boolean } = {}) {
  const createRepo = vi.fn(async (draft: { name: string; path: string }) => ({ id: 'r9', name: draft.name, path: draft.path }))
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => list, createRepo },
      repo: { getTree: async () => ({ brands: [] }) },
      url: 'http://ripped.local:9870',
      ...options,
    }),
  )
  render(VaultChip)
  return { createRepo }
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})
afterEach(() => appScreens.closeAll())

describe('VaultChip', () => {
  it('names the server and the open vault, and opens the servers', async () => {
    await start(repos, { serverName: 'RIPPED' })
    const chip = screen.getByRole('button', { name: 'Connection: RIPPED' })
    expect(chip).toHaveTextContent('RIPPED/Home')
    await userEvent.click(chip)
    expect(appScreens.settingsTab).toBe('servers')
  })

  it("calls the app's own server Local", async () => {
    await start(repos, { local: true })
    expect(screen.getByRole('button', { name: 'Connection: Local' })).toHaveTextContent('Local/Home')
  })

  it('switches to another vault that is on', async () => {
    await start()
    await userEvent.click(screen.getByRole('button', { name: 'Switch vault' }))
    expect(screen.getAllByRole('menuitemradio').map((item) => item.textContent?.trim())).toEqual(['Home', 'Work'])
    expect(screen.getByRole('menuitemradio', { name: 'Home' })).toHaveAttribute('aria-checked', 'true')
    await userEvent.click(screen.getByRole('menuitemradio', { name: 'Work' }))
    expect(session.vault?.repoId).toBe('r2')
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('adds a vault from its dialog and opens it, with none yet', async () => {
    const { createRepo } = await start([])
    await userEvent.click(screen.getByRole('button', { name: 'Switch vault' }))
    expect(screen.getByText('No vaults yet')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Add a vault' }))
    await userEvent.type(screen.getByLabelText('Folder'), '/vaults/new')
    await userEvent.type(screen.getByLabelText('Name'), 'New')
    await userEvent.click(screen.getByRole('button', { name: 'Add vault' }))
    expect(createRepo).toHaveBeenCalledWith({ path: '/vaults/new', name: 'New' })
    expect(session.vault?.repoId).toBe('r9')
  })
})
