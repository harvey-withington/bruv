import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoEdit, RepoInfo } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { confirmState } from '../lib/confirm.svelte'
import { session } from '../lib/session.svelte'
import { toasts } from '../lib/toast.svelte'
import PickerVaultRow from './PickerVaultRow.svelte'

let list: RepoInfo[] = []

async function setup(repo: RepoInfo) {
  list = [{ id: 'r0', name: 'Other', path: '/o' }, repo]
  const updateRepo = vi.fn(async (id: string, edit: RepoEdit) => ({ ...list.find((r) => r.id === id)!, ...(edit.name ? { name: edit.name } : {}), ...(edit.disabled != null ? { disabled: edit.disabled } : {}) }))
  const deleteRepo = vi.fn(async () => {})
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => list, updateRepo, deleteRepo }, repo: { getTree: async () => ({ brands: [] }) } }))
  const onopened = vi.fn()
  render(PickerVaultRow, { repo, onopened })
  return { updateRepo, deleteRepo, onopened }
}

beforeEach(() => {
  session.close()
  localStorage.clear()
  toasts.items = []
})

describe('PickerVaultRow', () => {
  it('opens the vault', async () => {
    const { onopened } = await setup({ id: 'r1', name: 'Home', path: '/h' })
    await userEvent.click(screen.getByRole('button', { name: 'Home' }))
    expect(session.vault?.repoId).toBe('r1')
    expect(onopened).toHaveBeenCalled()
  })

  it('says a vault that is off has to be turned on first, and turns it on', async () => {
    const { updateRepo, onopened } = await setup({ id: 'r1', name: 'Home', path: '/h', disabled: true })
    expect(screen.getByText('disabled')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Home/ }))
    expect(onopened).not.toHaveBeenCalled()
    expect(toasts.items.map((toast) => toast.message)).toContain('This vault is disabled. Click the play icon to enable it first.')
    await userEvent.click(screen.getByRole('button', { name: 'Enable this vault' }))
    expect(updateRepo).toHaveBeenCalledWith('r1', { disabled: false })
  })

  it('renames it in place', async () => {
    const { updateRepo } = await setup({ id: 'r1', name: 'Home', path: '/h' })
    await userEvent.click(screen.getByRole('button', { name: 'Rename this vault' }))
    await userEvent.keyboard('{Control>}a{/Control}House{Enter}')
    expect(updateRepo).toHaveBeenCalledWith('r1', { name: 'House' })
  })

  it('removes it from the list once confirmed, leaving the folder', async () => {
    const { deleteRepo } = await setup({ id: 'r1', name: 'Home', path: '/h' })
    await userEvent.click(screen.getByRole('button', { name: 'Remove from the vault list (the folder on disk is left alone)' }))
    expect(confirmState.pending?.title).toBe('Remove "Home"?')
    confirmState.answer(true)
    await vi.waitFor(() => expect(deleteRepo).toHaveBeenCalledWith('r1'))
    expect(session.repos.map((repo) => repo.id)).toEqual(['r0'])
  })

  it('shows a failed change as a toast', async () => {
    await setup({ id: 'r1', name: 'Home', path: '/h' })
    session.close()
    await userEvent.click(screen.getByRole('button', { name: 'Disable this vault (free its resources, suppress notifications)' }))
    expect(toasts.items.some((toast) => toast.message.startsWith("Couldn't update the vault's status: "))).toBe(true)
  })
})
