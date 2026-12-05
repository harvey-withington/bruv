import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { chatPanel } from '../lib/chat/panel.svelte'
import { openVault } from './cardFixtures'
import CardHeader from './CardHeader.svelte'

async function setup(renaming = false) {
  const { vault } = await openVault()
  const props = { vault, detail: vault.card!, renaming, onstartrename: vi.fn(), onrename: vi.fn(), oncancelrename: vi.fn(), onclose: vi.fn() }
  render(CardHeader, props)
  return props
}

describe('CardHeader', () => {
  it('shows the type and the title, and starts a rename from the title', async () => {
    const { onstartrename } = await setup()
    expect(screen.getByRole('button', { name: 'Change card type' }).parentElement).toHaveTextContent('Task')
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    expect(onstartrename).toHaveBeenCalledOnce()
  })

  it('edits the title in place while renaming', async () => {
    const { onrename } = await setup(true)
    expect(screen.getByLabelText('Title')).toHaveValue('Buy eggs')
    await userEvent.keyboard('{Control>}a{/Control}Milk{Enter}')
    expect(onrename).toHaveBeenCalledWith('Milk')
  })

  it('toggles the chat, leaving the close button to the chat while it is open, and closes the card', async () => {
    chatPanel.card = false
    const { onclose } = await setup()
    const chat = screen.getByRole('button', { name: 'Toggle chat' })
    await userEvent.click(chat)
    expect(chatPanel.card).toBe(true)
    expect(chat).toHaveAttribute('aria-pressed', 'true')
    expect(screen.queryByRole('button', { name: 'Close card detail' })).toBeNull()
    await userEvent.click(chat)
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    expect(onclose).toHaveBeenCalledOnce()
  })
})
