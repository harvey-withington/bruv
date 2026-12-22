import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { LocalUncli, UIPreferences, UncliProvider } from '../../lib/api/contract.gen'
import { loadedForm, uiPreferences } from '../settingsFixtures'
import UncliChatSettings from './UncliChatSettings.svelte'

const providers: UncliProvider[] = [
  { id: 'claude', name: 'Claude Code', ready: true, models: [{ id: 'opus', label: 'Opus' }], default_model: 'opus' },
  { id: 'codex', name: 'Codex', ready: false, reason: "Codex isn't installed", models: [] },
]
const local: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }

async function setup(prefs: Partial<UIPreferences> = {}, list = vi.fn(async () => providers), serverShares: boolean | null = true) {
  const { form } = await loadedForm({ shell: { getUIPreferences: async () => ({ ...uiPreferences, ...prefs }), listLocalUncliProviders: list, getLocalUncli: async () => local } })
  const ui = form.ui.draft!
  render(UncliChatSettings, { ui, shell: form.shell, serverShares })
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

  it('lists the CLIs, each ready or why not', async () => {
    await setup({ chat_engine: 'uncli' })
    const clis = await screen.findByRole('list', { name: 'CLIs' })
    expect(clis).toHaveTextContent('Claude Code')
    expect(clis).toHaveTextContent('Ready')
    expect(clis).toHaveTextContent("Codex isn't installed")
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

  it("chooses the server's CLIs, without reading this computer's", async () => {
    const { ui, list } = await setup()
    await userEvent.selectOptions(screen.getByLabelText('Chats run on'), 'A CLI on the server, through its UNCLI')
    expect(ui.chat_engine).toBe('server')
    expect(screen.getByText(/drive a CLI on the computer of the server this window shows/)).toBeInTheDocument()
    expect(screen.queryByRole('note')).toBeNull()
    expect(list).not.toHaveBeenCalled()
  })

  it("says where to share the server's CLIs when it doesn't yet", async () => {
    await setup({ chat_engine: 'server' }, undefined, false)
    expect(screen.getByRole('note')).toHaveTextContent("This server doesn't share its CLIs yet")
  })

  it('says in a browser that its chats go through the server', () => {
    render(UncliChatSettings, { ui: null, shell: null, serverShares: null })
    expect(screen.queryByLabelText('Chats run on')).toBeNull()
    expect(screen.getByText(/This device has no CLI of its own/)).toBeInTheDocument()
  })
})
