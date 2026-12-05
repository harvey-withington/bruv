import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FolderTemplateInspection, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import { attached, inspection, template, workspaceVault } from '../../lib/workspace/fixtures'
import FolderTemplateImport from './FolderTemplateImport.svelte'

async function setup(found: Partial<FolderTemplateInspection> = {}) {
  const importFolderTemplate = vi.fn<RepoApi['importFolderTemplate']>(async () => template('tpl-new'))
  const getFolderTemplateInspection = vi.fn(async () => inspection(found))
  const { vault } = await workspaceVault(attached(), { importFolderTemplate, getFolderTemplateInspection })
  const onimported = vi.fn()
  render(FolderTemplateImport, { vault, onimported })
  await userEvent.click(screen.getByRole('button', { name: 'Import template folder…' }))
  return { importFolderTemplate, getFolderTemplateInspection, onimported, path: screen.getByLabelText('Template folder'), submit: screen.getByRole('button', { name: 'Import' }) }
}

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('FolderTemplateImport', () => {
  it('imports a template folder for every brand, or for the one chosen', async () => {
    const { importFolderTemplate, getFolderTemplateInspection, onimported, path, submit } = await setup()
    expect(submit).toBeDisabled()
    await userEvent.type(path, ' D:/Templates/Screenplay ')
    await userEvent.selectOptions(screen.getByLabelText('Who the template is for'), 'Good Egg')
    await userEvent.click(submit)
    await waitFor(() => expect(onimported).toHaveBeenCalledTimes(1))
    expect(getFolderTemplateInspection).toHaveBeenCalledExactlyOnceWith('D:/Templates/Screenplay')
    expect(importFolderTemplate).toHaveBeenCalledExactlyOnceWith('D:/Templates/Screenplay', 'b1')
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Template imported'])
    // Done, the line folds back into 1.0's button.
    expect(path).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Import template folder…' })).toBeInTheDocument()
  })

  it('imports on Enter, for every brand unless told otherwise', async () => {
    const { importFolderTemplate, path } = await setup()
    await userEvent.type(path, 'D:/Templates/Screenplay{Enter}')
    await waitFor(() => expect(importFolderTemplate).toHaveBeenCalledExactlyOnceWith('D:/Templates/Screenplay', ''))
  })

  it('refuses a folder that is no template', async () => {
    const { importFolderTemplate, path, submit } = await setup({ is_template: false })
    await userEvent.type(path, 'D:/Photos')
    await userEvent.click(submit)
    expect(await screen.findByRole('alert')).toHaveTextContent('That folder has no .ft/template.json')
    expect(importFolderTemplate).not.toHaveBeenCalled()
  })

  it('asks before copying a big template into the vault', async () => {
    const { importFolderTemplate, path, submit } = await setup({ large_warning: true, size_bytes: 300 * 1024 * 1024, issues: ['{year} is never asked for.'] })
    await userEvent.type(path, 'D:/Templates/Film')
    await userEvent.click(submit)
    await waitFor(() => expect(confirmState.pending?.title).toBe("This template is 300.0 MB — it will ride along with your vault's backup/sync. Import anyway?"))
    expect(screen.getByText('{year} is never asked for.')).toBeInTheDocument()
    confirmState.answer(false)
    await waitFor(() => expect(submit).toBeEnabled())
    expect(importFolderTemplate).not.toHaveBeenCalled()
    await userEvent.click(submit)
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(importFolderTemplate).toHaveBeenCalledTimes(1))
  })

  it('says why a template could not be imported', async () => {
    const { importFolderTemplate, onimported, path, submit } = await setup()
    importFolderTemplate.mockRejectedValueOnce(new Error('a template named Screenplay already exists'))
    await userEvent.type(path, 'D:/Templates/Screenplay')
    await userEvent.click(submit)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't import the template: a template named Screenplay already exists")
    expect(onimported).not.toHaveBeenCalled()
    expect(path).toHaveValue('D:/Templates/Screenplay')
  })
})
