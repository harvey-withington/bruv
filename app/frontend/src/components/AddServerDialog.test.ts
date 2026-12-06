import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConnectionInfo, ShellApi } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { PROTOCOL } from '../lib/api/pairing'
import { ServerList } from '../lib/servers.svelte'
import { toasts } from '../lib/toast.svelte'
import AddServerDialog from './AddServerDialog.svelte'

const saved: ConnectionInfo = { id: 'c1', name: 'ripped', url: 'http://ripped:9870', added_at: '2027-01-01T00:00:00Z' }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

/** The pairing routes of the server being added, answered in order. */
function serve(answers: Record<string, (() => Response)[]>) {
  const calls: { url: string; body: unknown }[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: RequestInfo | URL, init?: RequestInit) => {
      calls.push({ url: String(url), body: init?.body ? (JSON.parse(String(init.body)) as unknown) : null })
      const next = answers[new URL(String(url)).pathname]?.shift()
      return next ? next() : json({ error: 'unexpected' }, 500)
    }),
  )
  return calls
}

function setup(shell: Partial<ShellApi> = {}, version: () => Promise<{ protocol: number; version: string }> = async () => ({ protocol: PROTOCOL, version: '2.0.0' })) {
  const createConnection = vi.fn(async () => saved)
  const full = mockBackend({ shell: { createConnection, ...shell } }).shell
  const getVersion = vi.fn(async () => ({ desktop: false, capabilities: [], ...(await version()) }))
  const servers = new ServerList(full, async () => {}, { getVersion })
  const onadded = vi.fn()
  const onclose = vi.fn()
  render(AddServerDialog, { servers, onadded, onclose })
  return { createConnection, getVersion, onadded, onclose }
}

beforeEach(() => {
  toasts.items = []
})
afterEach(() => vi.unstubAllGlobals())

describe('AddServerDialog', () => {
  it("asks for the server's address first, and cannot go on without one", async () => {
    const { getVersion } = setup()
    expect(screen.getByRole('dialog', { name: 'Add a server' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    await userEvent.type(screen.getByLabelText("Server's address"), 'not an address')
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    expect(getVersion).not.toHaveBeenCalled()
  })

  it('says why the server could not be reached, and keeps the address', async () => {
    setup({}, () => Promise.reject(new Error("BRUV isn't answering.")))
    await userEvent.type(screen.getByLabelText("Server's address"), 'ripped:9870{Enter}')
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't reach a BRUV Server there: BRUV isn't answering.")
    expect(screen.getByLabelText("Server's address")).toHaveValue('ripped:9870')
  })

  it('refuses a server that speaks another version of the API', async () => {
    setup({}, async () => ({ protocol: PROTOCOL + 1, version: '3.0.0' }))
    await userEvent.type(screen.getByLabelText("Server's address"), 'ripped:9870{Enter}')
    expect(await screen.findByRole('alert')).toHaveTextContent(/it is BRUV 3\.0\.0/)
  })

  it('pairs with the server and saves it with the token it gave', async () => {
    const calls = serve({ '/auth/enrol': [() => json({ device_token: 'tok-9', device_id: 'd9', device_name: 'Desktop' })] })
    const { createConnection, getVersion, onadded, onclose } = setup()
    await userEvent.type(screen.getByLabelText("Server's address"), ' ripped:9870/ ')
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect(getVersion).toHaveBeenCalledExactlyOnceWith('http://ripped:9870')
    expect(await screen.findByText(/BRUV Server at http:\/\/ripped:9870 answered/)).toBeInTheDocument()
    expect(screen.getByLabelText('Pairing code')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Other ways to connect…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    await userEvent.type(screen.getByLabelText('Connection token'), 'secret{Enter}')
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
    expect(calls[0]?.url).toBe('http://ripped:9870/auth/enrol')
    expect(createConnection).toHaveBeenCalledExactlyOnceWith({ name: '', url: 'http://ripped:9870', device_token: 'tok-9' })
    expect(onadded).toHaveBeenCalledExactlyOnceWith(saved)
  })

  it('goes back to the address from the pairing form', async () => {
    setup()
    await userEvent.type(screen.getByLabelText("Server's address"), 'ripped:9870{Enter}')
    await userEvent.click(await screen.findByRole('button', { name: 'Back' }))
    expect(screen.getByLabelText("Server's address")).toHaveValue('ripped:9870')
  })

  it('stays open when the server it paired with could not be saved, and says why', async () => {
    serve({ '/auth/enrol': [() => json({ device_token: 'tok-9', device_id: 'd9', device_name: 'Desktop' })] })
    const { onadded, onclose } = setup({ createConnection: () => Promise.reject(new Error('the disk is full')) })
    await userEvent.type(screen.getByLabelText("Server's address"), 'ripped:9870{Enter}')
    await userEvent.click(await screen.findByRole('button', { name: 'Other ways to connect…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    await userEvent.type(screen.getByLabelText('Connection token'), 'secret{Enter}')
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save the server: the disk is full"]))
    expect(await screen.findByLabelText("Server's address")).toBeInTheDocument()
    expect(onadded).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
  })

  it('closes on Cancel', async () => {
    const { onclose } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})
