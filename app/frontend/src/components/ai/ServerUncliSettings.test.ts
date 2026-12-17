import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ServerUncli } from '../../lib/api/contract.gen'
import { llmConfig, loadedForm } from '../settingsFixtures'
import ServerUncliSettings from './ServerUncliSettings.svelte'

async function setup(engine: 'builtin' | 'uncli', status: ServerUncli = { offered: true, ready: true }) {
  const getUncli = vi.fn(async () => status)
  const { form } = await loadedForm({ server: { getLLMConfig: async () => ({ ...llmConfig, chat_engine: engine }), getUncli } })
  const llm = form.llm.draft!
  render(ServerUncliSettings, { llm, server: form.server })
  return { llm, getUncli }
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
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it("says why the server's UNCLI can't run", async () => {
    await setup('uncli', { offered: true, ready: false, reason: 'service_account', account: 'LocalSystem' })
    expect(await screen.findByRole('alert')).toHaveTextContent("UNCLI won't run as Windows' LocalSystem account")
  })

  it('says when it failed to start', async () => {
    await setup('uncli', { offered: true, ready: false, reason: 'failed', detail: 'folder locked' })
    expect(await screen.findByRole('alert')).toHaveTextContent("The server's UNCLI couldn't start (folder locked).")
  })
})
