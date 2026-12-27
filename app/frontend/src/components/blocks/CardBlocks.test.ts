import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Block, Card, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import CardBlocks from './CardBlocks.svelte'
import { block, openCard } from './fixtures'

const notes = () => block('text', 'Some notes', { label: 'Notes' })
const size = () => block('select', 'Small', { label: 'Size', meta: { options: ['Small', 'Medium'] } })
const steps = () => block('checklist', [{ id: 'ck-1', text: 'Book venue', done: false }], { label: 'Steps' })

async function setup(blocks: Block[], repo: Partial<RepoApi> = {}) {
  const opened = await openCard(blocks, repo)
  render(CardBlocks, { vault: opened.vault, detail: opened.vault.card! })
  return opened
}

beforeEach(() => {
  confirmState.answer(false)
  toasts.items = []
  localStorage.setItem('bruv:blockAccordionMode', 'multi')
})

describe('CardBlocks', () => {
  it('shows each block in its shell, leaving out the description', async () => {
    await setup([notes(), steps(), block('text', 'About', { id: 'd', key: 'description', label: 'Description' })])
    expect(screen.getAllByRole('region').map((region) => region.getAttribute('aria-label'))).toEqual(['Notes', 'Steps'])
  })

  it('saves a change to one block with all the blocks', async () => {
    const { saved } = await setup([notes(), steps()])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Book venue' }))
    await waitFor(() => expect(saved()).toHaveLength(2))
    expect(saved()[1]!.value).toEqual([{ id: 'ck-1', text: 'Book venue', done: true }])
    expect(saved()[0]!.value).toBe('Some notes')
  })

  it('asks before deleting a block', async () => {
    const { saved, updateCard } = await setup([notes(), steps()])
    await userEvent.click(screen.getAllByRole('button', { name: 'Delete block' })[0]!)
    expect(confirmState.pending?.title).toBe('Delete block "Notes"?')
    expect(updateCard).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(saved().map((item) => item.label)).toEqual(['Steps']))
  })

  it('asks before clearing a value, and keeps the block', async () => {
    const { saved } = await setup([notes()])
    await userEvent.click(screen.getByRole('button', { name: 'Clear value' }))
    expect(confirmState.pending?.title).toBe('Clear everything in "Notes"?')
    confirmState.answer(true)
    await waitFor(() => expect(saved()[0]).toMatchObject({ label: 'Notes', value: '' }))
  })

  it('renames a block', async () => {
    const { saved } = await setup([notes()])
    await userEvent.click(screen.getByRole('button', { name: 'Notes' }))
    await userEvent.keyboard('Ideas{Enter}')
    await waitFor(() => expect(saved()[0]!.label).toBe('Ideas'))
  })

  it('folds one block at a time in single mode, and all at once from the toolbar', async () => {
    localStorage.setItem('bruv:blockAccordionMode', 'single')
    await setup([notes(), steps()])
    expect(screen.getByText('Some notes')).toBeInTheDocument()
    expect(screen.queryByRole('checkbox')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Expand block' }))
    expect(screen.queryByText('Some notes')).toBeNull()
    expect(screen.getByRole('checkbox')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    expect(screen.getByText('Some notes')).toBeInTheDocument()
    // Expand all also lets any number be open from then on.
    expect(localStorage.getItem('bruv:blockAccordionMode')).toBe('multi')
    await userEvent.click(screen.getByRole('button', { name: 'Multi-expand mode' }))
    expect(localStorage.getItem('bruv:blockAccordionMode')).toBe('single')
  })

  it('has no toolbar for a single block', async () => {
    await setup([notes()])
    expect(screen.queryByRole('toolbar')).toBeNull()
  })

  it('makes a card of a checklist item, filed with this one', async () => {
    const createCard = vi.fn(async () => ({ id: 'c2' }) as Card)
    const { saved } = await setup([steps()], { createCard })
    await userEvent.click(screen.getByRole('button', { name: 'Promote to card' }))
    await waitFor(() => expect(createCard).toHaveBeenCalledWith({ title: 'Book venue', type: 'task', category_id: 'todo' }))
    await waitFor(() => expect(saved()[0]!.value).toEqual([{ id: 'ck-1', text: 'Book venue', done: true }]))
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Created card: Book venue'])
  })

  it('edits a block\'s options in a dialog, saving them only on Save and leaving its value alone', async () => {
    const { saved, updateCard } = await setup([notes(), size()])
    expect(screen.getAllByRole('button', { name: 'Edit options' })).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Edit options' }))
    const dialog = within(screen.getByRole('dialog', { name: 'Size' }))
    await userEvent.type(dialog.getByLabelText('New option'), 'Large{Enter}')
    await userEvent.click(dialog.getByRole('checkbox', { name: 'Allow multiple selections' }))
    expect(updateCard).not.toHaveBeenCalled()
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(saved()[1]).toMatchObject({ value: 'Small', meta: { options: ['Small', 'Medium', 'Large'], multi: true } }))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('throws away option edits that are cancelled', async () => {
    const { updateCard } = await setup([size()])
    await userEvent.click(screen.getByRole('button', { name: 'Edit options' }))
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove option' })[0]!)
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(updateCard).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Edit options' }))
    expect(within(screen.getByRole('dialog')).getByRole('button', { name: 'Small' })).toBeInTheDocument()
  })

  it('saves a pick from a select with the rest of the card', async () => {
    const { saved } = await setup([notes(), size()])
    await userEvent.click(screen.getByRole('button', { name: 'Small' }))
    await userEvent.click(screen.getByRole('option', { name: 'Medium' }))
    await waitFor(() => expect(saved()[1]!.value).toBe('Medium'))
    expect(saved()[0]!.value).toBe('Some notes')
  })

  it('says so when a save fails', async () => {
    await setup([steps()], { updateCard: async () => Promise.reject(new Error('disk full')) })
    await userEvent.click(screen.getByRole('checkbox', { name: 'Book venue' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save that: disk full"]))
  })
})
