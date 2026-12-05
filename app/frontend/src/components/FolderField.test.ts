import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { session } from '../lib/session.svelte'
import { desktopSession, elsewhere } from '../lib/thisComputer.fixtures'
import FolderField from './FolderField.svelte'

const field = () => screen.getByRole('textbox')
const browse = () => screen.getByRole('button', { name: 'Browse' })

beforeEach(() => session.close())

describe('FolderField', () => {
  it('takes a typed path', async () => {
    render(FolderField, { id: 'f', value: '', label: 'Folder', placeholder: 'D:\\Work' })
    expect(field()).toHaveAttribute('placeholder', 'D:\\Work')
    await userEvent.type(field(), '/vaults/home')
    expect(field()).toHaveValue('/vaults/home')
  })

  it('keeps Browse visible in a browser, off, and says why', () => {
    render(FolderField, { id: 'f', value: '', label: 'Folder' })
    expect(browse()).toBeDisabled()
    expect(browse()).toHaveAttribute('title', 'Browse is for a folder on this computer, in the desktop app using its own vaults. Here, type or paste the path.')
  })

  it('keeps Browse off in the desktop app using another server: the folder is on that server', async () => {
    await desktopSession({}, elsewhere)
    render(FolderField, { id: 'f', value: '', label: 'Folder' })
    expect(browse()).toBeDisabled()
    expect(browse()).toHaveAttribute('title', 'Browse is for a folder on this computer, in the desktop app using its own vaults. Here, type or paste the path.')
  })

  it("fills in the folder picked in the system's dialog", async () => {
    const getFolderChoice = vi.fn(async () => 'D:\\Vaults\\Home')
    await desktopSession({ getFolderChoice })
    render(FolderField, { id: 'f', value: '', label: 'Vault folder' })
    expect(browse()).not.toHaveAttribute('title')
    await userEvent.click(browse())
    expect(getFolderChoice).toHaveBeenCalledExactlyOnceWith('Vault folder')
    expect(field()).toHaveValue('D:\\Vaults\\Home')
  })

  it('keeps what was typed when the dialog is closed without choosing', async () => {
    await desktopSession({ getFolderChoice: async () => '' })
    render(FolderField, { id: 'f', value: '/typed', label: 'Folder' })
    await userEvent.click(browse())
    expect(field()).toHaveValue('/typed')
  })

  it('is off altogether while its form is busy', async () => {
    await desktopSession()
    render(FolderField, { id: 'f', value: '', label: 'Folder', disabled: true })
    expect(field()).toBeDisabled()
    expect(browse()).toBeDisabled()
  })
})
