import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { editorView, typeText } from '../../lib/editor/editor.fixtures'
import { session } from '../../lib/session.svelte'
import { desktopSession, elsewhere } from '../../lib/thisComputer.fixtures'
import { toasts } from '../../lib/toast.svelte'
import { attached, checkout, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspaceFileViewer from './WorkspaceFileViewer.svelte'

async function setup(path = 'notes/today.md', repo: Partial<RepoApi> = {}) {
  const updateWorkspaceFile = vi.fn<RepoApi['updateWorkspaceFile']>(async () => ({ diverged: false, stamp: { hash: 'h2', size: 9 } }))
  const getWorkspaceFileStamp = vi.fn<RepoApi['getWorkspaceFileStamp']>(async () => ({ hash: 'h1', size: 7 }))
  const { vault } = await workspaceVault(attached(), { getWorkspaceFile: async () => ({ content: '# Today', stamp: { hash: 'h1', size: 7 } }), getWorkspaceFileStamp, updateWorkspaceFile, ...repo })
  const onclose = vi.fn()
  render(WorkspaceFileViewer, { vault, file: { projectId: 'p1', path }, onclose })
  return { updateWorkspaceFile, getWorkspaceFileStamp, onclose, workspaceId: vault.workspaces.workspace?.id ?? '' }
}

const editor = (name = 'today.md') => editorView(name)
const text = async (name?: string) => (await editor(name)).state.doc.toString()

beforeEach(() => {
  localStorage.clear()
  session.close()
  toasts.items = []
  confirmState.answer(false)
})

describe('WorkspaceFileViewer', () => {
  it('opens a Markdown file to edit, with its preview beside it', async () => {
    await setup()
    expect(screen.getByRole('dialog', { name: 'today.md' })).toBeInTheDocument()
    expect(await text()).toBe('# Today')
    expect(screen.getByRole('region', { name: 'Preview' })).toContainElement(screen.getByRole('heading', { name: 'Today' }))
    expect(screen.getByText('notes/today.md')).toBeInTheDocument()
  })

  it('keeps the layout chosen for the format on the device', async () => {
    await setup()
    await editor()
    await userEvent.click(screen.getByRole('button', { name: 'Preview' }))
    expect(screen.getByRole('group', { name: 'Text of today.md', hidden: true }).parentElement).not.toBeVisible()
    expect(localStorage.getItem('bruv-document-prefs')).toBe('{"layouts":{"markdown":"preview"},"outline":true}')
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }))
    expect(screen.queryByRole('region', { name: 'Preview' })).toBeNull()
  })

  it('previews any other text file as its plain text, as 1.0 did', async () => {
    await setup('notes/plan.txt')
    expect(await text('plan.txt')).toBe('# Today')
    expect(screen.getByRole('group', { name: 'Layout' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent('# Today')
    expect(screen.queryByRole('heading', { name: 'Today' })).toBeNull()
    expect(screen.getByText('Plain text')).toBeInTheDocument()
  })

  it('says where the cursor is', async () => {
    await setup()
    typeText(await editor(), '# Today\nab')
    expect(await screen.findByText('Ln 2, Col 3')).toBeInTheDocument()
  })

  it('saves on Ctrl+S with the hash the file was read with', async () => {
    const { updateWorkspaceFile } = await setup()
    typeText(await editor(), '# Tomorrow')
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    await waitFor(() => expect(updateWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'notes/today.md', '# Tomorrow', 'h1'))
    // The toolbar flashes it, as 1.0's did, and the status line keeps saying it.
    expect(await screen.findAllByText('Saved')).toHaveLength(2)
  })

  it('saves what was typed before it closes', async () => {
    const { updateWorkspaceFile, onclose } = await setup()
    typeText(await editor(), '# Tomorrow')
    await userEvent.click(screen.getByTitle('Close'))
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
    expect(updateWorkspaceFile).toHaveBeenCalledTimes(1)
  })

  it('throws away what could not be saved only when the user says so', async () => {
    const { onclose } = await setup('notes/today.md', { updateWorkspaceFile: async () => Promise.reject(new Error('disk full')) })
    typeText(await editor(), '# Tomorrow')
    await userEvent.click(screen.getByTitle('Close'))
    await waitFor(() => expect(confirmState.pending?.message).toBe("Your changes to today.md couldn't be saved. Close anyway and lose them?"))
    confirmState.answer(false)
    await Promise.resolve()
    expect(onclose).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't save: disk full")
    await userEvent.click(screen.getByTitle('Close'))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
  })

  it('asks which version wins when another program changed the file under unsaved edits', async () => {
    const { updateWorkspaceFile } = await setup('notes/today.md')
    updateWorkspaceFile.mockResolvedValueOnce({ diverged: true, stamp: { hash: 'theirs', size: 3 } })
    typeText(await editor(), '# Mine')
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    expect(await screen.findByRole('alertdialog', { name: 'today.md changed on disk' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Overwrite' }))
    // An empty hash writes over whatever is there.
    await waitFor(() => expect(updateWorkspaceFile).toHaveBeenLastCalledWith('p1', 'notes/today.md', '# Mine', ''))
    expect(screen.queryByRole('alertdialog')).toBeNull()
  })

  it('reads the file again when it changed on disk and nothing would be lost', async () => {
    const { getWorkspaceFileStamp } = await setup()
    await editor()
    getWorkspaceFileStamp.mockResolvedValueOnce({ hash: 'theirs', size: 3 })
    await fireEvent.focus(window)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(['today.md was updated from disk']))
  })

  it('says why a file could not be opened', async () => {
    await setup('song.wav', { getWorkspaceFile: async () => Promise.reject(new Error('song.wav is not a text file')) })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't open song.wav: song.wav is not a text file")
  })

  it('in a browser keeps what only the desktop app can do visible, off, and says why', async () => {
    await setup()
    for (const name of ['Open in default app', 'Reveal in file manager']) {
      expect(screen.getByRole('button', { name })).toBeDisabled()
      expect(screen.getByRole('button', { name })).toHaveAttribute('title', 'Only in the desktop app: the files have to be on this computer.')
    }
  })

  it('in the desktop app opens the file in its own program and shows it in its folder', async () => {
    const applyWorkspaceOpen = vi.fn(async () => {})
    const applyWorkspaceReveal = vi.fn(async () => {})
    await desktopSession({ applyWorkspaceOpen, applyWorkspaceReveal })
    await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Open in default app' }))
    expect(applyWorkspaceOpen).toHaveBeenCalledExactlyOnceWith('r1', 'p1', 'notes/today.md')
    await userEvent.click(screen.getByRole('button', { name: 'Reveal in file manager' }))
    expect(applyWorkspaceReveal).toHaveBeenCalledExactlyOnceWith('r1', 'p1', 'notes/today.md')
  })

  it('in the desktop app using another server says a copy is needed, until this computer has one', async () => {
    await desktopSession({ getWorkspaceCheckout: async () => checkout() }, elsewhere)
    await setup()
    for (const name of ['Open in default app', 'Reveal in file manager']) {
      expect(screen.getByRole('button', { name })).toBeDisabled()
      expect(screen.getByRole('button', { name })).toHaveAttribute('title', 'The files are on Home. Clone this workspace to this device, under Publish the workspace, to open them here.')
    }
  })

  it("opens and shows the file in this computer's copy of a workspace on another server", async () => {
    const applyWorkspaceCheckoutOpen = vi.fn(async () => {})
    const applyWorkspaceCheckoutReveal = vi.fn(async () => {})
    await desktopSession({ getWorkspaceCheckout: async () => checkout({ has_copy: true, local_path: 'D:/copies/song' }), applyWorkspaceCheckoutOpen, applyWorkspaceCheckoutReveal }, elsewhere)
    const { workspaceId } = await setup()
    await waitFor(() => expect(screen.getByRole('button', { name: 'Open in default app' })).toBeEnabled())
    await userEvent.click(screen.getByRole('button', { name: 'Open in default app' }))
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', workspaceId, 'notes/today.md')
    await userEvent.click(screen.getByRole('button', { name: 'Reveal in file manager' }))
    expect(applyWorkspaceCheckoutReveal).toHaveBeenCalledExactlyOnceWith('r1', workspaceId, 'notes/today.md')
  })
})
