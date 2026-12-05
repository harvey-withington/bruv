import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import VaultWelcome from './VaultWelcome.svelte'

const NOW = '2027-01-01T00:00:00Z'

async function setup(extra: Partial<Stubs> = {}) {
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => [] }, ...extra }))
  render(VaultWelcome)
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})

describe('VaultWelcome', () => {
  it('offers to add a vault, and opens straight onto adding one', async () => {
    await setup({ shell: { listConnections: async () => ({ active: '', connections: [] }) } })
    await userEvent.click(screen.getByRole('button', { name: 'Add a vault…' }))
    expect(screen.getByRole('dialog', { name: 'Add a vault' })).toBeInTheDocument()
  })

  it('in the desktop app, offers to connect to a server, and opens straight onto adding one', async () => {
    await setup({ shell: { listConnections: async () => ({ active: '', connections: [{ id: 'c1', name: 'RIPPED', url: 'http://100.1.2.3:9870', added_at: NOW }] }) } })
    await userEvent.click(screen.getByRole('button', { name: 'Connect to a server…' }))
    expect(screen.getByRole('dialog', { name: 'Add a server' })).toBeInTheDocument()
  })

  it('in a browser, keeps Connect to a server visible but off, saying why', async () => {
    await setup({ url: 'http://ripped.local:9870' })
    expect(screen.getByRole('button', { name: 'Connect to a server…' })).toBeDisabled()
    expect(screen.getByText(/Only in the desktop app/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add a vault…' })).toBeEnabled()
  })
})
