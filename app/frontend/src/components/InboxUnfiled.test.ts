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

  it('says when nothing is unfiled, and keeps Select visible but off', async () => {
    await setup({}, [])
    expect(screen.getByText(/Nothing unfiled/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Select' })).toHaveProperty('disabled', true)
  })

  it('shows a failed load as a failure', async () => {
    await setup({ listUnfiledCards: async () => Promise.reject(new Error('disk on fire')) })
    expect(screen.getByRole('alert')).toHaveTextContent('disk on fire')
  })

  it('adds a new idea and opens it to be named', async () => {
    const createCard = vi.fn(async () => ({ id: 'n1' }) as never)
    const { vault, onopencard } = await setup({ createCard })
    await userEvent.click(screen.getByRole('button', { name: 'New idea' }))
    expect(createCard).toHaveBeenCalledWith({ title: 'New Card' })
    expect(vault.freshCardId).toBe('n1')
    expect(onopencard).toHaveBeenCalledWith('n1')
  })

  it('filters by the search, and also shows what the vault\'s own search finds', async () => {
    const searchUnfiledCards = vi.fn(async () => [{ card_id: 'b', title: 'Call the bank', type: '', project_context: '' }])
    await setup({ searchUnfiledCards })
    boardFilter.query = 'eggs'
    await waitFor(() => expect(screen.queryByTitle('Call the bank')).toBeNull())
    expect(screen.getByText('1 of 2')).toBeInTheDocument()
    await waitFor(() => expect(screen.getByTitle('Call the bank')).toBeInTheDocument(), { timeout: 2000 })
    expect(searchUnfiledCards).toHaveBeenCalledWith('eggs', 50)
  })

  it('selects cards instead of opening them, and deletes the selected after asking', async () => {
    const deleteCard = vi.fn(async () => undefined)
    const { onopencard } = await setup({ deleteCard })
    await userEvent.click(screen.getByRole('button', { name: 'Select' }))
    await userEvent.click(screen.getByTitle('Buy eggs'))
    expect(onopencard).not.toHaveBeenCalled()
    expect(screen.getByRole('checkbox', { name: 'Select Buy eggs' })).toHaveProperty('checked', true)
    await userEvent.click(screen.getByRole('button', { name: 'Delete (1)' }))
    expect(confirmState.pending?.title).toBe('Delete the selected cards (1)?')
    expect(deleteCard).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteCard).toHaveBeenCalledWith('a'))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Select' })).toBeInTheDocument())
  })

  it('files every selected card in the category picked', async () => {
    const pinCard = vi.fn(async () => undefined)
    await setup({ pinCard })
    await userEvent.click(screen.getByRole('button', { name: 'Select' }))
    await userEvent.click(screen.getByRole('button', { name: 'Select all' }))
    await userEvent.click(screen.getByRole('button', { name: 'File in… (2)' }))
    await userEvent.click((await screen.findByRole('option', { name: /To do/ })).querySelector('button')!)
    await waitFor(() => expect(pinCard).toHaveBeenCalledTimes(2))
    expect(pinCard).toHaveBeenCalledWith('a', 'todo', '')
    expect(toasts.items.at(-1)?.message).toBe('Filed in To do: 2')
  })
})
