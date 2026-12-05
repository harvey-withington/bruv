import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { RepoInfo } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { appScreens } from '../lib/appScreens.svelte'
import { session } from '../lib/session.svelte'
import AppScreens from './AppScreens.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
]

beforeEach(async () => {
  session.close()
  localStorage.clear()
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos }, repo: { getTree: async () => ({ brands: [] }) } }))
  render(AppScreens)
})
afterEach(() => appScreens.closeAll())

describe('AppScreens', () => {
  it('shows nothing until a screen is asked for', () => {
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('opens the card types of the open vault, offering the other vaults to import from', async () => {
    appScreens.cardTypes = true
    expect(await screen.findByRole('dialog', { name: 'Card Types' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Import card types from another vault or file' }))
    expect(screen.getByRole('radio', { name: /From the vault Work/ })).toBeTruthy()
    expect(screen.queryByRole('radio', { name: /From the vault Home/ })).toBeNull()
  })

  it('shows which BRUV answered', async () => {
    appScreens.about = true
    expect(await screen.findByRole('dialog', { name: 'About BRUV' })).toHaveTextContent(/Version\s*2\.0\.0/)
  })

  it('shows the keyboard shortcuts on ?, but not while typing or with a dialog open', async () => {
    await userEvent.keyboard('?')
    expect(await screen.findByRole('dialog', { name: 'Keyboard Shortcuts' })).toBeInTheDocument()
    await userEvent.keyboard('?')
    expect(screen.getByRole('textbox', { name: 'Search shortcuts...' })).toHaveValue('?')
    await userEvent.keyboard('{Escape}')
    expect(appScreens.shortcuts).toBe(false)
    appScreens.about = true
    await screen.findByRole('dialog', { name: 'About BRUV' })
    await userEvent.keyboard('?')
    expect(screen.queryByRole('dialog', { name: 'Keyboard Shortcuts' })).toBeNull()
  })

  it('opens the settings on the tab asked for, and closes them', async () => {
    appScreens.openSettings('capture')
    const dialog = await screen.findByRole('dialog', { name: 'Settings' })
    expect(dialog).toHaveTextContent('Capture')
    await userEvent.keyboard('{Escape}')
    expect(appScreens.settingsTab).toBeNull()
  })

  it('opens 1.0’s User Profile and MCP Servers as dialogs of their own', async () => {
    appScreens.profile = true
    expect(await screen.findByRole('dialog', { name: 'User Profile' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(appScreens.profile).toBe(false)
    appScreens.mcpServers = true
    expect(await screen.findByRole('dialog', { name: 'MCP Servers' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(appScreens.mcpServers).toBe(false)
  })
})
