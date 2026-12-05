import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import FormDialog from './FormDialog.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>What the dialog holds</p>' }))

describe('FormDialog', () => {
  it('shows its title, what it holds, and Cancel and Save when it saves', async () => {
    const onclose = vi.fn()
    const onsave = vi.fn()
    render(FormDialog, { title: 'User Profile', onclose, onsave, children })
    expect(screen.getByRole('dialog', { name: 'User Profile' })).toHaveTextContent('What the dialog holds')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onsave).toHaveBeenCalledOnce()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await userEvent.click(screen.getByTitle('Close'))
    expect(onclose).toHaveBeenCalledTimes(2)
  })

  it('has no footer when it does not save, and Save can be held off', () => {
    const { unmount } = render(FormDialog, { title: 'MCP Servers', onclose: vi.fn(), children })
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Cancel' })).toBeNull()
    unmount()
    render(FormDialog, { title: 'Settings', onclose: vi.fn(), onsave: vi.fn(), saveDisabled: true, children })
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  })
})
