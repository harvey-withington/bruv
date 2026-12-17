import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ServerUncli, UncliProvider } from '../../lib/api/contract.gen'
import { llmConfig, loadedForm } from '../settingsFixtures'
import ServerUncliSettings from './ServerUncliSettings.svelte'

const providers: UncliProvider[] = [{ id: 'claude', name: 'Claude Code', ready: false, reason: "Claude Code isn't installed", models: [{ id: 'opus', label: 'Opus' }] }]
const reach = { url: 'http://ripped:9870/uncli', token: 'phone' }

async function setup(engine: 'builtin' | 'uncli', status: ServerUncli = { offered: true, ready: true }, clis = providers) {
  const getUncli = vi.fn(async () => status)
  const listUncliProviders = vi.fn(async () => clis)
  const { form } = await loadedForm({ server: { getLLMConfig: async () => ({ ...llmConfig, chat_engine: engine }), getUncli, listUncliProviders } })
  const llm = form.llm.draft!
  render(ServerUncliSettings, { llm, saved: form.llm.loaded, server: form.server, reach })
  return { llm, getUncli, listUncliProviders }
}

describe('ServerUncliSettings', () => {
  it("chooses what phones and browsers chat through, warning that they share the server's sign-in", async () => {
    const { llm, getUncli } = await setup('builtin')
    expect(screen.getByLabelText('Devices without a CLI chat through')).toHaveDisplayValue("BRUV's own engine")
    expect(getUncli).not.toHaveBeenCalled()
    await userEvent.selectOptions(screen.getByLabelText('Devices without a CLI chat through'), "The server's CLIs, through UNCLI")
    expect(llm.chat_engine).toBe('uncli')
    expect(screen.getByRole('note')).toHaveTextContent("signed in with that computer's accounts")
    await vi.waitFor(() => expect(getUncli).toHaveBeenCalledOnce())
  })

  it("lists the server's CLIs, set up from here once the choice is saved", async () => {
    await setup('uncli')
    const clis = await screen.findByRole('list', { name: 'CLIs' })
    expect(clis).toHaveTextContent("Claude Code isn't installed")
    expect(screen.getByRole('button', { name: 'Set up' })).toBeEnabled()
  })

  it("chooses the CLI and model the server's new chats open on", async () => {
    const { llm } = await setup('uncli', { offered: true, ready: true }, [{ ...providers[0]!, ready: true, reason: undefined }])
    await userEvent.selectOptions(await screen.findByLabelText('New chats open on'), 'Claude Code · Opus')
    expect(llm.uncli_runs_on).toEqual({ provider: 'claude', model: 'opus' })
  })

  it("keeps Set up off, saying why, until the choice is saved", async () => {
    await setup('uncli', { offered: false, ready: true })
    expect(await screen.findByRole('button', { name: 'Set up' })).toBeDisabled()
    expect(screen.getByText(/Save the choice above first/)).toBeInTheDocument()
  })

  it("says why the server's UNCLI can't run", async () => {
    await setup('uncli', { offered: true, ready: false, reason: 'service_account', account: 'LocalSystem' })
    expect(await screen.findByRole('alert')).toHaveTextContent("UNCLI won't run as Windows' LocalSystem account")
    expect(screen.queryByRole('list', { name: 'CLIs' })).toBeNull()
  })

  it('says when it failed to start', async () => {
    await setup('uncli', { offered: true, ready: false, reason: 'failed', detail: 'folder locked' })
    expect(await screen.findByRole('alert')).toHaveTextContent("The server's UNCLI couldn't start (folder locked).")
  })
})
