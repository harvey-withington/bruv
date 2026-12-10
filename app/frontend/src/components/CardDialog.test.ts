import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend, type Stubs } from '../lib/api/mock'
import type { Card } from '../lib/api/contract.gen'
import { agentScreens } from '../lib/agents/dialog.svelte'
import { agentVault } from '../lib/agents/fixtures'
import { confirmState } from '../lib/confirm.svelte'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault, offlineVault } from '../lib/offline.fixtures'
import { route } from '../lib/route.svelte'
import { VaultStore } from '../lib/vault.svelte'
import CardDialog from './CardDialog.svelte'

const NOW = '2027-01-01T00:00:00Z'
const card: Card = { id: 'c1', type: 'note', title: 'Buy eggs', description: '', created_at: '2026-12-25T10:00:00Z', updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [] }

async function setup(repo: Stubs['repo'] = {}, fresh = false) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getCard: async () => ({ card, category_ids: ['todo'] }), ...repo } }).repo('r1'))
  if (fresh) vault.freshCardId = 'c1'
  await vault.openCard('c1')
  const onclose = vi.fn()
  const onpromoted = vi.fn()
  render(CardDialog, { vault, onclose, onpromoted })
  return { vault, onclose, onpromoted }
}

beforeEach(() => confirmState.answer(false))

