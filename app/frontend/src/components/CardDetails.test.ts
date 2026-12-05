import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { card, openVault } from './cardFixtures'
import CardDetails from './CardDetails.svelte'

async function setup() {
  const updateCard = vi.fn(async () => card())
  const { vault } = await openVault({ card: card({ tags: ['eggs'], description: 'Free range' }) }, { updateCard })
  const ondescribe = vi.fn()
  render(CardDetails, { vault, detail: vault.card!, freshBlockId: null, ondescribe })
  return { updateCard, ondescribe }
}

describe('CardDetails', () => {
  it('shows the due date, tags and the whole description under their labels', async () => {
    await setup()
    expect(screen.getByLabelText('Due Date')).toHaveValue('')
    expect(screen.getByText('Tags')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Remove tag eggs' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Description' })).toBeInTheDocument()
    expect(screen.getByText('Free range')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Show full content' })).toBeNull()
  })

  it('sets the due date as that day', async () => {
    const { updateCard } = await setup()
    await userEvent.type(screen.getByLabelText('Due Date'), '2027-02-03')
    expect(updateCard).toHaveBeenLastCalledWith('c1', { due_date: '2027-02-03T00:00:00Z' })
  })

  it('hands an edited description on', async () => {
    const { ondescribe } = await setup()
    await userEvent.click(screen.getByText('Free range'))
    await userEvent.keyboard(' eggs{Enter}')
    expect(ondescribe).toHaveBeenCalledWith('Free range eggs')
  })
})
