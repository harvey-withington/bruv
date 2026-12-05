import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConnectionInfo, ShellApi } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { confirmState } from '../lib/confirm.svelte'
import { session } from '../lib/session.svelte'
import { desktopSession } from '../lib/thisComputer.fixtures'
import { toasts } from '../lib/toast.svelte'
import ServersPanel from './ServersPanel.svelte'

const NOW = '2027-01-01T00:00:00Z'
const home: ConnectionInfo = { id: 'c1', name: 'Home', url: 'http://ripped:9870', added_at: NOW }
const work: ConnectionInfo = { id: 'c2', name: 'Work', url: 'https://bruv.example', added_at: NOW }

async function start(shell: Partial<ShellApi> = {}, active = '') {
  await desktopSession({ listConnections: async () => ({ active, connections: [home, work] }), ...shell })
  const restart = vi.fn(async () => {})
  session.restart = restart
  render(ServersPanel)
  await screen.findByText('Home')
  return { restart }
}

const row = (name: string) => screen.getByText(name).closest('li') as HTMLElement

beforeEach(() => {
  session.close()
  toasts.items = []
  confirmState.answer(false)
})

describe('ServersPanel', () => {
  it("lists this computer's own server first, then the saved ones, and marks the one in use", async () => {
    await start()
    const rows = screen.getAllByRole('listitem')
    expect(rows.map((item) => item.querySelector('strong')?.textContent)).toEqual(['This computer', 'Home', 'Work'])
    expect(within(row('This computer')).getByText('In use')).toBeInTheDocument()
    expect(row('Home')).toHaveTextContent('http://ripped:9870')
    expect(within(row('Home')).getByRole('button', { name: 'Use Home' })).toBeEnabled()
  })

  it('switches to a saved server and connects the window to it', async () => {
    const updateActiveConnection = vi.fn(async () => ({ url: home.url, token: 't', local: false, connection_id: 'c1', name: 'Home' }))
    const { restart } = await start({ updateActiveConnection })
    await userEvent.click(screen.getByRole('button', { name: 'Use Home' }))
    expect(updateActiveConnection).toHaveBeenCalledExactlyOnceWith('c1')
    await waitFor(() => expect(restart).toHaveBeenCalledTimes(1))
    expect(within(row('Home')).getByText('In use')).toBeInTheDocument()
    expect(within(row('This computer')).getByRole('button', { name: 'Use This computer' })).toBeInTheDocument()
  })

  it("goes back to this computer's own server", async () => {
    const updateActiveConnection = vi.fn(async () => ({ url: 'http://127.0.0.1:9870', token: 't', local: true, connection_id: '', name: '' }))
    await start({ updateActiveConnection }, 'c1')
    await userEvent.click(screen.getByRole('button', { name: 'Use This computer' }))
    expect(updateActiveConnection).toHaveBeenCalledExactlyOnceWith('')
  })

  it('renames a server in place', async () => {
    const updateConnection = vi.fn(async () => ({ ...home, name: 'Ripped' }))
    await start({ updateConnection })
    await userEvent.click(screen.getByRole('button', { name: 'Rename Home' }))
    const field = screen.getByRole('textbox', { name: "Server's name" })
    await userEvent.clear(field)
    await userEvent.type(field, 'Ripped{Enter}')
    expect(updateConnection).toHaveBeenCalledExactlyOnceWith('c1', { name: 'Ripped' })
    expect(await screen.findByText('Ripped')).toBeInTheDocument()
  })

  it('forgets a server only once that is confirmed', async () => {
    const deleteConnection = vi.fn(async () => {})
    await start({ deleteConnection })
    await userEvent.click(screen.getByRole('button', { name: 'Forget Work' }))
    await waitFor(() => expect(confirmState.pending?.title).toBe('Forget Work?'))
    confirmState.answer(false)
    await waitFor(() => expect(confirmState.pending).toBeNull())
    expect(deleteConnection).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Forget Work' }))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByText('Work')).toBeNull())
    expect(deleteConnection).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('says so when no other server is saved', async () => {
    await desktopSession({ listConnections: async () => ({ active: '', connections: [] }) })
    render(ServersPanel)
    expect(await screen.findByText('No other servers yet. Add one to use its vaults from this app.')).toBeInTheDocument()
    expect(screen.getByText('This computer')).toBeInTheDocument()
  })

  it('opens the dialog that adds a server', async () => {
    await start()
    await userEvent.click(screen.getByRole('button', { name: 'Add a server' }))
    expect(screen.getByRole('dialog', { name: 'Add a server' })).toBeInTheDocument()
  })

  it('says why the list could not be loaded, and tries again', async () => {
    const listConnections = vi.fn<ShellApi['listConnections']>(() => Promise.reject(new Error('the file is broken')))
    await desktopSession({ listConnections })
    render(ServersPanel)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the servers: the file is broken")
    listConnections.mockResolvedValue({ active: '', connections: [home] })
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Home')).toBeInTheDocument()
  })

  it('in a browser keeps Add visible, off, and says which server the browser uses', async () => {
    await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [] }, url: 'https://bruv.example' }))
    render(ServersPanel)
    expect(screen.getByRole('button', { name: 'Add a server' })).toBeDisabled()
    expect(screen.getByText(/^Only in the desktop app.*https:\/\/bruv\.example$/)).toBeInTheDocument()
    expect(screen.queryByRole('list')).toBeNull()
  })
})
