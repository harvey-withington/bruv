import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardSummary } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { boardFilter } from '../lib/boardFilter.svelte'
import { confirmState } from '../lib/confirm.svelte'
import { toasts } from '../lib/toast.svelte'
import { VaultStore } from '../lib/vault.svelte'
import { tree } from './cardFixtures'
import InboxUnfiled from './InboxUnfiled.svelte'

const card = (id: string, title: string): CardSummary => ({ id, type: '', title, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '' })
const cards = [card('a', 'Buy eggs'), card('b', 'Call the bank')]

async function setup(repo: Stubs['repo'] = {}, list = cards) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, listUnfiledCards: async () => list, searchUnfiledCards: async () => [], ...repo } }).repo('r1'))
  await Promise.all([vault.loadTree(), vault.unfiled.refresh()])
  const onopencard = vi.fn()
  render(InboxUnfiled, { vault, onopencard })
  return { vault, onopencard }
}

beforeEach(() => {
  confirmState.answer(false)
  boardFilter.reset()
  toasts.items = []
})

describe('InboxUnfiled', () => {
  it('shows the unfiled cards and opens one', async () => {
    const { onopencard } = await setup()
    await userEvent.click(screen.getByTitle('Buy eggs'))
    expect(onopencard).toHaveBeenCalledWith('a')
  })

  it('says when the Inbox is empty, and keeps Select cards visible but off', async () => {
    await setup({}, [])
    expect(screen.getByText('Inbox is empty')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Select cards' })).toHaveProperty('disabled', true)
  })

  it('shows a failed load as a failure', async () => {
    await setup({ listUnfiledCards: async () => Promise.reject(new Error('disk on fire')) })
    expect(screen.getByRole('alert')).toHaveTextContent('disk on fire')
  })

  it('filters by the search, and also shows what the vault\'s own search finds', async () => {
    const searchUnfiledCards = vi.fn(async () => [{ card_id: 'b', title: 'Call the bank', type: '', project_context: '' }])
    await setup({ searchUnfiledCards })
    boardFilter.query = 'eggs'
    await waitFor(() => expect(screen.queryByTitle('Call the bank')).toBeNull())
    await waitFor(() => expect(screen.getByTitle('Call the bank')).toBeInTheDocument(), { timeout: 2000 })
    expect(searchUnfiledCards).toHaveBeenCalledWith('eggs', 50)
  })

  it('selects cards instead of opening them, and deletes the selected after asking', async () => {
    const deleteCard = vi.fn(async () => undefined)
    const { onopencard } = await setup({ deleteCard })
    await userEvent.click(screen.getByRole('button', { name: 'Select cards' }))
    await userEvent.click(screen.getByTitle('Buy eggs'))
    expect(onopencard).not.toHaveBeenCalled()
    expect(screen.getByRole('checkbox', { name: 'Select Buy eggs' })).toHaveProperty('checked', true)
    await userEvent.click(screen.getByRole('button', { name: 'Delete selected (1)' }))
    expect(confirmState.pending?.message).toBe('Delete 1 cards? This cannot be undone.')
    expect(deleteCard).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteCard).toHaveBeenCalledWith('a'))
    await waitFor(() => expect(toasts.items.at(-1)?.message).toBe('1 cards deleted'))
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('files every selected card in the category picked', async () => {
    const pinCard = vi.fn(async () => undefined)
    await setup({ pinCard })
    await userEvent.click(screen.getByRole('button', { name: 'Select cards' }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }))
    await userEvent.click(screen.getByRole('button', { name: 'Pin to… (2)' }))
    await userEvent.click((await screen.findByRole('option', { name: /To do/ })).querySelector('button')!)
    await waitFor(() => expect(pinCard).toHaveBeenCalledTimes(2))
    expect(pinCard).toHaveBeenCalledWith('a', 'todo', '')
    expect(toasts.items.at(-1)?.message).toBe('Pinned to To do: 2')
  })
})
