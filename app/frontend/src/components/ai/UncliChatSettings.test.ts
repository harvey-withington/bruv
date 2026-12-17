import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { UIPreferences, UncliProvider } from '../../lib/api/contract.gen'
import { loadedForm, uiPreferences } from '../settingsFixtures'
import UncliChatSettings from './UncliChatSettings.svelte'

const providers: UncliProvider[] = [
  { id: 'claude', name: 'Claude Code', ready: true, models: [{ id: 'opus', label: 'Opus' }], default_model: 'opus' },
  { id: 'codex', name: 'Codex', ready: false, reason: "Codex isn't installed", models: [] },
]

async function setup(prefs: Partial<UIPreferences> = {}, list = vi.fn(async () => providers)) {
  const { form } = await loadedForm({ shell: { getUIPreferences: async () => ({ ...uiPreferences, ...prefs }), listLocalUncliProviders: list } })
  const ui = form.ui.draft!
  render(UncliChatSettings, { ui, shell: form.shell })
  return { ui, list }
}

describe('UncliChatSettings', () => {
  it("chooses what this device's chats run on, and reads the CLIs only once UNCLI is chosen", async () => {
    const { ui, list } = await setup()
    expect(screen.getByLabelText('Chats run on')).toHaveDisplayValue("BRUV's own engine")
    expect(list).not.toHaveBeenCalled()
    await userEvent.selectOptions(screen.getByLabelText('Chats run on'), 'A CLI on this computer, through UNCLI')
    expect(ui.chat_engine).toBe('uncli')
    expect(await screen.findByLabelText('New chats open on')).toHaveDisplayValue("UNCLI's default")
    expect(list).toHaveBeenCalledOnce()
  })

  it('offers each CLI and its models, one that cannot run now listed but not chosen', async () => {
    const { ui } = await setup({ chat_engine: 'uncli' })
    const pick = await screen.findByLabelText('New chats open on')
    expect(screen.getByRole('option', { name: 'Codex · its own choice of model' })).toBeDisabled()
    await userEvent.selectOptions(pick, 'Claude Code · Opus')
    expect(ui.uncli_runs_on).toEqual({ provider: 'claude', model: 'opus' })
    await userEvent.selectOptions(pick, 'Claude Code · its default (Opus)')
    expect(ui.uncli_runs_on).toEqual({ provider: 'claude', model: '' })
  })

  it("says when the CLIs can't be listed", async () => {
    await setup({ chat_engine: 'uncli' }, vi.fn(() => Promise.reject(new Error('no answer'))))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't list this computer's CLIs: no answer")
  })

  it('stays in sight in a browser, off, saying where it can be set', () => {
    render(UncliChatSettings, { ui: null, shell: null })
    expect(screen.getByLabelText('Chats run on')).toBeDisabled()
    expect(screen.getByText('Only in the desktop app, which keeps this setting for each device.')).toBeInTheDocument()
  })
})
