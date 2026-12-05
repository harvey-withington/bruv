import { beforeEach, describe, expect, it, vi } from 'vitest'
import { llmConfig, loadedForm } from '../components/settingsFixtures'
import { devicePreferences } from './devicePreferences.svelte'
import { changedFields } from './settingsForm.svelte'
import { sidebarLayout } from './sidebarLayout.svelte'
import { theme } from './theme.svelte'

beforeEach(() => {
  sidebarLayout.reset()
  theme.set('system')
  devicePreferences.value = null
})

describe('changedFields', () => {
  it('lists only what differs', () => {
    expect(changedFields({ a: 1, b: ['x'], c: 'same' }, { a: 2, b: ['x', 'y'], c: 'same' })).toEqual({ a: 2, b: ['x', 'y'] })
    expect(changedFields({ a: 1 }, { a: 1 })).toEqual({})
  })
})

describe('SettingsForm', () => {
  it('reads every section, and has none for the device where there is no shell', async () => {
    const { form } = await loadedForm()
    expect(form.loading).toBe(false)
    expect(form.preferences.draft?.default_category_name).toBe('Ideas')
    expect(form.profile.draft?.display_name).toBe('Harvey')
    expect(form.ui.state).toBe('absent')
    expect(form.ui.draft).toBeNull()
  })

  it('saves only the sections that changed, and only the fields that did', async () => {
    const { form, updatePreferences, updateNotifyConfig, updateProfile } = await loadedForm()
    form.profile.draft!.display_name = 'Harv'
    form.profile.draft!.expertise.push('Svelte')
    expect(form.profile.dirty).toBe(true)
    expect(await form.save()).toEqual([])
    expect(updateProfile).toHaveBeenCalledWith({ display_name: 'Harv', expertise: ['Go', 'Svelte'] })
    expect(updatePreferences).not.toHaveBeenCalled()
    expect(updateNotifyConfig).not.toHaveBeenCalled()
    expect(form.profile.dirty).toBe(false)
  })

  it('never saves a section that could not be read, and reads it again when asked', async () => {
    const getProfile = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ display_name: 'Harvey', role: '', bio: '', expertise: [], avatar_url: '' })
    const { form, updateProfile } = await loadedForm({ server: { getProfile } })
    expect(form.profile.state).toBe('error')
    expect(form.profile.error).toBe('offline')
    expect(await form.save()).toEqual([])
    expect(updateProfile).not.toHaveBeenCalled()
    await form.profile.load()
    expect(form.profile.state).toBe('ready')
  })

  it('names the sections that could not be saved, and keeps their changes', async () => {
    const { form, updateNotifyConfig } = await loadedForm({ server: { updatePreferences: async () => Promise.reject(new Error('disk full')) } })
    form.preferences.draft!.default_category_name = 'Backlog'
    form.notify.draft!.smtp_host = 'smtp.example.com'
    expect(await form.save()).toEqual([{ nameKey: 'settings.section.preferences', error: 'disk full' }])
    expect(updateNotifyConfig).toHaveBeenCalledWith({ smtp_host: 'smtp.example.com' })
    expect(form.preferences.draft?.default_category_name).toBe('Backlog')
    expect(form.preferences.dirty).toBe(true)
    expect(form.saving).toBe(false)
  })

  it('applies the sidebar width on save, and keeps it and the theme with the shell', async () => {
    const { form, updateUIPreferences } = await loadedForm({}, true)
    theme.set('light')
    form.sidebarWidth = 300
    form.ui.draft!.inbox_activity_limit = 40
    expect(sidebarLayout.width).toBe(260)
    expect(await form.save()).toEqual([])
    expect(sidebarLayout.width).toBe(300)
    expect(updateUIPreferences).toHaveBeenCalledWith({ theme: 'light', sidebar_width: 300, inbox_activity_limit: 40 })
    expect(devicePreferences.activityLimit).toBe(40)
  })

  it('takes settings changed on another device, unless that section is being edited', async () => {
    const getPreferences = vi.fn(async () => ({ default_category_name: 'Ideas', trello_api_key: '', trello_api_token: '', due_date_notify: true, due_date_thresholds: [], due_date_channels: 'in-app', updates: 'auto' }))
    const { form } = await loadedForm({ server: { getPreferences } })
    form.changedElsewhere('preferences')
    await vi.waitFor(() => expect(getPreferences).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(form.preferences.state).toBe('ready'))
    form.preferences.draft!.default_category_name = 'Mine'
    form.changedElsewhere('preferences')
    form.changedElsewhere('notify_config')
    expect(getPreferences).toHaveBeenCalledTimes(2)
  })

  it('reads the AI behaviour again when it changes elsewhere, and leaves what a tab keeps for itself alone', async () => {
    const getLLMConfig = vi.fn(async () => llmConfig)
    const { form } = await loadedForm({ server: { getLLMConfig } })
    form.changedElsewhere('llm_accounts')
    form.changedElsewhere('llm_routing')
    expect(getLLMConfig).toHaveBeenCalledTimes(1)
    form.changedElsewhere('llm_config')
    await vi.waitFor(() => expect(getLLMConfig).toHaveBeenCalledTimes(2))
  })
})
