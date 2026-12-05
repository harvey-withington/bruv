import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Stubs } from '../lib/api/mock'
import { toasts } from '../lib/toast.svelte'
import ProfileDialog from './ProfileDialog.svelte'
import { profile, settingsBackend } from './settingsFixtures'

async function setup(stubs: Stubs = {}) {
  const made = settingsBackend(stubs)
  const onclose = vi.fn()
  render(ProfileDialog, { server: made.backend.server, onclose })
  await waitFor(() => expect(screen.queryByText('Loading…')).toBeNull())
  return { ...made, onclose }
}

beforeEach(() => {
  toasts.items = []
})

describe('ProfileDialog', () => {
  it('is 1.0’s User Profile: who uses the server, with Cancel and Save', async () => {
    await setup()
    expect(screen.getByRole('dialog', { name: 'User Profile' })).toBeInTheDocument()
    expect(screen.getByLabelText('Display Name')).toHaveValue('Harvey')
    expect(screen.getByText('Signs your activity and comments.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeInTheDocument()
  })

  it('saves only what changed on Save, and closes', async () => {
    const { updateProfile, onclose } = await setup()
    const name = screen.getByLabelText('Display Name')
    await userEvent.clear(name)
    await userEvent.type(name, 'Harv')
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    expect(updateProfile).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(updateProfile).toHaveBeenCalledWith({ display_name: 'Harv', role: 'Maker' })
  })

  it('adds and removes areas of expertise, Enter adding rather than saving', async () => {
    const { updateProfile, onclose } = await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Add an area of expertise' }), 'Svelte{Enter}')
    expect(screen.getByText('Svelte')).toBeInTheDocument()
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Remove Go' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(updateProfile).toHaveBeenCalledWith({ expertise: ['Svelte'] }))
  })

  it('throws the changes away on Cancel', async () => {
    const { updateProfile, onclose } = await setup()
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(updateProfile).not.toHaveBeenCalled()
  })

  it('stays open, with what was typed, when the profile could not be saved', async () => {
    const { onclose } = await setup({ server: { updateProfile: async () => Promise.reject(new Error('disk full')) } })
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(toasts.items.at(-1)?.message).toBe("Couldn't save the profile: disk full"))
    expect(onclose).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Role')).toHaveValue('Maker')
  })

  it('says why the profile could not be read, and reads it again', async () => {
    const getProfile = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(profile)
    await setup({ server: { getProfile } })
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load the profile: offline")
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText('Display Name')).toHaveValue('Harvey')
  })
})
