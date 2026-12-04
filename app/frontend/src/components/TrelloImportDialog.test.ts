import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Preferences, RepoApi, TrelloBoardImport, TrelloImportResult } from '../lib/api/contract.gen'
import * as download from '../lib/download'
import { toasts } from '../lib/toast.svelte'
import { NOW, openVault } from './cardFixtures'
import { preferences } from './settingsFixtures'
import TrelloImportDialog from './TrelloImportDialog.svelte'

const BOARD = '{"id":"a","name":"Roadmap","lists":[],"cards":[]}'
const result: TrelloImportResult = {
  project: { id: 'p9', stream_id: 's1', brand_id: 'b1', name: 'Roadmap', slug: 'roadmap', position: 0, created_at: NOW, updated_at: NOW },
  categories: 3, cards: 12, tags: 4, comments: 7, attachments: 2, linked_attachments: 1, archived: 0, skipped_closed: 0,
}

async function setup(repo: Partial<RepoApi> = {}, saved: Partial<Preferences> = {}, picked: download.PickedFile | null = { name: 'roadmap.json', text: BOARD }) {
  vi.spyOn(download, 'pickFile').mockResolvedValue(picked)
  const createProjectFromTrello = vi.fn(async (_streamId: string, _draft: TrelloBoardImport) => result)
  const { vault } = await openVault({}, { createProjectFromTrello, ...repo })
  const getPreferences = vi.fn(async () => ({ ...preferences, ...saved }))
  const updatePreferences = vi.fn(async () => ({ ...preferences, ...saved }))
  const onimported = vi.fn()
  const onclose = vi.fn()
  render(TrelloImportDialog, { vault, server: { getPreferences, updatePreferences }, streamId: 's1', onimported, onclose })
  await waitFor(() => expect(getPreferences).toHaveBeenCalled())
  return { createProjectFromTrello, updatePreferences, onimported, onclose }
}

const submit = () => screen.getByRole('button', { name: 'Import' })
const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  vi.restoreAllMocks()
})

describe('TrelloImportDialog', () => {
  it('says where the project will go, and waits for a file', async () => {
    await setup()
    expect(screen.getByRole('dialog', { name: 'Import from Trello' })).toHaveTextContent('Makes a new project in Good Egg › Apps of a Trello board')
    expect(submit()).toBeDisabled()
    expect(submit()).toHaveAttribute('title', "Choose the board's export first")
    expect(screen.getByRole('radio', { name: /Keep them apart/ })).toBeChecked()
    expect(screen.getByRole('link', { name: 'trello.com/app-key' })).toBeInTheDocument()
  })

  it('imports the file chosen, toasts what was made and hands it back', async () => {
    const { createProjectFromTrello, updatePreferences, onimported } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /Choose a Trello JSON file…/ }))
    expect(await screen.findByText('roadmap.json')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('radio', { name: /Leave them out/ }))
    await userEvent.click(submit())
    await waitFor(() => expect(onimported).toHaveBeenCalledExactlyOnceWith(result))
    expect(createProjectFromTrello).toHaveBeenCalledExactlyOnceWith('s1', { json: BOARD, archive_mode: 'skip' })
    expect(updatePreferences).not.toHaveBeenCalled()
    expect(messages()).toEqual(['Imported "Roadmap". Categories: 3. Cards: 12. Tags: 4. Comments: 7. Attachments: 2. Attachments kept as links: 1.'])
  })

  it('takes a file dropped on it', async () => {
    const { createProjectFromTrello } = await setup()
    const zone = screen.getByRole('button', { name: /Choose a Trello JSON file…/ })
    await fireEvent.drop(zone, { dataTransfer: { files: [new File([BOARD], 'dropped.json')] } })
    expect(await screen.findByText('dropped.json')).toBeInTheDocument()
    await userEvent.click(submit())
    await waitFor(() => expect(createProjectFromTrello).toHaveBeenCalledWith('s1', { json: BOARD, archive_mode: 'archive' }))
  })

  it('starts on the saved key and token, sends and saves only the one changed', async () => {
    const { createProjectFromTrello, updatePreferences, onimported } = await setup({}, { trello_api_key: 'key-1', trello_api_token: 'token-1' })
    const key = screen.getByLabelText('API key')
    await waitFor(() => expect(key).toHaveValue('key-1'))
    expect(screen.getByLabelText('API token')).toHaveValue('token-1')
    await userEvent.clear(key)
    await userEvent.type(key, 'key-2')
    await userEvent.click(screen.getByRole('button', { name: /Choose a Trello JSON file…/ }))
    await screen.findByText('roadmap.json')
    await userEvent.click(submit())
    await waitFor(() => expect(onimported).toHaveBeenCalled())
    expect(createProjectFromTrello).toHaveBeenCalledExactlyOnceWith('s1', { json: BOARD, archive_mode: 'archive', api_key: 'key-2' })
    expect(updatePreferences).toHaveBeenCalledExactlyOnceWith({ trello_api_key: 'key-2' })
  })

  it('is plainly busy while the import runs, and cannot be closed', async () => {
    let finish = (): void => undefined
    const { onclose, onimported } = await setup({ createProjectFromTrello: () => new Promise((resolve) => (finish = () => resolve(result))) })
    await userEvent.click(screen.getByRole('button', { name: /Choose a Trello JSON file…/ }))
    await screen.findByText('roadmap.json')
    await userEvent.click(submit())
    expect(await screen.findByRole('status')).toHaveTextContent('Importing the board. This can take a while when it has files to download.')
    expect(screen.getByRole('button', { name: 'Importing…' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled()
    expect(screen.getByLabelText('API key')).toBeDisabled()
    await userEvent.keyboard('{Escape}')
    expect(onclose).not.toHaveBeenCalled()
    finish()
    await waitFor(() => expect(onimported).toHaveBeenCalled())
    expect(screen.queryByRole('status')).toBeNull()
  })

  it("shows the server's refusal, saves nothing and stays open", async () => {
    const refusal = "that's a single Trello card, not a board: import it with the Import card button on a category"
    const { updatePreferences, onimported } = await setup({ createProjectFromTrello: async () => Promise.reject(new Error(refusal)) }, { trello_api_key: 'key-1' })
    await userEvent.type(screen.getByLabelText('API token'), 'token-2')
    await userEvent.click(screen.getByRole('button', { name: /Choose a Trello JSON file…/ }))
    await screen.findByText('roadmap.json')
    await userEvent.click(submit())
    await waitFor(() => expect(messages()).toEqual([`Couldn't import that board: ${refusal}`]))
    expect(updatePreferences).not.toHaveBeenCalled()
    expect(onimported).not.toHaveBeenCalled()
    expect(submit()).toBeEnabled()
  })

  it('keeps the file it has when the picker is backed out of, and closes on Cancel', async () => {
    const { onclose } = await setup({}, {}, null)
    await userEvent.click(screen.getByRole('button', { name: /Choose a Trello JSON file…/ }))
    expect(submit()).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})
