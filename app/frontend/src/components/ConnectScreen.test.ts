import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { isLoopback, TOKEN_KEY } from '../lib/api/connection'
import ConnectScreen from './ConnectScreen.svelte'

vi.mock('../lib/api/connection', async (original) => ({ ...(await original<typeof import('../lib/api/connection')>()), isLoopback: vi.fn(() => false) }))

const device = { device_token: 'tok-123', device_id: 'd1', device_name: 'Pixel' }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

/** A server answering each path with the next of its answers. */
function serve(answers: Record<string, (() => Response | Promise<Response>)[]>) {
  const calls: { path: string; body: unknown }[] = []
  const send = vi.fn(async (url: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(String(url)).pathname
    calls.push({ path, body: init?.body ? (JSON.parse(String(init.body)) as unknown) : null })
    const next = answers[path]?.shift()
    return next ? next() : json({ error: 'unexpected' }, 500)
  })
  vi.stubGlobal('fetch', send)
  return calls
}

beforeEach(() => vi.mocked(isLoopback).mockReturnValue(false))
afterEach(() => vi.unstubAllGlobals())

describe('ConnectScreen', () => {
  it('pairs with the code from the link: asks, waits to be allowed, keeps the token', async () => {
    let allow: (response: Response) => void = () => {}
    const calls = serve({ '/pair/request': [() => json({ id: 'r1', claim: 'c1' })], '/pair/claim': [() => new Promise<Response>((resolve) => (allow = resolve))] })
    const onpaired = vi.fn()
    render(ConnectScreen, { code: 'ABCDE23456', onpaired })

    expect(screen.getByRole('heading', { name: 'Connect to BRUV' })).toBeInTheDocument()
    expect(screen.getByLabelText('Pairing code')).toHaveValue('ABCDE23456')
    const name = screen.getByLabelText('Device name')
    await userEvent.clear(name)
    await userEvent.type(name, 'Pixel{Enter}')

    expect(await screen.findByText('Waiting for approval on a paired device')).toBeInTheDocument()
    expect(screen.getByText(/choose Allow for Pixel/)).toBeInTheDocument()
    expect(calls[0]).toEqual({ path: '/pair/request', body: { code: 'ABCDE23456', name: 'Pixel' } })
    await waitFor(() => expect(calls[1]).toEqual({ path: '/pair/claim', body: { id: 'r1', claim: 'c1' } }))
    expect(onpaired).not.toHaveBeenCalled()

    allow(json(device))
    await waitFor(() => expect(onpaired).toHaveBeenCalledTimes(1))
    expect(localStorage.getItem(TOKEN_KEY)).toBe('tok-123')
  })

  it('says a refused code is no longer valid and stays on the form', async () => {
    serve({ '/pair/request': [() => json({ error: 'no' }, 403)] })
    const onpaired = vi.fn()
    render(ConnectScreen, { onpaired })
    expect(screen.getByRole('button', { name: 'Pair' })).toBeDisabled() // no code yet
    await userEvent.type(screen.getByLabelText('Pairing code'), 'abcde23456')
    await userEvent.click(screen.getByRole('button', { name: 'Pair' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't pair this device: That pairing code isn't valid any more.")
    expect(onpaired).not.toHaveBeenCalled()
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
  })

  it('goes back to the form when the device is turned away, or nobody answers', async () => {
    serve({ '/pair/request': [() => json({ id: 'r1', claim: 'c1' }), () => json({ id: 'r2', claim: 'c2' })], '/pair/claim': [() => json({ error: 'denied' }, 403), () => json({ error: 'gone' }, 404)] })
    render(ConnectScreen, { code: 'ABCDE23456', onpaired: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Pair' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("This device wasn't allowed.")
    expect(screen.getByLabelText('Pairing code')).toHaveValue('') // a code works once

    await userEvent.type(screen.getByLabelText('Pairing code'), 'FGHJK23456')
    await userEvent.click(screen.getByRole('button', { name: 'Pair' }))
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Nobody answered in time.'))
  })

  it('stops waiting when cancelled', async () => {
    serve({ '/pair/request': [() => json({ id: 'r1', claim: 'c1' })], '/pair/claim': [() => new Promise<Response>(() => {})] })
    render(ConnectScreen, { code: 'ABCDE23456', onpaired: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Pair' }))
    await screen.findByText('Waiting for approval on a paired device')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByLabelText('Pairing code')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it("takes a server's connection token instead, in a password field", async () => {
    const calls = serve({ '/auth/enrol': [() => json({ error: 'no' }, 401), () => json(device)] })
    const onpaired = vi.fn()
    render(ConnectScreen, { onpaired })
    expect(screen.queryByRole('button', { name: 'Use a connection token' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Other ways to connect…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    expect(screen.getByRole('button', { name: 'Pair this computer' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Use a pairing code' }))
    expect(screen.getByLabelText('Pairing code')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Use a connection token' }))
    const token = screen.getByLabelText('Connection token')
    expect(token).toHaveAttribute('type', 'password')
    await userEvent.type(token, 'wrong{Enter}')
    expect(await screen.findByRole('alert')).toHaveTextContent("That connection token isn't right.")

    await userEvent.clear(token)
    await userEvent.type(token, 'bootstrap')
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    await waitFor(() => expect(onpaired).toHaveBeenCalledTimes(1))
    expect(calls[1]?.body).toMatchObject({ bootstrap_token: 'bootstrap' })
    expect(localStorage.getItem(TOKEN_KEY)).toBe('tok-123')
  })

  it('offers to pair this computer only on the computer BRUV runs on', async () => {
    render(ConnectScreen, { onpaired: vi.fn() })
    expect(screen.getByRole('button', { name: 'Pair this computer' })).toBeDisabled()
    expect(screen.getByText('Only for a browser on the computer BRUV runs on.')).toBeInTheDocument()
  })

  it('pairs this computer with no code when the page is local', async () => {
    vi.mocked(isLoopback).mockReturnValue(true)
    const calls = serve({ '/auth/local-pair': [() => json(device)] })
    const onpaired = vi.fn()
    render(ConnectScreen, { onpaired })
    await userEvent.click(screen.getByRole('button', { name: 'Pair this computer' }))
    await waitFor(() => expect(onpaired).toHaveBeenCalledTimes(1))
    expect(calls[0]?.path).toBe('/auth/local-pair')
    expect(localStorage.getItem(TOKEN_KEY)).toBe('tok-123')
  })
})
