import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { LLMRouter, ServerApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { loadedLLM } from '../../lib/llm/fixtures'
import { toasts } from '../../lib/toast.svelte'
import LLMRouters from './LLMRouters.svelte'

async function setup(server: Partial<ServerApi> = {}) {
  const made = await loadedLLM(server)
  render(LLMRouters, { llm: made.llm })
  return made
}
const draft = async (name: string): Promise<LLMRouter> => ({ id: 'r-new', name, kind: 'rules', rules: [{ id: 'n1', bands: ['low'], target: 'tier:fast' }], fallback: 'tier:balanced', thresholds: { medium: 30, high: 60 } })

beforeEach(() => {
  toasts.items = []
})

describe('LLMRouters', () => {
  it('lists the routers with how many rules each has, and opens one to edit it', async () => {
    const { llm, updateLLMRouting } = await setup()
    const toggle = screen.getByRole('button', { name: /^Everyday/ })
    expect(toggle).toHaveTextContent('Rules: 2')
    expect(screen.queryByLabelText('Fallback')).toBeNull()
    await userEvent.click(toggle)
    await userEvent.selectOptions(screen.getByLabelText('Fallback'), 'Fast tier')
    expect(llm.routing.routers[0]!.fallback).toBe('tier:fast')
    expect(updateLLMRouting).not.toHaveBeenCalled()
  })

  it("adds a router with the server's starter rules and opens it", async () => {
    const { llm } = await setup({ getLLMRouterDraft: draft })
    await userEvent.click(screen.getByRole('button', { name: 'Add router' }))
    expect(await screen.findByLabelText('Name')).toHaveValue('Router 2')
    expect(llm.routing.routers.map((router) => router.id)).toEqual(['r-auto', 'r-new'])
  })

  it('says a router could not be added', async () => {
    await setup({ getLLMRouterDraft: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('button', { name: 'Add router' }))
    await waitFor(() => expect(toasts.items[0]?.message).toBe("Couldn't add a router: offline"))
  })

  it('deletes a router only once confirmed', async () => {
    const { llm } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Delete Everyday' }))
    expect(confirmState.pending).toMatchObject({ title: 'Delete the router Everyday?' })
    confirmState.answer(false)
    await Promise.resolve()
    expect(llm.routing.routers).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Delete Everyday' }))
    confirmState.answer(true)
    await waitFor(() => expect(screen.getByText('No routers yet.')).toBeInTheDocument())
    expect(llm.routing.tasks).toEqual({})
  })

  it('cannot add a router with no models, and says what is missing', async () => {
    await setup({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    expect(screen.getByRole('button', { name: 'Add router' })).toBeDisabled()
    expect(screen.getByText(/Add a model to a provider first/)).toBeInTheDocument()
  })

  it("says chats on a CLI don't need one", async () => {
    const { llm } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    render(LLMRouters, { llm, cliChats: 'This app: A CLI on DEVIANT' })
    expect(screen.getByText(/Chats on a CLI don't need one \(This app: A CLI on DEVIANT\)/)).toBeInTheDocument()
  })
})
