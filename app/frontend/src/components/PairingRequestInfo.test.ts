import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import PairingRequestInfo from './PairingRequestInfo.svelte'

const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()

describe('PairingRequestInfo', () => {
  it('shows the name, the address it calls from and the time left', () => {
    render(PairingRequestInfo, { request: { id: 'q1', name: 'Pixel 8', address: '192.168.1.9', expires_at: soon() } })
    expect(screen.getByText('Pixel 8')).toBeInTheDocument()
    expect(screen.getByText('From 192.168.1.9')).toBeInTheDocument()
    expect(screen.getByText(/Time left:/)).toHaveTextContent(/Time left: [45]:\d\d/)
  })

  it("says when the device is on the server's own computer", () => {
    render(PairingRequestInfo, { request: { id: 'q1', name: 'Firefox', address: '127.0.0.1', local: true, expires_at: soon() } })
    expect(screen.getByText('From the computer BRUV runs on')).toBeInTheDocument()
    expect(screen.queryByText('From 127.0.0.1')).not.toBeInTheDocument()
  })

  it('says what an assistant signing in asks for', () => {
    render(PairingRequestInfo, { request: { id: 'q1', name: 'Claude Code on TROPIX', address: '100.64.0.9', expires_at: soon(), for: { client: 'Claude Code', vault_id: 'v1', vault_name: 'Home' } } })
    expect(screen.getByText('Claude Code, asking for the board tools of Home')).toBeInTheDocument()
  })

  it('says so when the address is not known', () => {
    render(PairingRequestInfo, { request: { id: 'q1', name: 'Mystery', expires_at: soon() } })
    expect(screen.getByText('From an unknown address')).toBeInTheDocument()
  })
})
