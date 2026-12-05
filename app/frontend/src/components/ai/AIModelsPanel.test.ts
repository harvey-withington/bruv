import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LLMAccount, ServerApi } from '../../lib/api/contract.gen'
import { claude, llmBackend, local } from '../../lib/llm/fixtures'
import { session } from '../../lib/session.svelte'
import { toasts } from '../../lib/toast.svelte'
import AIModelsPanel from './AIModelsPanel.svelte'

async function start(server: Partial<ServerApi> = {}, visible?: (key: string) => boolean) {
  const made = llmBackend(server)
  await session.start(made.backend)
  render(AIModelsPanel, visible ? { visible } : {})
  return made
}

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('AIModelsPanel', () => {
  it('shows the providers, what each kind of work uses, and the routers', async () => {
    await start()
    expect(await screen.findByRole('region', { name: 'Providers' })).toHaveTextContent('Work Claude')
    expect(screen.getByRole('region', { name: 'Use For' })).toHaveTextContent('Card chat')
    expect(screen.getByRole('region', { name: 'Routers' })).toHaveTextContent('Everyday')
    expect(screen.getByText('A router picks a model for each request by how complex it looks. Choose one anywhere you choose a model.')).toBeInTheDocument()
    expect(screen.queryByText(/kept in its data folder/)).toBeNull()
  })

  it('says that keys are kept in the data folder, when that is so', async () => {
    await start({ getLLMStatus: async () => ({ configured: false, key_storage: 'file' }) })
    expect(await screen.findByText('This server has no keychain it can use, so API keys are kept in its data folder.')).toBeInTheDocument()
  })

  it('shows only the sections the search leaves on show', async () => {
    await start({}, (key) => key === 'routers')
    expect(await screen.findByRole('region', { name: 'Routers' })).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Providers' })).toBeNull()
    expect(screen.queryByRole('region', { name: 'Use For' })).toBeNull()
  })

  it('says why it could not load, and loads on Try again', async () => {
    const listLLMAccounts = vi.fn<() => Promise<LLMAccount[]>>().mockRejectedValueOnce(new Error('disk full')).mockResolvedValue([claude])
    await start({ listLLMAccounts })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the AI providers and models: disk full")
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Work Claude')).toBeInTheDocument()
  })

  it('reads again when another device changes the providers or the routing', async () => {
    const listLLMAccounts = vi.fn(async () => [claude, local])
    const { backend } = await start({ listLLMAccounts })
    await screen.findByText('Work Claude')
    listLLMAccounts.mockResolvedValue([{ ...claude, label: 'Home Claude' }, local])
    backend.serverFeed.emit('settings.changed', { kind: 'llm_accounts' })
    expect(await screen.findByText('Home Claude')).toBeInTheDocument()
    await waitFor(() => expect(listLLMAccounts).toHaveBeenCalledTimes(2))
  })
})
