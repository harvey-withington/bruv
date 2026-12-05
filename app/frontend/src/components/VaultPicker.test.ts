import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoInfo } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import VaultPicker from './VaultPicker.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Off', path: '/vaults/off', disabled: true },
]
const NOW = '2027-01-01T00:00:00Z'

async function setup(extra: Partial<Stubs> = {}) {
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos }, repo: { getTree: async () => ({ brands: [] }) }, ...extra }))
  const onclose = vi.fn()
  render(VaultPicker, { onclose })
  return { onclose }
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})

describe('VaultPicker', () => {
  it('in a browser, lists the vaults of the server it has open, and keeps Add a server visible but off', async () => {
    await setup({ url: 'http://ripped.local:9870' })
    const server = screen.getByRole('region', { name: 'ripped.local' })
    expect(within(server).getByRole('button', { name: 'Home' })).toBeInTheDocument()
    expect(within(server).getByText('disabled')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Add a server/ })).toBeDisabled()
    expect(screen.getByText(/Only in the desktop app/)).toBeInTheDocument()
  })

  it('opens a vault and closes', async () => {
    const { onclose } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Home' }))
    expect(onclose).toHaveBeenCalled()
  })

  it('in the desktop app, lists this computer and the saved servers, the one in use with its vaults', async () => {
    const listConnections = async () => ({ active: 'c1', connections: [{ id: 'c1', name: 'RIPPED', url: 'http://100.1.2.3:9870', added_at: NOW }] })
    await setup({ shell: { listConnections }, local: false, serverName: 'RIPPED' })
    const ripped = await screen.findByRole('region', { name: 'RIPPED' })
    expect(within(ripped).getByRole('button', { name: 'Home' })).toBeInTheDocument()
    const local = screen.getByRole('region', { name: 'Local' })
    expect(local).toHaveTextContent('Use this server to see its vaults.')
    expect(within(local).getByRole('button', { name: 'Use Local' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Add a server/ })).toBeEnabled()
  })

  it('adds a vault to the server in use', async () => {
    await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Add a vault' }))
    expect(screen.getByRole('dialog', { name: 'Add a vault' })).toBeInTheDocument()
  })
})
