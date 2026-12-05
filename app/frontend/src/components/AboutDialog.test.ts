import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateCheck } from '../lib/api/contract.gen'
import { session } from '../lib/session.svelte'
import { desktopSession } from '../lib/thisComputer.fixtures'
import AboutDialog from './AboutDialog.svelte'

const desktop = { version: '2.0.0', desktop: true, build_date: '2027-01-02T10:00:00Z' }
const check = () => screen.getByRole('button', { name: 'Check for updates' })

async function setup(answer: UpdateCheck | Error = { status: 'up_to_date', current_version: '2.0.0' }) {
  const getUpdateCheck = vi.fn(async () => {
    if (answer instanceof Error) throw answer
    return answer
  })
  const applyDataFolderOpen = vi.fn(async () => {})
  await desktopSession({ getUpdateCheck, applyDataFolderOpen })
  const onclose = vi.fn()
  render(AboutDialog, { build: desktop, onclose })
  return { getUpdateCheck, applyDataFolderOpen, onclose }
}

beforeEach(() => session.close())

describe('AboutDialog', () => {
  it('says which BRUV this is and where it runs', async () => {
    await setup()
    const dialog = screen.getByRole('dialog', { name: 'About BRUV' })
    expect(dialog).toHaveTextContent('Version 2.0.0')
    expect(dialog).toHaveTextContent(/Built .*2027/)
    expect(dialog).toHaveTextContent('Running on this computer')
  })

  it('checks for updates only when asked', async () => {
    const { getUpdateCheck } = await setup()
    expect(getUpdateCheck).not.toHaveBeenCalled()
    await userEvent.click(check())
    expect(getUpdateCheck).toHaveBeenCalledTimes(1)
    expect(await screen.findByRole('status')).toHaveTextContent('You have the latest version.')
  })

  it('links to a newer release', async () => {
    await setup({ status: 'update_available', current_version: '2.0.0', latest_version: '2.1.0', release_url: 'https://example.test/releases/2.1.0' })
    await userEvent.click(check())
    expect(await screen.findByRole('status')).toHaveTextContent('Version 2.1.0 is out.')
    expect(screen.getByRole('link', { name: 'See the release' })).toHaveAttribute('href', 'https://example.test/releases/2.1.0')
  })

  it('says a development build has no release to compare with', async () => {
    await setup({ status: 'dev_build', current_version: 'dev' })
    await userEvent.click(check())
    expect(await screen.findByRole('status')).toHaveTextContent(/^This is a development build/)
  })

  it('says why a check failed, whether the releases page or the shell said so', async () => {
    await setup({ status: 'error', current_version: '2.0.0', error: 'could not reach GitHub' })
    await userEvent.click(check())
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't check for updates: could not reach GitHub")
  })

  it('says why a check that threw failed', async () => {
    await setup(new Error('the window went away'))
    await userEvent.click(check())
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't check for updates: the window went away")
  })

  it('opens the data folder', async () => {
    const { applyDataFolderOpen } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Open data folder' }))
    expect(applyDataFolderOpen).toHaveBeenCalledTimes(1)
  })

  it('in a browser keeps both visible, off, and says where they are done', () => {
    render(AboutDialog, { build: { version: '2.0.0', desktop: false }, onclose: vi.fn() })
    expect(check()).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Open data folder' })).toBeDisabled()
    expect(screen.getByText(/^Checking for updates is only in the desktop app/)).toBeInTheDocument()
    expect(screen.getByText(/^Only in the desktop app. A BRUV Server's data folder/)).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toHaveTextContent('Connected to a BRUV Server')
  })

  it('closes', async () => {
    const { onclose } = await setup()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalled()
  })
})
