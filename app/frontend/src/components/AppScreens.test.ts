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
    expect(await screen.findByRole('dialog', { name: 'Card types' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    expect(screen.getByRole('option', { name: 'The vault Work' })).toBeTruthy()
    expect(screen.queryByRole('option', { name: 'The vault Home' })).toBeNull()
  })

  it('shows which BRUV answered', async () => {
    appScreens.about = true
    expect(await screen.findByRole('dialog', { name: 'About BRUV' })).toHaveTextContent('Version 2.0.0')
  })

  it('opens the settings on the tab asked for, and closes them', async () => {
    appScreens.openSettings('profile')
    const dialog = await screen.findByRole('dialog', { name: 'Settings' })
    expect(dialog).toHaveTextContent('Profile')
    await userEvent.keyboard('{Escape}')
    expect(appScreens.settingsTab).toBeNull()
  })
})
