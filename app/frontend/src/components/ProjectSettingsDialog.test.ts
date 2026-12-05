import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CategoryView, Project, ProjectView, RepoApi } from '../lib/api/contract.gen'
import { toasts } from '../lib/toast.svelte'
import { NOW, openVault } from './cardFixtures'
import ProjectSettingsDialog from './ProjectSettingsDialog.svelte'

const project: Project = { id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', description: 'The board', position: 0, created_at: NOW, updated_at: NOW }
const category = (id: string, name: string, patch: Partial<CategoryView> = {}): CategoryView => ({ id, project_id: 'p1', name, slug: id, position: 0, created_at: NOW, updated_at: NOW, cards: [], ...patch })
const view = (): ProjectView => ({ project, tags: [], categories: [category('todo', 'To do'), category('done', 'Done', { accepted_types: ['task'] })] })

async function setup(repo: Partial<RepoApi> = {}) {
  const { vault } = await openVault({}, { getProjectView: async () => view(), ...repo })
  await vault.showProject('p1')
  const onclose = vi.fn()
  render(ProjectSettingsDialog, { vault, onclose })
  return { vault, onclose }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
})

describe('ProjectSettingsDialog', () => {
  it('shows the project, its categories and Export, as 1.0 did', async () => {
    await setup()
    const dialog = screen.getByRole('dialog', { name: 'Project Settings' })
    for (const text of ['Project Info', 'Backup & portability', 'Save this project (cards, categories, comments) as a single JSON file.']) {
      expect(within(dialog).getByText(text)).toBeInTheDocument()
    }
    expect(within(dialog).getByRole('heading', { name: 'Categories 2' })).toBeInTheDocument()
    expect(screen.getByLabelText('Name')).toHaveValue('BRUV')
    expect(screen.getByLabelText('Description')).toHaveValue('The board')
    expect(screen.getByLabelText('Description')).toHaveAttribute('placeholder', 'What is this project about?')
    expect(screen.getByRole('button', { name: /To do/ })).toHaveTextContent('All types')
    expect(screen.getByRole('button', { name: /Done/ })).toHaveTextContent('1 types')
    expect(screen.getByRole('button', { name: 'Export project…' })).toBeEnabled()
  })

  it('renames the project as the field is left, and says so', async () => {
    const updateProject = vi.fn(async () => ({ ...project, name: 'BRUV 2' }))
    await setup({ updateProject })
    await userEvent.type(screen.getByLabelText('Name'), ' 2{Enter}')
    expect(updateProject).toHaveBeenCalledExactlyOnceWith('p1', { name: 'BRUV 2' })
    await waitFor(() => expect(messages()).toEqual(['Project settings saved']))
  })

  it('says why a rename failed', async () => {
    await setup({ updateProject: async () => Promise.reject(new Error('disk full')) })
    await userEvent.type(screen.getByLabelText('Name'), ' 2{Enter}')
    await waitFor(() => expect(messages()).toEqual(["Couldn't rename that: disk full"]))
  })

  it('opens one category at a time and saves what is changed in it', async () => {
    const updateCategory = vi.fn(async () => category('todo', 'To do'))
    await setup({ updateCategory })
    await userEvent.click(screen.getByRole('button', { name: /To do/ }))
    expect(screen.getByLabelText('Category name')).toHaveValue('To do')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Reference' }))
    expect(updateCategory).toHaveBeenCalledExactlyOnceWith('todo', { accepted_types: ['task'] })
    await userEvent.click(screen.getByRole('button', { name: /Done/ }))
    expect(screen.getByLabelText('Category name')).toHaveValue('Done')
  })

  it("picks a category's icon in 1.0's icon picker", async () => {
    await setup()
    const [first] = screen.getAllByRole('button', { name: 'Pick icon' }) as [HTMLElement]
    await userEvent.click(first)
    expect(await screen.findByRole('dialog', { name: 'Pick icon' })).toBeInTheDocument()
  })

  it('closes on Escape with nothing being typed', async () => {
    const { onclose } = await setup()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalledOnce()
  })
})
