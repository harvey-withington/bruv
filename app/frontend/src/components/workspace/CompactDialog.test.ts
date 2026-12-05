import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { LayoutTemplate } from 'lucide-svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import CompactDialog from './CompactDialog.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>Pick a template</p>' }))

describe('CompactDialog', () => {
  it("is 1.0's small dialog: the title over the content, and close", async () => {
    const onclose = vi.fn()
    render(CompactDialog, { title: 'From template', icon: LayoutTemplate, onclose, children })
    const dialog = screen.getByRole('dialog', { name: 'From template' })
    expect(dialog).toHaveTextContent('Pick a template')
    expect(screen.getByRole('heading', { name: 'From template' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Back' })).toBeNull()
    await userEvent.click(screen.getByTitle('Close'))
    expect(onclose).toHaveBeenCalled()
  })

  it('shows the back arrow when a step can go back', async () => {
    const onback = vi.fn()
    render(CompactDialog, { title: 'Attach Workspace', onclose: () => {}, onback, children })
    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(onback).toHaveBeenCalledTimes(1)
  })
})
