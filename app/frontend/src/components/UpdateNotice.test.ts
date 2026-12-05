import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateStatus } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { toasts } from '../lib/toast.svelte'
import { updates } from '../lib/updates.svelte'
import { updateStatus } from '../lib/updates.fixtures'
import UpdateNotice from './UpdateNotice.svelte'

function setup(status: UpdateStatus, collapsed = false) {
  const applyUpdateInstall = vi.fn(async () => updateStatus({ state: 'downloading', percent: 0 }))
  updates.connect(mockBackend({ server: { getUpdateStatus: async () => status, applyUpdateInstall } }).server)
  updates.received(status)
  render(UpdateNotice, { collapsed })
  return { applyUpdateInstall }
}

beforeEach(() => {
  updates.disconnect()
  toasts.items = []
})

describe('UpdateNotice', () => {
  it('says nothing while there is no newer release', () => {
    setup(updateStatus({ available: false }))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('offers a newer release, says it installs itself, and installs it now', async () => {
    const { applyUpdateInstall } = setup(updateStatus())
    expect(screen.getByRole('status')).toHaveTextContent('BRUV 2.1.0 is available. It installs itself once BRUV is idle.')
    expect(screen.getByRole('link', { name: "What's new" })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
    await userEvent.click(screen.getByRole('button', { name: 'Update now' }))
    expect(applyUpdateInstall).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Downloading BRUV 2.1.0… 0%')).toBeInTheDocument()
  })

  it('only offers it where BRUV is set to say so', () => {
    setup(updateStatus({ auto: false }))
    expect(screen.getByText('BRUV 2.1.0 is available.')).toBeInTheDocument()
  })

  it('says how the install is getting on', () => {
    setup(updateStatus({ state: 'installing' }))
    expect(screen.getByRole('status')).toHaveTextContent('Installing BRUV 2.1.0. BRUV restarts in a moment.')
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('says why an install failed, and tries again', async () => {
    const { applyUpdateInstall } = setup(updateStatus({ state: 'error', error: 'the installer didn\'t finish: exit status 2' }))
    expect(screen.getByRole('status')).toHaveTextContent("Couldn't install BRUV 2.1.0: the installer didn't finish: exit status 2")
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(applyUpdateInstall).toHaveBeenCalledTimes(1)
  })

  it('offers the download where the computer can\'t install it itself', () => {
    setup(updateStatus({ blocked: 'no_task' }))
    expect(screen.getByRole('status')).toHaveTextContent(/Updates aren't set up on this computer/)
    expect(screen.getByRole('link', { name: 'Download' })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
    expect(screen.queryByRole('button', { name: 'Update now' })).not.toBeInTheDocument()
  })

  it('says when the install could not start', async () => {
    updates.connect(mockBackend({ server: { getUpdateStatus: async () => updateStatus(), applyUpdateInstall: async () => Promise.reject(new Error('the task is gone')) } }).server)
    updates.received(updateStatus())
    render(UpdateNotice)
    await userEvent.click(screen.getByRole('button', { name: 'Update now' }))
    await vi.waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't start the update: the task is gone"]))
  })

  it('folded, is the icon alone, which updates', async () => {
    const { applyUpdateInstall } = setup(updateStatus(), true)
    const button = screen.getByRole('button', { name: 'Update now' })
    expect(button).toHaveAttribute('title', 'BRUV 2.1.0 is available.')
    await userEvent.click(button)
    expect(applyUpdateInstall).toHaveBeenCalledTimes(1)
  })
})
