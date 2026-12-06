import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ConnectFlow, type ConnectApi } from '../lib/connectFlow.svelte'
import ConnectForm from './ConnectForm.svelte'

const device = { device_token: 'tok', device_id: 'd1', device_name: 'Desktop' }

function setup(api: Partial<ConnectApi> = {}, oncancel?: () => void) {
  const onpaired = vi.fn()
  const calls: ConnectApi = {
    requestPairing: vi.fn(async () => ({ id: 'r1', claim: 'c1' })),
    awaitPairing: vi.fn(() => new Promise<typeof device>(() => {})),
    enrol: vi.fn(async () => device),
    localPair: vi.fn(async () => device),
    ...api,
  }
  const flow = new ConnectFlow('http://ripped:9870', onpaired, '', calls)
  render(ConnectForm, { flow, oncancel })
  return { flow, onpaired, calls }
}

describe('ConnectForm', () => {
  it('cannot be sent until there is a code', async () => {
    setup()
    expect(screen.getByRole('button', { name: 'Pair' })).toBeDisabled()
    await userEvent.type(screen.getByLabelText('Pairing code'), 'abcde-23456')
    expect(screen.getByRole('button', { name: 'Pair' })).toBeEnabled()
  })

  it('asks with the code, then waits to be allowed; Cancel goes back to the form', async () => {
    const { calls } = setup()
    await userEvent.clear(screen.getByLabelText('Device name'))
    await userEvent.type(screen.getByLabelText('Device name'), 'Desktop')
    await userEvent.type(screen.getByLabelText('Pairing code'), 'abcde 23456{Enter}')
    expect(calls.requestPairing).toHaveBeenCalledExactlyOnceWith('http://ripped:9870', 'ABCDE23456', 'Desktop')
    expect(await screen.findByRole('status')).toHaveTextContent('Waiting for approval on a paired device')
    expect(screen.getByText(/choose Allow for Desktop/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByLabelText('Pairing code')).toBeInTheDocument()
  })

  it('leads with the pairing code, saying where one comes from', () => {
    setup()
    expect(screen.getByText("Show a code on a paired device (Settings, Devices, Pair a device), or run bruv pair on the server's computer.")).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Use a connection token' })).not.toBeInTheDocument()
    expect(screen.queryByText(/bootstrap-token.txt/)).not.toBeInTheDocument()
  })

  it("pairs with the server's connection token, kept behind Other ways to connect", async () => {
    const { calls, onpaired } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Other ways to connect…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    expect(screen.getByText(/bootstrap-token.txt/)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Connection token'), ' secret ')
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(calls.enrol).toHaveBeenCalledWith('http://ripped:9870', 'secret', expect.any(String))
    expect(onpaired).toHaveBeenCalledExactlyOnceWith(device)
  })

  it('says why the server turned it away, and keeps the form', async () => {
    setup({ enrol: () => Promise.reject(new Error("That isn't the server's connection token.")) })
    await userEvent.click(screen.getByRole('button', { name: 'Other ways to connect…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    await userEvent.type(screen.getByLabelText('Connection token'), 'wrong{Enter}')
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't pair this device: That isn't the server's connection token.")
    expect(screen.getByLabelText('Connection token')).toBeInTheDocument()
  })

  it('offers a way back only where there is somewhere to go back to', async () => {
    setup()
    expect(screen.queryByRole('button', { name: 'Back' })).toBeNull()
  })

  it('goes back when asked', async () => {
    const oncancel = vi.fn()
    setup({}, oncancel)
    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(oncancel).toHaveBeenCalledTimes(1)
  })
})
