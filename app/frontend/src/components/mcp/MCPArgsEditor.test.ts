import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import MCPArgsEditor from './MCPArgsEditor.svelte'

describe('MCPArgsEditor', () => {
  it('edits one argument a field, adds and removes them', async () => {
    render(MCPArgsEditor, { rows: [{ id: 'a', value: '-y' }, { id: 'b', value: 'server-files' }] })
    const values = () => screen.getAllByRole('textbox', { name: 'Arguments' }).map((field) => (field as HTMLInputElement).value)
    const fields = screen.getAllByRole('textbox', { name: 'Arguments' })
    expect(values()).toEqual(['-y', 'server-files'])
    expect(fields[0]).toHaveAttribute('placeholder', 'one argument per field')
    await userEvent.click(screen.getByRole('button', { name: 'Add argument' }))
    await userEvent.type(screen.getAllByRole('textbox', { name: 'Arguments' })[2]!, '--root')
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove argument' })[0]!)
    expect(values()).toEqual(['server-files', '--root'])
  })
})
