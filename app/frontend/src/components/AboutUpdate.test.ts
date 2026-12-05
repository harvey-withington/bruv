import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateStatus } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import { updates } from '../lib/updates.svelte'
import { updateStatus } from '../lib/updates.fixtures'
import AboutUpdate from './AboutUpdate.svelte'

async function setup(status: UpdateStatus) {
  const applyUpdateInstall = vi.fn(async () => updateStatus({ state: 'downloading' }))
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], getUpdateStatus: async () => status, applyUpdateInstall } }))
  await vi.waitFor(() => expect(updates.status).not.toBeNull())
  render(AboutUpdate)
  return { applyUpdateInstall }
}

beforeEach(() => session.close())

describe('AboutUpdate', () => {
  it('says nothing before a check', async () => {
    await setup(updateStatus({ available: false, latest: undefined, checked_at: undefined }))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('says BRUV is up to date', async () => {
    await setup(updateStatus({ available: false }))
    expect(screen.getByRole('status')).toHaveTextContent(/You're on the latest version\s*BRUV 2\.0\.0 is up to date\./)
  })

  it('offers a newer one to install, with its release notes', async () => {
    const { applyUpdateInstall } = await setup(updateStatus())
    expect(screen.getByRole('status')).toHaveTextContent(/Update available: 2\.1\.0\s*You're currently on 2\.0\.0\./)
    expect(screen.getByRole('link', { name: 'Release notes' })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
    await userEvent.click(screen.getByRole('button', { name: 'Update now' }))
    expect(applyUpdateInstall).toHaveBeenCalledTimes(1)
  })

  it('offers the download where this computer cannot install it', async () => {
    await setup(updateStatus({ blocked: 'unsupported' }))
    expect(screen.queryByRole('button', { name: 'Update now' })).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Download update' })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
  })
})
