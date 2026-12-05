import { fireEvent, render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import { attached, inspection, template, workspaceVault } from '../../lib/workspace/fixtures'
import FolderTemplateEditorDialog from './FolderTemplateEditorDialog.svelte'

async function setup(issues: string[] = []) {
  const updateFolderTemplate = vi.fn<RepoApi['updateFolderTemplate']>(async () => undefined)
  const { vault } = await workspaceVault(attached(), { updateFolderTemplate, getFolderTemplateInspection: async () => inspection({ issues }) })
  const onclose = vi.fn()
  render(FolderTemplateEditorDialog, { vault, template: template('tpl-1'), onclose })
  return { updateFolderTemplate, onclose, save: screen.getByRole('button', { name: 'Save' }) }
}

/** The rows of what the template asks for. */
const params = () => screen.getAllByRole('listitem')

beforeEach(() => (toasts.items = []))

describe('FolderTemplateEditorDialog', () => {
  it('edits a draft, and saves the whole descriptor', async () => {
    const { updateFolderTemplate, onclose, save } = await setup()
    await fireEvent.input(screen.getAllByLabelText('Name')[0]!, { target: { value: ' Film script ' } })
    await fireEvent.input(screen.getByLabelText('Default target path'), { target: { value: 'scripts' } })
    await userEvent.click(save)
    expect(updateFolderTemplate).toHaveBeenCalledExactlyOnceWith('tpl-1', {
      name: 'Film script',
      description: 'A Fountain screenplay with a title page.',
      default_target_path: 'scripts',
      parameters: [{ name: 'title', type: 'text', prompt: 'Screenplay title?', placeholder: 'e.g. Brick and Steel', default_value: null, match: null, replace_in_file_names: true, replace_in_files: true }],
    })
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Template saved'])
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('adds and removes what the template asks for', async () => {
    const { updateFolderTemplate, save } = await setup()
    expect(params()).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Add parameter' }))
    expect(params()).toHaveLength(2)
    await fireEvent.input(within(params()[1]!).getByLabelText('Name'), { target: { value: 'author' } })
    await userEvent.click(screen.getByRole('button', { name: 'Remove title' }))
    await userEvent.click(save)
    expect(updateFolderTemplate.mock.lastCall?.[1].parameters.map((param) => param.name)).toEqual(['author'])
  })

  it('shows no parameters, as 1.0 did, when the template asks for nothing', async () => {
    await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Remove title' }))
    expect(screen.queryAllByRole('listitem')).toHaveLength(0)
    expect(screen.getByRole('button', { name: 'Add parameter' })).toBeInTheDocument()
  })

  it('needs a name', async () => {
    const { save } = await setup()
    await fireEvent.input(screen.getAllByLabelText('Name')[0]!, { target: { value: '  ' } })
    expect(save).toBeDisabled()
  })

  it('shows what the server finds wrong with the template', async () => {
    await setup(['{year} is used in a file name but never asked for.'])
    expect(await screen.findByText('{year} is used in a file name but never asked for.')).toBeInTheDocument()
  })

  it('says why it could not be saved, and stays open with the draft', async () => {
    const { updateFolderTemplate, onclose, save } = await setup()
    updateFolderTemplate.mockRejectedValueOnce(new Error('read-only vault'))
    await userEvent.click(save)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save the template: read-only vault")
    expect(onclose).not.toHaveBeenCalled()
  })

  it('throws the draft away when cancelled', async () => {
    const { updateFolderTemplate, onclose } = await setup()
    await fireEvent.input(screen.getAllByLabelText('Name')[0]!, { target: { value: 'Changed' } })
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
    expect(updateFolderTemplate).not.toHaveBeenCalled()
  })
})
