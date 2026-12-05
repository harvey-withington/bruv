import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CardTypeFromCardDraft, CardTypeInfo } from '../lib/api/contract.gen'
import { card, openVault } from './cardFixtures'
import CreateTypeFromCardDialog from './CreateTypeFromCardDialog.svelte'

const blocks = [
  { id: 'b1', type: 'text', label: 'Steps', value: 'Open the app' },
  { id: 'b2', type: 'number', label: 'Severity', value: 3 },
  { id: 'b3', type: 'checklist', label: 'Checks', value: [{ id: 'i1', text: 'One', done: false }, { id: 'i2', text: 'Two', done: true }] },
]
const made: CardTypeInfo = { id: 'bug', label: 'Bug', color: 'red', description: '', builtin: false }

describe('CreateTypeFromCardDialog', () => {
  it('makes a type of the ticked blocks, keeping a list\'s items and the values asked for', async () => {
    const createCardTypeFromCard = vi.fn(async (_id: string, _draft: CardTypeFromCardDraft) => made)
    const onclose = vi.fn()
    const { vault } = await openVault({ card: card({ blocks }) }, { createCardTypeFromCard })
    render(CreateTypeFromCardDialog, { vault, detail: vault.card!, onclose })
    expect(screen.getByRole('dialog', { name: 'Create card type from card' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Create type' })).toHaveProperty('disabled', true)
    expect(screen.getByText('Keep 2 items as a starting structure')).toBeTruthy()

    await userEvent.type(screen.getByLabelText('Name'), 'Bug')
    await userEvent.click(screen.getByRole('checkbox', { name: /^Steps/ }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Keep the value of Severity' }))
    await userEvent.click(screen.getByRole('button', { name: 'Create type' }))

    expect(createCardTypeFromCard).toHaveBeenCalledWith('c1', { label: 'Bug', color: '#6366f1', icon: '', block_ids: ['b2', 'b3'], keep_value_block_ids: ['b2', 'b3'] })
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
  })

  it('offers no keeping for a block left out', async () => {
    const { vault } = await openVault({ card: card({ blocks }) })
    render(CreateTypeFromCardDialog, { vault, detail: vault.card!, onclose: vi.fn() })
    await userEvent.click(screen.getByRole('checkbox', { name: /^Steps/ }))
    expect(screen.queryByRole('checkbox', { name: 'Keep the value of Steps' })).toBeNull()
  })

  it('says so when the card has no blocks', async () => {
    const { vault } = await openVault({ card: card() })
    render(CreateTypeFromCardDialog, { vault, detail: vault.card!, onclose: vi.fn() })
    expect(screen.getByText('This card has no blocks to include.')).toBeTruthy()
  })
})
