import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { LLMConfig } from '../../lib/api/contract.gen'
import { PROVIDER_TERMS, providerTermsKeys } from '../../lib/llm/terms'
import { llmConfig, loadedForm } from '../settingsFixtures'
import AgentEngineSettings from './AgentEngineSettings.svelte'

async function setup(agentsOnCLI = false): Promise<LLMConfig> {
  const { form } = await loadedForm({ server: { getLLMConfig: async () => ({ ...llmConfig, agents_on_cli: agentsOnCLI }) } })
  const llm = form.llm.draft!
  render(AgentEngineSettings, { llm })
  return llm
}

describe('AgentEngineSettings', () => {
  it('keeps agents on API keys until CLIs are chosen, then lets each agent choose one', async () => {
    const llm = await setup()
    const select = screen.getByLabelText('Agents run on')
    expect(select).toHaveDisplayValue('API keys, on the AI accounts above')
    expect(screen.getByText(/Choose CLIs here to add the CLIs on the server/)).toBeInTheDocument()

    await userEvent.selectOptions(select, 'API keys, or a CLI where an agent is set to one')
    expect(llm.agents_on_cli).toBe(true)
    expect(screen.getByText(/An agent on a CLI runs one unattended turn on it/)).toBeInTheDocument()
  })

  it("warns of the providers' terms, each line dated to the release", async () => {
    await setup(true)
    expect(screen.getByRole('note')).toHaveTextContent("which its provider's terms may not allow")
    expect(screen.getByText(/When this version of BRUV was released \(checked December 2026\), Anthropic's terms/)).toBeInTheDocument()
    expect(screen.getByText(/checked December 2026\), Google's Antigravity terms let another program run the official Antigravity CLI/)).toBeInTheDocument()
  })

  it("lists every provider's line", () => {
    expect(providerTermsKeys()).toEqual(Object.values(PROVIDER_TERMS))
  })
})
