import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { mockBackend } from '../lib/api/mock'
import { appScreens } from '../lib/appScreens.svelte'
import { profile } from '../lib/profile.svelte'
import { theme } from '../lib/theme.svelte'
import SidebarFooter from './SidebarFooter.svelte'

afterEach(() => {
  appScreens.closeAll()
  profile.disconnect()
})

describe('SidebarFooter', () => {
  it('opens the profile, About and Settings', async () => {
    render(SidebarFooter)
    await userEvent.click(screen.getByRole('button', { name: 'User Profile' }))
    expect(appScreens.profile).toBe(true)
    expect(appScreens.settingsTab).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Settings' }))
    expect(appScreens.settingsTab).toBe('')
    await userEvent.click(screen.getByRole('button', { name: 'About BRUV' }))
    expect(appScreens.about).toBe(true)
  })

  it('marks Profile with a dot while the profile has no name, and drops it once named', async () => {
    let name = ''
    const server = mockBackend({ server: { getProfile: async () => ({ display_name: name, role: '', bio: '', expertise: [], avatar_url: '' }) } }).server
    profile.connect(server)
    render(SidebarFooter)
    expect(await screen.findByRole('button', { name: 'Profile: add your name, which signs your activity and comments' })).toBeInTheDocument()
    name = 'Harvey'
    await profile.load()
    expect(await screen.findByRole('button', { name: 'User Profile' })).toBeInTheDocument()
  })

  it('switches the theme', async () => {
    render(SidebarFooter)
    const before = theme.current
    await userEvent.click(screen.getByRole('button', { name: 'Switch between light and dark' }))
    expect(theme.current).not.toBe(before)
    theme.set('system')
  })
})
