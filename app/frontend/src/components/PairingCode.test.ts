import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Pairing } from '../lib/api/contract.gen'
import { toasts } from '../lib/toast.svelte'
import PairingCode from './PairingCode.svelte'

const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()
const full = (): Pairing => ({ code: 'ABCDE23456', url: 'https://bruv.example/#/pair/ABCDE23456', qr: 'data:image/png;base64,AAAA', expires_at: soon() })

beforeEach(() => (toasts.items = []))

describe('PairingCode', () => {
  it('shows the code, the link, its QR code and the time left', () => {
    render(PairingCode, { pairing: full(), onchange: vi.fn(), oncancel: vi.fn(), onexpire: vi.fn() })
    expect(screen.getByText('ABCDE23456')).toBeInTheDocument()
    expect(screen.getByText('https://bruv.example/#/pair/ABCDE23456')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'QR code of the pairing link' })).toHaveAttribute('src', 'data:image/png;base64,AAAA')
    expect(screen.getByText(/Works once. Time left:/)).toHaveTextContent(/[45]:\d\d/)
  })

  it('says what a link and QR code need when the server has only a local address', () => {
    render(PairingCode, { pairing: { code: 'ABCDE23456', expires_at: soon() }, onchange: vi.fn(), oncancel: vi.fn(), onexpire: vi.fn() })
    expect(screen.getByText('ABCDE23456')).toBeInTheDocument()
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
    expect(screen.getByText(/need an address other devices can reach. Choose Change to give one./)).toBeInTheDocument()
    expect(screen.queryByText(/Devices open/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Copy the link' })).not.toBeInTheDocument()
  })

  it('copies the link and the code', async () => {
    const user = userEvent.setup()
    render(PairingCode, { pairing: full(), onchange: vi.fn(), oncancel: vi.fn(), onexpire: vi.fn() })
    await user.click(screen.getByRole('button', { name: 'Copy the link' }))
    await expect(navigator.clipboard.readText()).resolves.toBe('https://bruv.example/#/pair/ABCDE23456')
    await user.click(screen.getByRole('button', { name: 'Copy the code' }))
    await expect(navigator.clipboard.readText()).resolves.toBe('ABCDE23456')
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Copied', 'Copied'])
  })

  it('cancels when asked', async () => {
    const oncancel = vi.fn()
    render(PairingCode, { pairing: full(), onchange: vi.fn(), oncancel, onexpire: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(oncancel).toHaveBeenCalledTimes(1)
  })

  it('says which address the link is on, and offers Change', async () => {
    const onchange = vi.fn()
    render(PairingCode, { pairing: full(), onchange, oncancel: vi.fn(), onexpire: vi.fn() })
    expect(screen.getByText('Devices open https://bruv.example')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Change' }))
    expect(onchange).toHaveBeenCalledTimes(1)
  })
})
