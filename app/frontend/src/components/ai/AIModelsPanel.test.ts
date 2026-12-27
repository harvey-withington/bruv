import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import type { ServerApi } from '../../lib/api/contract.gen'
import { loadedLLM } from '../../lib/llm/fixtures'
import AIModelsPanel from './AIModelsPanel.svelte'

async function setup(server: Partial<ServerApi> = {}, visible?: (key: string) => boolean) {
  const made = await loadedLLM(server)
  render(AIModelsPanel, visible ? { llm: made.llm, visible } : { llm: made.llm })
  return made
}

describe('AIModelsPanel', () => {
  it('shows the providers, what each kind of work uses, and the routers', async () => {
    await setup()
    expect(screen.getByRole('region', { name: 'API providers' })).toHaveTextContent('Work Claude')
    expect(screen.getByRole('region', { name: 'Use For' })).toHaveTextContent('Card chat')
    expect(screen.getByRole('region', { name: 'Routers' })).toHaveTextContent('Everyday')
    expect(screen.getByText('A router picks a model for each request by how complex it looks. Choose one anywhere you choose a model.')).toBeInTheDocument()
    expect(screen.queryByText(/kept in its data folder/)).toBeNull()
  })

  it('says that keys are kept in the data folder, when that is so', async () => {
    await setup({ getLLMStatus: async () => ({ configured: false, key_storage: 'file' }) })
    expect(screen.getByText('the server has no keychain BRUV can use, so API keys are kept in its data folder.')).toBeInTheDocument()
  })

  it('shows only the sections the search leaves on show', async () => {
    await setup({}, (key) => key === 'routers')
    expect(screen.getByRole('region', { name: 'Routers' })).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'API providers' })).toBeNull()
    expect(screen.queryByRole('region', { name: 'Use For' })).toBeNull()
  })
})
