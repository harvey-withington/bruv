import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { openVault } from './cardFixtures'
import CardFooter from './CardFooter.svelte'

describe('CardFooter', () => {
  it('says when the card was made, and promotes, shares and deletes it', async () => {
    const { vault } = await openVault()
    const onpromote = vi.fn()
    const ondelete = vi.fn()
    render(CardFooter, { vault, detail: vault.card!, onpromote, ondelete })
    expect(screen.getByText('Created 2026-12-25')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Promote' }))
    expect(onpromote).toHaveBeenCalledOnce()
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(ondelete).toHaveBeenCalledOnce()
    expect(screen.getByRole('button', { name: 'Share' })).toBeInTheDocument()
  })
})
