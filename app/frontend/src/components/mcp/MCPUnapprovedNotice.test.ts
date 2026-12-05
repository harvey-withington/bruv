import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import MCPUnapprovedNotice from './MCPUnapprovedNotice.svelte'

describe('MCPUnapprovedNotice', () => {
  it('says the server won’t run here until approved, and asks to approve it', async () => {
    const onapprove = vi.fn()
    render(MCPUnapprovedNotice, { name: 'files', onapprove })
    expect(screen.getByRole('note')).toHaveTextContent("Not approved on this device. This server is enabled in the vault, but it won't run here until you review and approve its command.")
    await userEvent.click(screen.getByRole('button', { name: 'Approve files' }))
    expect(onapprove).toHaveBeenCalledOnce()
  })

  it('holds the button while busy', () => {
    render(MCPUnapprovedNotice, { name: 'files', busy: true, onapprove: vi.fn() })
    expect(screen.getByRole('button', { name: 'Approve files' })).toBeDisabled()
  })
})
