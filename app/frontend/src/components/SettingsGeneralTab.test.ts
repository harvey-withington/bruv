import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { fireEvent } from '@testing-library/svelte'
import { beforeEach, describe, expect, it } from 'vitest'
import { ENTER_KEY_KEY, enterKey } from '../lib/chat/enterKey.svelte'
import { sidebarLayout } from '../lib/sidebarLayout.svelte'
import { theme } from '../lib/theme.svelte'
import { loadedForm } from './settingsFixtures'
import SettingsGeneralTab from './SettingsGeneralTab.svelte'

beforeEach(() => {
  sidebarLayout.reset()
  theme.set('system')
  localStorage.removeItem(ENTER_KEY_KEY)
  enterKey.reload()
})

describe('SettingsGeneralTab', () => {
  it('changes the theme at once', async () => {
    const { form } = await loadedForm()
    render(SettingsGeneralTab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Theme'), 'Light')
    expect(theme.choice).toBe('light')
    expect(document.documentElement.dataset.theme).toBe('light')
  })

  it('chooses what Enter does in the message box, at once, on this device: it sends unless chosen otherwise', async () => {
    const { form } = await loadedForm()
    render(SettingsGeneralTab, { form })
    const choice = screen.getByLabelText('Enter in the message box')
    expect(choice).toHaveDisplayValue('Sends (Shift+Enter for a new line)')
    expect(choice).toBeEnabled()
    await userEvent.selectOptions(choice, 'Starts a new line (Ctrl+Enter sends)')
    expect(enterKey.choice).toBe('newline')
    expect(localStorage.getItem(ENTER_KEY_KEY)).toBe('newline')
  })

  it('edits the sidebar width and the default category in the working copy only', async () => {
    const { form, updatePreferences } = await loadedForm()
    render(SettingsGeneralTab, { form })
    await fireEvent.input(screen.getByLabelText('Sidebar Width'), { target: { value: '320' } })
    expect(form.sidebarWidth).toBe(320)
    expect(screen.getByText('320px')).toBeInTheDocument()
    expect(sidebarLayout.width).toBe(260)
    const category = screen.getByLabelText('Default category name')
    expect(category).toHaveValue('Ideas')
    await userEvent.clear(category)
    await userEvent.type(category, 'Backlog')
    expect(form.preferences.draft?.default_category_name).toBe('Backlog')
    expect(updatePreferences).not.toHaveBeenCalled()
  })

  it('chooses what the server does about a newer BRUV', async () => {
    const { form, updatePreferences } = await loadedForm()
    render(SettingsGeneralTab, { form })
    const choice = screen.getByLabelText('Updates')
    expect(choice).toHaveValue('auto')
    await userEvent.selectOptions(choice, "Say when there's one, and I'll install it")
    expect(form.preferences.draft?.updates).toBe('notify')
    expect(updatePreferences).not.toHaveBeenCalled()
  })

  it('keeps the Inbox limits visible but off in a browser, saying where they work', async () => {
    const { form } = await loadedForm()
    render(SettingsGeneralTab, { form })
    expect(screen.getByLabelText('Recently Updated — card limit')).toBeDisabled()
    expect(screen.getByLabelText('Activity feed — entry limit')).toBeDisabled()
    expect(screen.getByLabelText('Local server port')).toBeDisabled()
    expect(screen.getByLabelText('Category type badges')).toBeDisabled()
    expect(screen.getAllByText('Only in the desktop app, which keeps this setting for each device.')).toHaveLength(4)
  })

  it('pins the port the desktop app serves on', async () => {
    const { form } = await loadedForm({}, true)
    render(SettingsGeneralTab, { form })
    const port = screen.getByLabelText('Local server port')
    await userEvent.clear(port)
    await userEvent.type(port, '9875')
    expect(form.ui.draft?.local_server_port).toBe(9875)
  })

  it('edits the Inbox limits in the desktop app', async () => {
    const { form } = await loadedForm({}, true)
    render(SettingsGeneralTab, { form })
    const limit = screen.getByLabelText('Recently Updated — card limit')
    expect(limit).toHaveValue(21)
    await userEvent.clear(limit)
    await userEvent.type(limit, '8')
    expect(form.ui.draft?.inbox_recent_cards_limit).toBe(8)
  })

  it('chooses how a category shows the card types it takes, as 1.0 did', async () => {
    const { form } = await loadedForm({}, true)
    render(SettingsGeneralTab, { form })
    const badges = screen.getByLabelText('Category type badges')
    await userEvent.selectOptions(badges, 'Hidden')
    expect(form.ui.draft?.type_badge_display).toBe('hidden')
  })

  it('shows only the fields the search leaves on show', async () => {
    const { form } = await loadedForm({}, true)
    render(SettingsGeneralTab, { form, visible: (key: string) => key === 'theme' })
    expect(screen.getByLabelText('Theme')).toBeInTheDocument()
    expect(screen.queryByLabelText('Local server port')).toBeNull()
  })
})
