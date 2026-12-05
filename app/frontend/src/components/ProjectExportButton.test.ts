import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectExport, RepoApi } from '../lib/api/contract.gen'
import * as download from '../lib/download'
import { toasts } from '../lib/toast.svelte'
import { NOW, openVault } from './cardFixtures'
import ProjectExportButton from './ProjectExportButton.svelte'

const project = { id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', position: 0, created_at: NOW, updated_at: NOW }
const exported: ProjectExport = { format_version: 1, exported_at: NOW, source: 'bruv', brand_slug: 'good-egg', stream_slug: 'apps', project, categories: [], labels: [], cards: [] }

async function setup(repo: Partial<RepoApi> = {}) {
  const saved = vi.spyOn(download, 'downloadText').mockImplementation(() => undefined)
  const exportProject = vi.fn(async (_projectId: string) => exported)
  const { vault } = await openVault({}, { getProjectView: async () => ({ project, tags: [], categories: [] }), exportProject, ...repo })
  await vault.showProject('p1')
  render(ProjectExportButton, { vault })
  return { saved, exportProject }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  vi.restoreAllMocks()
})

describe('ProjectExportButton', () => {
  it('saves the project on show as a JSON file named for it, and says so', async () => {
    const { saved, exportProject } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Export project…' }))
    await waitFor(() => expect(saved).toHaveBeenCalledTimes(1))
    expect(exportProject).toHaveBeenCalledExactlyOnceWith('p1')
    expect(saved).toHaveBeenCalledWith('bruv-export.json', JSON.stringify(exported, null, 2), 'application/json;charset=utf-8')
    expect(messages()).toEqual(['Exported to bruv-export.json'])
  })

  it('is busy, and takes no second press, while the project is read', async () => {
    let finish = (): void => undefined
    const exportProject = vi.fn(() => new Promise<ProjectExport>((resolve) => (finish = () => resolve(exported))))
    const { saved } = await setup({ exportProject })
    await userEvent.click(screen.getByRole('button', { name: 'Export project…' }))
    const busy = await screen.findByRole('button', { name: 'Loading…' })
    expect(busy).toBeDisabled()
    finish()
    expect(await screen.findByRole('button', { name: 'Export project…' })).toBeEnabled()
    expect(exportProject).toHaveBeenCalledTimes(1)
    expect(saved).toHaveBeenCalledTimes(1)
  })

  it('says why when the project could not be exported, and saves nothing', async () => {
    const { saved } = await setup({ exportProject: async () => Promise.reject(new Error('disk gone')) })
    await userEvent.click(screen.getByRole('button', { name: 'Export project…' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't export the project: disk gone"]))
    expect(saved).not.toHaveBeenCalled()
  })
})
