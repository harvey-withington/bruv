import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Block } from '../lib/api/contract.gen'
import TemplateBlockRow from './TemplateBlockRow.svelte'

const block = (type: string, value: unknown, meta?: Record<string, unknown>): Block => ({ id: 'b1', type, label: 'Steps', value, meta })

function setup(b: Block) {
  const handlers = { onchange: vi.fn(), onrename: vi.fn(), ondelete: vi.fn() }
  render(TemplateBlockRow, { block: b, zone: 'template-blocks', ...handlers })
  return handlers
}

describe('TemplateBlockRow', () => {
  it("shows 1.0's compact row: the name, the type, Pre-populate and delete, and no value until ticked", () => {
    const { ondelete } = setup(block('text', ''))
    expect(screen.getByRole('button', { name: 'Steps' })).toBeInTheDocument()
    expect(screen.getByText('Text')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Pre-populate' })).not.toBeChecked()
    expect(screen.queryByRole('button', { name: 'Add some text…' })).toBeNull()
    screen.getByRole('button', { name: 'Delete block' }).click()
    expect(ondelete).toHaveBeenCalled()
  })

  it('opens the value editor when Pre-populate is ticked, and clears the value when it is unticked', async () => {
    const { onchange } = setup(block('text', 'Repro steps'))
    expect(screen.getByRole('checkbox', { name: 'Pre-populate' })).toBeChecked()
    expect(screen.getByText('Repro steps')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pre-populate' }))
    expect(onchange).toHaveBeenCalledWith({ value: '' })
    expect(screen.queryByText('Repro steps')).toBeNull()
  })

  it("offers a choice's options to start with once ticked", async () => {
    setup(block('radio', '', { options: [] }))
    expect(screen.queryByRole('button', { name: 'Edit options' })).toBeNull()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pre-populate' }))
    await userEvent.click(screen.getByRole('button', { name: 'Edit options' }))
    expect(await screen.findByRole('dialog')).toBeInTheDocument()
  })

  it('has no Pre-populate on a block a template cannot fill', () => {
    setup(block('date', ''))
    expect(screen.queryByRole('checkbox', { name: 'Pre-populate' })).toBeNull()
  })

  it('renames the block in place', async () => {
    const { onrename } = setup(block('text', ''))
    await userEvent.click(screen.getByRole('button', { name: 'Steps' }))
    await userEvent.keyboard('Method{Enter}')
    expect(onrename).toHaveBeenCalledWith('Method')
  })
})
