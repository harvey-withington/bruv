import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { card, comment, openVault } from './cardFixtures'
import CardMetaPanel from './CardMetaPanel.svelte'

async function setup() {
  const attachment = { id: 'a1', name: 'plan.pdf', mime: 'application/pdf', size: 1200, created_at: '2027-01-01T00:00:00Z' }
  const { vault } = await openVault({ card: card({ file_attachments: [attachment as never] }) }, { listCardComments: async () => [comment('m1', 'Soon'), comment('m2', 'Done')] })
  const onaddblock = vi.fn()
  render(CardMetaPanel, { vault, detail: vault.card!, onaddblock })
  return { onaddblock }
}

describe('CardMetaPanel', () => {
  it('starts folded, with the counts on its tabs, and unfolds on a tab', async () => {
    await setup()
    expect(screen.getByRole('tab', { name: /Attachments/ })).toHaveTextContent('1')
    expect(screen.getByRole('tab', { name: /Comments/ })).toHaveTextContent('2')
    expect(screen.queryByText('plan.pdf')).toBeNull()
    await userEvent.click(screen.getByRole('tab', { name: /Attachments/ }))
    expect(screen.getByText('plan.pdf')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Collapse block' }))
    expect(screen.queryByText('plan.pdf')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Expand block' }))
    expect(screen.getByText('plan.pdf')).toBeInTheDocument()
  })

  it('adds a block of the type picked', async () => {
    const { onaddblock } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Add a block' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Checklist' }))
    expect(onaddblock).toHaveBeenCalledWith('checklist')
  })
})
