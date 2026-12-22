import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { PROVIDER_TERMS, providerTermsKeys } from '../../lib/llm/terms'
import AgentEngineSettings from './AgentEngineSettings.svelte'

describe('AgentEngineSettings', () => {
  it('keeps agents on API keys, the CLI choice in sight but not to be had yet, whatever chats use', () => {
    render(AgentEngineSettings)
    expect(screen.getByText(/Chats use the CLI chosen above; agents can't yet/)).toBeInTheDocument()
    const select = screen.getByLabelText('Agents run on')
    expect(select).toBeDisabled()
    expect(select).toHaveDisplayValue('API keys, on the AI accounts above')
    expect(screen.getByRole('option', { name: "A CLI's subscription, through UNCLI (not yet)" })).toBeDisabled()
  })

  it("warns of the providers' terms, each line dated to the release", () => {
    render(AgentEngineSettings)
    expect(screen.getByRole('note')).toHaveTextContent("which its provider's terms may not allow")
    expect(screen.getByText(/When this version of BRUV was released \(checked December 2026\), Anthropic's terms/)).toBeInTheDocument()
    expect(screen.getByText(/checked December 2026\), Google's Antigravity terms let another program run the official Antigravity CLI/)).toBeInTheDocument()
  })

  it("lists every provider's line", () => {
    expect(providerTermsKeys()).toEqual(Object.values(PROVIDER_TERMS))
  })
})
