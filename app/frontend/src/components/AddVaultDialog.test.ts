import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import AddVaultDialog from './AddVaultDialog.svelte'

function setup(oncreate = vi.fn(async (draft: { path: string; name: string }) => ({ id: 'r1', ...draft })), local = true) {
  const onclose = vi.fn()
  render(AddVaultDialog, { local, oncreate, onclose })
  return { oncreate, onclose }
}

describe('AddVaultDialog', () => {
  it('cannot add until a folder is given', async () => {
    const { oncreate } = setup()
    expect(screen.getByRole('button', { name: 'Add vault' })).toBeDisabled()
    await userEvent.keyboard('{Enter}')
    expect(oncreate).not.toHaveBeenCalled()
  })

  it('adds the vault with the trimmed folder and name, then closes', async () => {
    const { oncreate, onclose } = setup()
    await userEvent.type(screen.getByLabelText('Folder'), ' D:\\Vaults\\Home ')
    await userEvent.type(screen.getByLabelText('Name'), 'Home')
    await userEvent.click(screen.getByRole('button', { name: 'Add vault' }))
    expect(oncreate).toHaveBeenCalledWith({ path: 'D:\\Vaults\\Home', name: 'Home' })
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('adds on Enter', async () => {
    const { oncreate } = setup()
    await userEvent.type(screen.getByLabelText('Folder'), '/vaults/home{Enter}')
    expect(oncreate).toHaveBeenCalledTimes(1)
  })

  it('shows why it failed and stays open', async () => {
    const { onclose } = setup(vi.fn(async () => Promise.reject(new Error('a new vault needs a name'))))
    await userEvent.type(screen.getByLabelText('Folder'), '/vaults/new')
    await userEvent.click(screen.getByRole('button', { name: 'Add vault' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't add the vault: a new vault needs a name")
    expect(onclose).not.toHaveBeenCalled()
  })

  it('says whose folders it means', () => {
    setup(undefined, false)
    expect(screen.getByText(/on the computer BRUV Server runs on/)).toBeInTheDocument()
  })
})
