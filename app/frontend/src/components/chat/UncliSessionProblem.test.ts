import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { UncliProvider } from '../../lib/api/contract.gen'
import type { UncliPlace } from '../../lib/chat/engine.svelte'
import UncliSessionProblem from './UncliSessionProblem.svelte'

vi.mock('../../lib/chat/uncliSetup.svelte', async (original) => {
  const { mockBackend } = await import('@goodegg/uncli-client/mock')
  return { ...(await original<typeof import('../../lib/chat/uncliSetup.svelte')>()), setupBackend: () => mockBackend() }
})

const claude: UncliProvider = { id: 'claude', name: 'Claude Code', ready: true, models: [], board_tools: true }
const antigravity: UncliProvider = { id: 'antigravity', name: 'Antigravity CLI', ready: false, reason: "Antigravity CLI isn't installed", models: [], board_tools: true }

function setup(listProviders: () => Promise<UncliProvider[]>, provider = 'antigravity') {
  const place: UncliPlace = { host: 'server', url: 'http://ripped:9870/uncli', token: 'phone', getChat: async () => '', setChat: async () => {}, listProviders }
  const onretry = vi.fn()
  render(UncliSessionProblem, { error: "Couldn't open the chat's session: no", place, runsOn: provider ? { provider, model: '' } : null, computer: 'RIPPED', onretry })
  return onretry
}

describe('UncliSessionProblem', () => {
  it("says the chat's CLI needs setting up, and where, sets it up there, then opens the chat again", async () => {
    const onretry = setup(async () => [claude, antigravity])
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }))
    expect(screen.getByRole('alert')).toHaveTextContent("Antigravity CLI needs setting up on RIPPED: Antigravity CLI isn't installed.")
    expect(screen.getByRole('dialog', { name: 'Set up Antigravity CLI on RIPPED' })).toBeInTheDocument()
    expect(onretry).not.toHaveBeenCalled()
    await userEvent.keyboard('{Escape}')
    expect(onretry).toHaveBeenCalledOnce()
  })

  it.each([
    ['its CLI is ready', async () => [claude, antigravity], 'claude'],
    ["the default CLI is ready", async () => [claude, antigravity], ''],
    ["the CLIs can't be listed", () => Promise.reject(new Error('no answer')), 'antigravity'],
  ])('says what went wrong, with only Try again, when %s', async (_, list, provider) => {
    const onretry = setup(vi.fn(list), provider)
    await Promise.resolve()
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't open the chat's session: no")
    expect(screen.queryByRole('button', { name: 'Set up' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(onretry).toHaveBeenCalledOnce()
  })
})
