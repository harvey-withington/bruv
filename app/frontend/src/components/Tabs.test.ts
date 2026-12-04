import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import Tabs from './Tabs.svelte'

const tabs = [
  { id: 'general', label: 'General' },
  { id: 'profile', label: 'Profile' },
]

describe('Tabs', () => {
  it('marks the active tab and asks for the one pressed', async () => {
    const onselect = vi.fn()
    render(Tabs, { tabs, active: 'general', label: 'Settings', onselect })
    expect(screen.getByRole('tablist', { name: 'Settings' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'General' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'Profile' })).toHaveAttribute('aria-selected', 'false')
    await userEvent.click(screen.getByRole('tab', { name: 'Profile' }))
    expect(onselect).toHaveBeenCalledWith('profile')
  })
})
