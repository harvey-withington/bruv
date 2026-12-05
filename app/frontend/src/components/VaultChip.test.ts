import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { RepoInfo } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import VaultChip from './VaultChip.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
  { id: 'r3', name: 'Off', path: '/vaults/off', disabled: true },
]

async function start(list = repos, options: { serverName?: string; local?: boolean } = {}) {
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => list },
      repo: { getTree: async () => ({ brands: [] }) },
      url: 'http://ripped.local:9870',
      ...options,
    }),
  )
  render(VaultChip)
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})

describe('VaultChip', () => {
  it('names the server and the open vault, and opens the picker from the chip and the back button', async () => {
    await start(repos, { serverName: 'RIPPED' })
    const chip = screen.getByRole('button', { name: 'Connection: RIPPED' })
    expect(chip).toHaveTextContent('RIPPED/Home')
    await userEvent.click(chip)
    expect(screen.getByRole('dialog', { name: 'Connections & Vaults' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Back to the connection & vault picker' }))
    expect(screen.getByRole('dialog', { name: 'Connections & Vaults' })).toBeInTheDocument()
  })

  it("calls the app's own server Local", async () => {
    await start(repos, { local: true })
    expect(screen.getByRole('button', { name: 'Connection: Local' })).toHaveTextContent('Local/Home')
  })
})
