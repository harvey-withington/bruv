import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Stubs } from '../lib/api/mock'
import { sidebarLayout } from '../lib/sidebarLayout.svelte'
import { toasts } from '../lib/toast.svelte'
import SettingsDialog from './SettingsDialog.svelte'
import { profile, settingsBackend } from './settingsFixtures'
import { settingsTabs } from './settingsTabs'

async function setup(stubs: Stubs = {}, initialTab?: string) {
  const made = settingsBackend(stubs)
  const onclose = vi.fn()
  render(SettingsDialog, { server: made.backend.server, shell: made.backend.shell, onclose, initialTab })
  await waitFor(() => expect(screen.queryByText('Loading…')).toBeNull())
  return { ...made, onclose }
}

beforeEach(() => {
  sidebarLayout.reset()
  toasts.items = []
})

describe('SettingsDialog', () => {
  it('has a tab for each registered one and opens on the first', async () => {
    await setup()
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual(['General', 'Notifications', 'Profile', 'AI models', 'AI behaviour', 'Capture', 'Slide templates', 'MCP servers', 'Devices', 'Servers'])
    expect(settingsTabs.map((tab) => tab.id)).toEqual(['general', 'notifications', 'profile', 'ai', 'ai-behaviour', 'capture', 'slide-templates', 'mcp-servers', 'devices', 'servers'])
    expect(screen.getByRole('tab', { name: 'General' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByLabelText('Default category name')).toHaveValue('Ideas')
  })

  it('lists the paired devices on their own tab', async () => {
    const { backend } = settingsBackend()
    render(SettingsDialog, { server: backend.server, shell: backend.shell, onclose: vi.fn(), initialTab: 'devices' })
    expect(await screen.findByRole('tabpanel', { name: 'Devices' })).toHaveTextContent('Pair a device')
    // It saves for itself, so with nothing changed on the other tabs there is nothing to save.
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Save' })).toBeNull())
    await userEvent.click(screen.getByRole('tab', { name: 'General' }))
    expect(screen.getByRole('button', { name: 'Save' })).toBeInTheDocument()
  })

  it('saves how the AI behaves with the rest, and leaves Enter on a tab that saves for itself to that tab', async () => {
    const { updateLLMConfig, onclose } = await setup({}, 'ai-behaviour')
    await userEvent.selectOptions(screen.getByLabelText('Chat mode'), 'Chat only: no card edits')
    await userEvent.click(screen.getByRole('tab', { name: 'Devices' }))
    await userEvent.keyboard('{Enter}')
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(updateLLMConfig).toHaveBeenCalledWith({ ai_mode: 'chat' })
  })

  it('opens on the tab asked for, and keeps what was typed when the tab changes', async () => {
    await setup({}, 'profile')
    const name = screen.getByLabelText('Display name')
    await userEvent.clear(name)
    await userEvent.type(name, 'Harv')
    await userEvent.click(screen.getByRole('tab', { name: 'Notifications' }))
    expect(screen.getByRole('region', { name: 'Webhook' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: 'Profile' }))
    expect(screen.getByLabelText('Display name')).toHaveValue('Harv')
  })

  it('saves what changed and closes; Enter in a field does the same', async () => {
    const { updateProfile, updatePreferences, onclose } = await setup({}, 'profile')
    await userEvent.type(screen.getByLabelText('Role'), 'Maker{Enter}')
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(updateProfile).toHaveBeenCalledWith({ role: 'Maker' })
    expect(updatePreferences).not.toHaveBeenCalled()
  })

  it('throws the changes away on Cancel', async () => {
    const { updateProfile, onclose } = await setup({}, 'profile')
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(updateProfile).not.toHaveBeenCalled()
  })

  it('stays open and says which settings could not be saved', async () => {
    const { onclose } = await setup({ server: { updateProfile: async () => Promise.reject(new Error('disk full')) } }, 'profile')
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(toasts.items.at(-1)?.message).toBe("Couldn't save the profile: disk full. Everything else was saved."))
    expect(onclose).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Role')).toHaveValue('Maker')
  })

  it('shows a section that could not be read as a failure in place of its fields, and reads it again', async () => {
    const getProfile = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(profile)
    await setup({ server: { getProfile } }, 'profile')
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load the profile. Nothing here will be saved until it loads.")
    expect(screen.getByRole('alert')).toHaveTextContent('offline')
    expect(screen.queryByLabelText('Display name')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText('Display name')).toHaveValue('Harvey')
  })
})
