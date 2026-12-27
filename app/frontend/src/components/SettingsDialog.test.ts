import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Stubs } from '../lib/api/mock'
import { sidebarLayout } from '../lib/sidebarLayout.svelte'
import { captureVault, prefs as capturePrefs, preview } from '../lib/capture/fixtures'
import { session } from '../lib/session.svelte'
import { toasts } from '../lib/toast.svelte'
import SettingsDialog from './SettingsDialog.svelte'
import { notifyConfig, settingsBackend } from './settingsFixtures'
import { settingsTabs } from './settingsTabs'

async function setup(stubs: Stubs = {}, initialTab?: string) {
  const made = settingsBackend(stubs)
  const onclose = vi.fn()
  render(SettingsDialog, { server: made.backend.server, shell: made.backend.shell, onclose, initialTab })
  await waitFor(() => expect(screen.queryByText('Loading…')).toBeNull())
  return { ...made, onclose }
}

const unfold = (name: string) => userEvent.click(screen.getByRole('button', { name }))

beforeEach(() => {
  localStorage.removeItem('bruv-settings-fold-mode')
  sidebarLayout.reset()
  toasts.items = []
  session.vault = null
})

describe('SettingsDialog', () => {
  it('searches the settings as 1.0 did: dims the tabs with nothing found, moves to one with something, and shows only what matches', async () => {
    const { onclose } = await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Search settings…' }), 'webhook')
    expect(screen.getByRole('tab', { name: 'Notifications' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'General' })).toHaveClass('dimmed')
    expect(screen.getByRole('tab', { name: 'Notifications' })).not.toHaveClass('dimmed')
    expect(screen.getByLabelText('Webhook URL')).toBeInTheDocument()
    expect(screen.queryByLabelText('SMTP Host')).toBeNull()
    await userEvent.keyboard('{Enter}')
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Clear the search' }))
    expect(screen.getByLabelText('SMTP Host')).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'General' })).not.toHaveClass('dimmed')
  })

  it('has a tab for each registered one and opens on the first', async () => {
    await setup()
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual(['General', 'AI', 'Notifications', 'Slide Templates', 'Capture', 'Devices', 'Servers'])
    expect(settingsTabs.map((tab) => tab.id)).toEqual(['general', 'ai', 'notifications', 'slide-templates', 'capture', 'devices', 'servers'])
    expect(screen.getByRole('tab', { name: 'General' })).toHaveAttribute('aria-selected', 'true')
    await unfold('Chats and new projects')
    expect(screen.getByLabelText('Default category name')).toHaveValue('Ideas')
  })

  it('lists the paired devices on their own tab, under the address devices use, with Cancel and Save as on every tab', async () => {
    const { backend } = settingsBackend()
    render(SettingsDialog, { server: backend.server, shell: backend.shell, onclose: vi.fn(), initialTab: 'devices' })
    await waitFor(() => expect(screen.getByRole('tabpanel', { name: 'Devices' })).toHaveTextContent('Pair a device'))
    expect(screen.getByRole('tabpanel', { name: 'Devices' })).toHaveTextContent('Address devices use')
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeInTheDocument()
  })

  it('keeps a change to the capture settings until Save, as on every tab', async () => {
    const made = captureVault(preview())
    session.vault = made.vault
    const { onclose } = await setup({}, 'capture')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Images' }), 'First only')
    expect(made.updateCapturePrefs).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(made.updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(capturePrefs({ imageMode: 'first' }))
  })

  it('throws away a change to the AI providers on Cancel', async () => {
    const { onclose, updateLLMAccount, updateLLMRouting } = await setup({}, 'ai')
    await userEvent.click(screen.getByRole('button', { name: /^Work Claude/ }))
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-new')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(updateLLMAccount).not.toHaveBeenCalled()
    expect(updateLLMRouting).not.toHaveBeenCalled()
  })

  it('saves how the AI behaves with the rest, and leaves Enter on a tab that saves for itself to that tab', async () => {
    const { backend, updateLLMConfig } = settingsBackend()
    const onclose = vi.fn()
    render(SettingsDialog, { server: backend.server, shell: backend.shell, onclose, initialTab: 'ai' })
    await userEvent.click(await screen.findByRole('button', { name: 'AI Behavior' }))
    await userEvent.selectOptions(screen.getByLabelText('Chat Mode'), 'Suggest — approve each edit')
    await userEvent.click(screen.getByRole('tab', { name: 'Servers' }))
    await userEvent.keyboard('{Enter}')
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(updateLLMConfig).toHaveBeenCalledWith({ ai_mode: 'suggest' })
  })

  it('opens on the tab asked for, and keeps what was typed when the tab changes', async () => {
    await setup({}, 'notifications')
    const host = screen.getByLabelText('SMTP Host')
    await userEvent.type(host, 'smtp.example.com')
    await userEvent.click(screen.getByRole('tab', { name: 'General' }))
    expect(screen.getByRole('button', { name: 'Appearance' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: 'Notifications' }))
    expect(screen.getByLabelText('SMTP Host')).toHaveValue('smtp.example.com')
  })

  it('saves what changed and closes; Enter in a field does the same', async () => {
    const { updateNotifyConfig, updatePreferences, onclose } = await setup({}, 'notifications')
    await userEvent.type(screen.getByLabelText('SMTP Host'), 'smtp.example.com{Enter}')
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(updateNotifyConfig).toHaveBeenCalledWith({ smtp_host: 'smtp.example.com' })
    expect(updatePreferences).not.toHaveBeenCalled()
  })

  it('throws the changes away on Cancel, without asking', async () => {
    const { updateNotifyConfig, onclose } = await setup({}, 'notifications')
    await userEvent.type(screen.getByLabelText('SMTP Host'), 'smtp.example.com')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(updateNotifyConfig).not.toHaveBeenCalled()
  })

  it('stays open and says which settings could not be saved', async () => {
    const { onclose } = await setup({ server: { updateNotifyConfig: async () => Promise.reject(new Error('disk full')) } }, 'notifications')
    await userEvent.type(screen.getByLabelText('SMTP Host'), 'smtp.example.com')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(toasts.items.at(-1)?.message).toBe("Couldn't save the notification delivery settings: disk full. Everything else was saved."))
    expect(onclose).not.toHaveBeenCalled()
    expect(screen.getByLabelText('SMTP Host')).toHaveValue('smtp.example.com')
  })

  it('shows a section that could not be read as a failure in place of its fields, and reads it again', async () => {
    const getNotifyConfig = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(notifyConfig)
    await setup({ server: { getNotifyConfig } }, 'notifications')
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load the notification delivery settings. Nothing here will be saved until it loads.")
    expect(screen.getByRole('alert')).toHaveTextContent('offline')
    expect(screen.queryByLabelText('SMTP Host')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText('SMTP Host')).toHaveValue('')
  })

  it('opens a tab on its first section, the others folded to how they are set, a change not saved yet among it', async () => {
    await setup({}, 'notifications')
    expect(screen.getByRole('button', { name: 'Email (SMTP)' })).toHaveAttribute('aria-expanded', 'true')
    const webhook = screen.getByRole('button', { name: 'Webhook' })
    expect(webhook).toHaveAccessibleDescription('Not set up')
    expect(screen.queryByLabelText('Webhook URL')).toBeNull()
    await userEvent.click(webhook)
    await userEvent.type(screen.getByLabelText('Webhook URL'), 'https://x.test')
    await userEvent.click(webhook)
    expect(webhook).toHaveAccessibleDescription('https://x.test')
  })

  it('opens one section at a time, or any number, or all of them', async () => {
    await setup({}, 'notifications')
    const open = () => ['Email (SMTP)', 'Webhook', 'Due Date Notifications'].filter((name) => screen.getByRole('button', { name }).getAttribute('aria-expanded') === 'true')
    expect(open()).toEqual(['Email (SMTP)'])
    await unfold('Webhook')
    expect(open()).toEqual(['Webhook'])
    await userEvent.click(screen.getByRole('button', { name: 'One open at a time' }))
    await unfold('Email (SMTP)')
    expect(open()).toEqual(['Email (SMTP)', 'Webhook'])
    await userEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    expect(open()).toHaveLength(3)
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(open()).toEqual([])
    await userEvent.click(screen.getByRole('button', { name: 'One open at a time' }))
    await userEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    expect(screen.getByRole('button', { name: 'One open at a time' })).toHaveAttribute('aria-pressed', 'false')
  })

  it('has no fold controls where there is nothing to fold, or while searching', async () => {
    await setup({}, 'servers')
    expect(screen.queryByRole('toolbar', { name: 'All sections' })).toBeNull()
    await userEvent.click(screen.getByRole('tab', { name: 'Notifications' }))
    expect(screen.getByRole('toolbar', { name: 'All sections' })).toBeInTheDocument()
    await userEvent.type(screen.getByRole('textbox', { name: 'Search settings…' }), 'smtp')
    expect(screen.queryByRole('toolbar', { name: 'All sections' })).toBeNull()
  })
})