describe('CardDialog', () => {
  it('shows the card and when it was created', async () => {
    await setup()
    expect(screen.getByRole('dialog', { name: 'Buy eggs' })).toBeInTheDocument()
    expect(screen.getByText('Created 2026-12-25')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add a more detailed description…' })).toBeInTheDocument()
  })

  it('renames the card in place', async () => {
    const updateCard = vi.fn(async () => card)
    await setup({ updateCard })
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    await userEvent.keyboard('Buy a dozen eggs{Enter}')
    expect(updateCard).toHaveBeenCalledWith('c1', { title: 'Buy a dozen eggs' })
  })

  it('never saves an empty title', async () => {
    const updateCard = vi.fn(async () => card)
    await setup({ updateCard })
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    await userEvent.keyboard('{Backspace}{Enter}')
    expect(updateCard).not.toHaveBeenCalled()
  })

  it('edits the description, with Shift+Enter for a new line', async () => {
    const updateCard = vi.fn(async () => card)
    await setup({ updateCard })
    await userEvent.click(screen.getByRole('button', { name: 'Add a more detailed description…' }))
    await userEvent.keyboard('Free range{Shift>}{Enter}{/Shift}if possible{Enter}')
    expect(updateCard).toHaveBeenCalledWith('c1', { description: 'Free range\nif possible' })
  })

  it('cancels an edit on Escape and stays open; a second Escape closes', async () => {
    const { onclose } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    await userEvent.keyboard('typed{Escape}')
    expect(onclose).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Buy eggs' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('commits and closes on Ctrl+Enter', async () => {
    const updateCard = vi.fn(async () => card)
    const { onclose } = await setup({ updateCard })
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    await userEvent.keyboard('Eggs{Control>}{Enter}{/Control}')
    expect(updateCard).toHaveBeenCalledWith('c1', { title: 'Eggs' })
    expect(onclose).toHaveBeenCalled()
  })

  it('opens a new card with its title ready to type over', async () => {
    const updateCard = vi.fn(async () => card)
    const { vault } = await setup({ updateCard }, true)
    expect(screen.getByLabelText('Title')).toHaveFocus()
    await userEvent.keyboard('Milk{Enter}')
    expect(updateCard).toHaveBeenCalledWith('c1', { title: 'Milk' })
    expect(vault.freshCardId).toBe('c1') // still fresh until the card closes, but no longer discardable
  })

  it('throws away a new card when its naming is cancelled untouched', async () => {
    const deleteCard = vi.fn(async () => {})
    const { onclose } = await setup({ deleteCard }, true)
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(deleteCard).toHaveBeenCalledWith('c1'))
    expect(onclose).toHaveBeenCalled()
  })

  it('keeps a new card whose title was left as it is by clicking elsewhere in it', async () => {
    const deleteCard = vi.fn(async () => {})
    const { onclose } = await setup({ deleteCard }, true)
    await userEvent.click(screen.getByRole('button', { name: 'Add a more detailed description…' }))
    expect(screen.getByTitle('Edit the title')).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(deleteCard).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
  })

  it('keeps a new card once it has been named, whatever is cancelled after', async () => {
    const deleteCard = vi.fn(async () => {})
    await setup({ deleteCard, updateCard: vi.fn(async () => card) }, true)
    await userEvent.keyboard('Milk{Enter}')
    await userEvent.click(screen.getByRole('button', { name: 'Add a more detailed description…' }))
    await userEvent.keyboard('{Escape}')
    expect(deleteCard).not.toHaveBeenCalled()
  })

  it('asks before deleting', async () => {
    const deleteCard = vi.fn(async () => {})
    const { onclose } = await setup({ deleteCard })
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(confirmState.pending?.message).toContain('Buy eggs')
    expect(deleteCard).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteCard).toHaveBeenCalledWith('c1'))
    expect(onclose).toHaveBeenCalled()
  })

  it('offers to share the card from its footer', async () => {
    await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Share' }))
    expect(screen.getAllByRole('menuitem')).toHaveLength(4)
  })

  it('says so when the card cannot be loaded', async () => {
    await setup({ getCard: async () => Promise.reject(new Error('no such card')) })
    expect(screen.getByRole('alert')).toHaveTextContent('no such card')
  })

  it('shows the chat about the card beside it, remembers that it does, and keeps one close button, which closes the card', async () => {
    const { onclose } = await setup({ getChat: async () => ({ chat: { kind: 'card', id: 'c1' }, messages: [], turn: null, model: '', engine: 'builtin' }) })
    const toggle = screen.getByRole('button', { name: 'Toggle chat' })
    expect(toggle).toHaveAttribute('aria-pressed', 'false')
    expect(screen.queryByRole('region', { name: 'Chat' })).toBeNull()
    await userEvent.click(toggle)
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    expect(localStorage.getItem('bruv-card-chat-open')).toBe('true')
    expect(screen.getAllByRole('button', { name: 'Close card detail' })).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    expect(onclose).toHaveBeenCalledOnce()
    await userEvent.click(toggle)
    await waitFor(() => expect(screen.queryByRole('region', { name: 'Chat' })).toBeNull())
    expect(localStorage.getItem('bruv-card-chat-open')).toBe('false')
  })

  it('makes a project of the card from the footer, and says which', async () => {
    const promoted = { project: { id: 'p2' }, category: { id: 'ideas' } }
    const tree = { brands: [{ id: 'b1', name: 'Good Egg', streams: [{ id: 's1', name: 'Apps', projects: [] }] }] }
    const { vault, onpromoted } = await setup({ getTree: async () => tree as never, createProjectFromCard: async () => promoted as never })
    await vault.loadTree()
    await userEvent.click(screen.getByTitle('Promote this card to its own project'))
    await userEvent.click(within(screen.getByRole('dialog', { name: 'Promote to Project' })).getByRole('button', { name: 'Promote' }))
    await waitFor(() => expect(onpromoted).toHaveBeenCalledExactlyOnceWith(promoted))
    expect(screen.queryByRole('dialog', { name: 'Promote to Project' })).toBeNull()
  })

  it('has the Details, Agent and Runs tabs, and keeps an unsaved agent from being lost on close', async () => {
    const { vault, getCardAgent } = agentVault({ getCard: async () => ({ card, category_ids: [] }), listCardComments: async () => [] })
    await vault.openCard('c1')
    const onclose = vi.fn()
    render(CardDialog, { vault, onclose, onpromoted: vi.fn() })
    expect(screen.getByRole('tab', { name: 'Details' })).toHaveAttribute('aria-selected', 'true')
    await waitFor(() => expect(getCardAgent).toHaveBeenCalledWith('c1'))
    await userEvent.click(screen.getByRole('tab', { name: 'Agent' }))
    const goal = await screen.findByRole('textbox', { name: 'Goal' })
    await userEvent.type(goal, '!')
    await userEvent.click(screen.getByRole('tab', { name: 'Details' }))
    await userEvent.click(screen.getByRole('tab', { name: 'Agent' }))
    expect(screen.getByRole('textbox', { name: 'Goal' })).toHaveValue('Check the fares to Bali.!')

    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    await waitFor(() => expect(confirmState.pending?.title).toBe('Discard your changes?'))
    confirmState.answer(false)
    await Promise.resolve()
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    confirmState.answer(true)
    await waitFor(() => expect(onclose).toHaveBeenCalledOnce())
  })

  it('opens on the agent when asked from the agents overview', async () => {
    const { vault } = agentVault({ getCard: async () => ({ card, category_ids: [] }), listCardComments: async () => [] })
    route.replace({ project: null, card: 'c1' })
    agentScreens.openCard()
    await vault.openCard('c1')
    render(CardDialog, { vault, onclose: vi.fn(), onpromoted: vi.fn() })
    await waitFor(() => expect(screen.getByRole('tab', { name: 'Agent' })).toHaveAttribute('aria-selected', 'true'))
    expect(agentScreens.card).toBe(false)
    route.replace({ project: null, card: null })
  })

  it('adds a block of the type picked, open and scrolled into view (it lands below a long card)', async () => {
    const reveal = vi.spyOn(Element.prototype, 'scrollIntoView')
    const updateCard = vi.fn(async (_id: string, edit: Partial<Card>) => ({ ...card, ...edit }))
    await setup({ updateCard })
    await userEvent.click(screen.getByRole('button', { name: 'Add a block' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Checklist' }))
    await waitFor(() => expect(updateCard).toHaveBeenCalledWith('c1', { blocks: [expect.objectContaining({ type: 'checklist', label: 'Checklist', value: [] })] }))
    expect(screen.queryByRole('menu')).toBeNull()
    const added = screen.getByRole('region', { name: 'Checklist' })
    await waitFor(() => expect(reveal.mock.contexts).toContain(added))
    reveal.mockRestore()
  })

  it('keeps attachments and comments folded below until a tab is picked', async () => {
    await setup()
    expect(screen.queryByRole('button', { name: 'Drop files here or click to attach' })).toBeNull()
    await userEvent.click(screen.getByRole('tab', { name: 'Comments' }))
    expect(screen.getByRole('tabpanel', { name: 'Comments' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: 'Attachments' }))
    expect(screen.getByRole('button', { name: 'Drop files here or click to attach' })).toBeInTheDocument()
  })

  it('keeps the card on this device from the footer', async () => {
    const { repo } = offlineVault()
    const vault = new VaultStore('r1', repo)
    await vault.openCard('c1')
    render(CardDialog, { vault, onclose: vi.fn(), onpromoted: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Make available offline' }))
    await waitFor(() => expect(offline.isMarked('c1')).toBe(true))
  })

  it('working offline, leaves out what needs the server and says where the edits are', async () => {
    const { server, repo } = await keptVault()
    const vault = new VaultStore('r1', repo)
    goOffline(server)
    await vault.openCard('c1')
    render(CardDialog, { vault, onclose: vi.fn(), onpromoted: vi.fn() })
    expect(screen.getByRole('dialog', { name: 'Post' })).toBeInTheDocument()
    expect(screen.queryByRole('tab', { name: 'Agent' })).toBeNull()
    for (const name of ['Delete', 'Promote', 'Share', 'Toggle chat', 'Change card type']) expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    await userEvent.click(screen.getByTitle('Edit the title'))
    await userEvent.keyboard('Post, edited on the train{Enter}')
    expect(await screen.findByText(/changes are saved on this device and sync home/)).toBeInTheDocument()
    expect(offline.summary('c1')).toMatchObject({ title: 'Post, edited on the train', status: 'pending' })
    expect(server.cards.get('c1')?.title).toBe('Post')
  })
})
