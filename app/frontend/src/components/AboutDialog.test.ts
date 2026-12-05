import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateStatus } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import { desktopSession } from '../lib/thisComputer.fixtures'
import { updates } from '../lib/updates.svelte'
import { updateStatus } from '../lib/updates.fixtures'
import AboutDialog from './AboutDialog.svelte'

const desktop = { version: '2.0.0', desktop: true, build_date: '2027-01-02T10:00:00Z' }
const check = () => screen.getByRole('button', { name: 'Check for updates' })
const notLooked = updateStatus({ available: false, latest: undefined, checked_at: undefined })

async function setup(found: UpdateStatus | Error = updateStatus({ available: false }), before: UpdateStatus = notLooked) {
  const applyUpdateCheck = vi.fn(async () => {
    if (found instanceof Error) throw found
    return found
  })
  const applyUpdateInstall = vi.fn(async () => updateStatus({ state: 'downloading' }))
  const applyDataFolderOpen = vi.fn(async () => {})
  await desktopSession({ applyDataFolderOpen }, { server: { getUpdateStatus: async () => before, applyUpdateCheck, applyUpdateInstall } })
  await vi.waitFor(() => expect(updates.status).not.toBeNull())
  const onclose = vi.fn()
  render(AboutDialog, { build: desktop, onclose })
  return { applyUpdateCheck, applyUpdateInstall, applyDataFolderOpen, onclose }
}

beforeEach(() => session.close())

describe('AboutDialog', () => {
  it('says which BRUV this is and where it runs', async () => {
    await setup()
    const dialog = screen.getByRole('dialog', { name: 'About BRUV' })
    expect(dialog).toHaveTextContent('Your most organised best bud')
    expect(dialog).toHaveTextContent(/Version\s*2\.0\.0/)
    expect(dialog).toHaveTextContent(/Build date.*2027/)
    expect(dialog).toHaveTextContent('Running on this computer')
    expect(screen.getByRole('link', { name: 'Visit bruv-ai.app' })).toHaveAttribute('href', 'https://bruv-ai.app')
    expect(screen.getByRole('link', { name: 'View source on GitHub' })).toBeInTheDocument()
    expect(dialog).toHaveTextContent('Made with by Harvey & Claude')
  })

  it('checks for updates when asked', async () => {
    const { applyUpdateCheck } = await setup()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    await userEvent.click(check())
    expect(applyUpdateCheck).toHaveBeenCalledTimes(1)
    expect(await screen.findByRole('status')).toHaveTextContent(/You're on the latest version\s*BRUV 2\.0\.0 is up to date\./)
  })

  it('links to a newer release and installs it', async () => {
    const { applyUpdateInstall } = await setup(updateStatus())
    await userEvent.click(check())
    expect(await screen.findByRole('status')).toHaveTextContent(/Update available: 2\.1\.0\s*You're currently on 2\.0\.0\./)
    expect(screen.getByRole('link', { name: 'Release notes' })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
    await userEvent.click(screen.getByRole('button', { name: 'Update now' }))
    expect(applyUpdateInstall).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('button', { name: 'Update now' })).not.toBeInTheDocument()
  })

  it('says what BRUV found by itself', async () => {
    await setup(undefined, updateStatus())
    expect(screen.getByRole('status')).toHaveTextContent('Update available: 2.1.0')
  })

  it('has nothing to look for in a development build', async () => {
    await setup(undefined, updateStatus({ dev: true, current: 'dev', available: false, latest: undefined }))
    expect(check()).toBeDisabled()
    expect(screen.getByText(/^This is a development build/)).toBeInTheDocument()
  })

  it('says why a check failed', async () => {
    await setup(new Error('could not reach GitHub'))
    await userEvent.click(check())
    expect(await screen.findByRole('alert')).toHaveTextContent(/Couldn't check for updates\s*could not reach GitHub/)
  })

  it('opens the data folder', async () => {
    const { applyDataFolderOpen } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Open data folder' }))
    expect(applyDataFolderOpen).toHaveBeenCalledTimes(1)
  })

  it('in a browser checks the server, and keeps the data folder visible, off', async () => {
    await session.start(mockBackend({ server: { getBuildInfo: async () => desktop, listRepos: async () => [], getUpdateStatus: async () => notLooked } }))
    await vi.waitFor(() => expect(updates.status).not.toBeNull())
    render(AboutDialog, { build: { version: '2.0.0', desktop: false }, onclose: vi.fn() })
    expect(check()).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Open data folder' })).toBeDisabled()
    expect(screen.getByText(/^Only in the desktop app. A BRUV Server's data folder/)).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toHaveTextContent('Connected to a BRUV Server')
  })

  it('closes', async () => {
    const { onclose } = await setup()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalled()
  })
})
