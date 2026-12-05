import { beforeEach, describe, expect, it, vi } from 'vitest'
import { llmConfig, loadedForm } from '../components/settingsFixtures'
import { captureVault, prefs as capturePrefs, preview } from './capture/fixtures'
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
    expect(form.ai.accounts).toHaveLength(2)
    expect(form.ui.state).toBe('absent')
    expect(form.ui.draft).toBeNull()
    expect(form.capture.state).toBe('absent')
    expect(form.slideTemplates.state).toBe('absent')
  })

  it('saves only the sections that changed, and only the fields that did', async () => {
    const { form, updatePreferences, updateNotifyConfig, updateLLMRouting } = await loadedForm()
    form.preferences.draft!.default_category_name = 'Backlog'
    form.preferences.draft!.due_date_thresholds.push('overdue')
    expect(form.preferences.dirty).toBe(true)
    expect(await form.save()).toEqual([])
    expect(updatePreferences).toHaveBeenCalledWith({ default_category_name: 'Backlog', due_date_thresholds: ['24h', '1h', '0', 'overdue'] })
    expect(updateNotifyConfig).not.toHaveBeenCalled()
    expect(updateLLMRouting).not.toHaveBeenCalled()
    expect(form.preferences.dirty).toBe(false)
  })

  it('never saves a section that could not be read, and reads it again when asked', async () => {
    const getNotifyConfig = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ system_enabled: true, smtp_port: 587, smtp_tls: true })
    const { form, updateNotifyConfig } = await loadedForm({ server: { getNotifyConfig } })
    expect(form.notify.state).toBe('error')
    expect(form.notify.error).toBe('offline')
    expect(await form.save()).toEqual([])
    expect(updateNotifyConfig).not.toHaveBeenCalled()
    await form.notify.load()
    expect(form.notify.state).toBe('ready')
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

  it('reads the AI behaviour again when it changes elsewhere, and the providers and routing when they do', async () => {
    const getLLMConfig = vi.fn(async () => llmConfig)
    const { form } = await loadedForm({ server: { getLLMConfig } })
    form.changedElsewhere('llm_accounts')
    form.changedElsewhere('llm_routing')
    expect(getLLMConfig).toHaveBeenCalledTimes(1)
    form.changedElsewhere('llm_config')
    await vi.waitFor(() => expect(getLLMConfig).toHaveBeenCalledTimes(2))
  })

  it('saves the AI providers and models with the rest, and names them when they could not be saved', async () => {
    const { form, updateLLMRouting } = await loadedForm()
    form.ai.setDefault('model:m-llama')
    updateLLMRouting.mockRejectedValueOnce(new Error('busy'))
    expect(await form.save()).toEqual([{ nameKey: 'settings.section.ai', error: 'busy' }])
    expect(await form.save()).toEqual([])
    expect(updateLLMRouting).toHaveBeenLastCalledWith(expect.objectContaining({ default: 'model:m-llama' }))
  })

  it('reads and saves the open vault’s capture settings, keeping what another device changed in the other fields', async () => {
    const made = captureVault(preview())
    const { form } = await loadedForm({}, false, made.vault)
    expect(form.capture.draft).toEqual(capturePrefs())
    form.capture.draft!.imageMode = 'first'
    made.held.prefs = capturePrefs({ askMode: 'never' })
    await made.vault.captures.loadPrefs()
    expect(await form.save()).toEqual([])
    expect(made.updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(capturePrefs({ imageMode: 'first', askMode: 'never' }))
  })
})
