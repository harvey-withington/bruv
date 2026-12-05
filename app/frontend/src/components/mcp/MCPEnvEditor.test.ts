import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toasts } from '../../lib/toast.svelte'
import MCPEnvEditor from './MCPEnvEditor.svelte'

function setup(names: string[], kept: string[] = []) {
  const onforget = vi.fn()
  const { container } = render(MCPEnvEditor, { names, values: {}, kept: (name: string) => kept.includes(name), onforget })
  /** The names listed. */
  const listed = () => [...container.querySelectorAll('.env-name')].map((name) => name.textContent)
  return { onforget, listed }
}

beforeEach(() => {
  toasts.items = []
})

describe('MCPEnvEditor', () => {
  it('says which values are kept', () => {
    setup(['TOKEN', 'OTHER'], ['TOKEN'])
    expect(screen.getByText('set')).toBeInTheDocument()
    expect(screen.getByText('not set')).toBeInTheDocument()
    expect(screen.getByLabelText('Value of TOKEN')).toHaveAttribute('placeholder', '(set — leave empty to keep, or type to replace)')
  })

  it('adds a name with Enter or Add, but never one already listed', async () => {
    const { listed } = setup(['TOKEN'])
    await userEvent.type(screen.getByRole('textbox', { name: 'Environment variables' }), 'OTHER{Enter}')
    await userEvent.type(screen.getByRole('textbox', { name: 'Environment variables' }), 'TOKEN')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(listed()).toEqual(['TOKEN', 'OTHER'])
    expect(toasts.items.map((toast) => toast.message)).toEqual(['That environment variable is already in the list'])
  })

  it('removes a name, and forgets a kept value', async () => {
    const { onforget, listed } = setup(['TOKEN', 'OTHER'], ['TOKEN'])
    await userEvent.click(screen.getByRole('button', { name: 'Forget the value of TOKEN' }))
    expect(onforget).toHaveBeenCalledExactlyOnceWith('TOKEN')
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove environment variable' })[1]!)
    expect(listed()).toEqual(['TOKEN'])
  })
})
