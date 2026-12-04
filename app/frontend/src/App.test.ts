import { fireEvent, render, screen } from '@testing-library/svelte'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.svelte'
import { ApiError } from './lib/api/client'
import { connect } from './lib/api/connection'
import { mockBackend } from './lib/api/mock'

vi.mock('./lib/api/connection', () => ({ connect: vi.fn() }))

const build = { version: '2.0.0', desktop: true }

beforeEach(() => vi.mocked(connect).mockReset())

describe('App', () => {
  it('shows the server it connected to', async () => {
    vi.mocked(connect).mockResolvedValue(mockBackend({ server: { getBuildInfo: async () => build } }))
    render(App)
    expect(screen.getByText('Connecting to BRUV…')).toBeInTheDocument()
    expect(await screen.findByText('Version 2.0.0')).toBeInTheDocument()
  })

  it('says why it could not connect, and connects when asked to try again', async () => {
    vi.mocked(connect).mockRejectedValueOnce(new ApiError("This device isn't paired with BRUV.", 'unauthorized'))
    vi.mocked(connect).mockResolvedValue(mockBackend({ server: { getBuildInfo: async () => build } }))
    render(App)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't reach BRUV: This device isn't paired with BRUV.")
    await fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Version 2.0.0')).toBeInTheDocument()
  })
})
