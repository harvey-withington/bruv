import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import PickerServer from './PickerServer.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>Vault rows</p>' }))

describe('PickerServer', () => {
  it('shows the server in use with its count, adds a vault, and folds its vaults away', async () => {
    const onadd = vi.fn()
    render(PickerServer, { name: 'Local', local: true, active: true, count: 2, children, onadd })
    expect(screen.getByRole('region', { name: 'Local' })).toHaveTextContent('In use')
    expect(screen.getByText('2')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Add a vault' }))
    expect(onadd).toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Hide the vaults' }))
    expect(screen.queryByText('Vault rows')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Show the vaults' }))
    expect(screen.getByText('Vault rows')).toBeInTheDocument()
  })

  it('offers to use, rename and forget a saved server not in use', async () => {
    const onuse = vi.fn()
    const onrename = vi.fn()
    const onremove = vi.fn()
    render(PickerServer, { name: 'RIPPED', local: false, active: false, count: null, children, onuse, onrename, onremove })
    expect(screen.queryByRole('button', { name: 'Add a vault' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Use RIPPED' }))
    expect(onuse).toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Rename RIPPED' }))
    await userEvent.keyboard('Home server{Enter}')
    expect(onrename).toHaveBeenCalledWith('Home server')
    await userEvent.click(screen.getByRole('button', { name: 'Forget RIPPED' }))
    expect(onremove).toHaveBeenCalled()
  })
})
