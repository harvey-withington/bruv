import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { appScreens } from '../lib/appScreens.svelte'
import { theme } from '../lib/theme.svelte'
import SidebarFooter from './SidebarFooter.svelte'

afterEach(() => appScreens.closeAll())

describe('SidebarFooter', () => {
  it('opens the profile, About and Settings', async () => {
    render(SidebarFooter)
    await userEvent.click(screen.getByRole('button', { name: 'Profile' }))
    expect(appScreens.settingsTab).toBe('profile')
    await userEvent.click(screen.getByRole('button', { name: 'Settings' }))
    expect(appScreens.settingsTab).toBe('')
    await userEvent.click(screen.getByRole('button', { name: 'About BRUV' }))
    expect(appScreens.about).toBe(true)
  })

  it('switches the theme', async () => {
    render(SidebarFooter)
    const before = theme.current
    await userEvent.click(screen.getByRole('button', { name: 'Switch between light and dark' }))
    expect(theme.current).not.toBe(before)
    theme.set('system')
  })
})
