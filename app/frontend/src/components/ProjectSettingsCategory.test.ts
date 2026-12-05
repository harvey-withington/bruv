import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CategoryView } from '../lib/api/contract.gen'
import { cardTypes, NOW } from './cardFixtures'
import ProjectSettingsCategory from './ProjectSettingsCategory.svelte'

const todo: CategoryView = { id: 'todo', project_id: 'p1', name: 'To do', slug: 'todo', description: 'Next up', position: 0, created_at: NOW, updated_at: NOW, cards: [] }

function setup(patch: Partial<CategoryView> = {}, expanded = false) {
  const props = { category: { ...todo, ...patch }, cardTypes, zone: 'z', expanded, ontoggle: vi.fn(), onedit: vi.fn(), onicon: vi.fn() }
  render(ProjectSettingsCategory, props)
  return props
}

describe('ProjectSettingsCategory', () => {
  it('shows the name and that it takes any type, folded', async () => {
    const { ontoggle, onicon } = setup()
    const header = screen.getByRole('button', { name: /To do/ })
    expect(header).toHaveTextContent('To do All types')
    expect(header).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByLabelText('Category name')).toBeNull()
    await userEvent.click(header)
    expect(ontoggle).toHaveBeenCalledOnce()
    await userEvent.click(screen.getByRole('button', { name: 'Pick icon' }))
    expect(onicon).toHaveBeenCalledOnce()
  })

  it('counts the types it takes when only some', () => {
    setup({ accepted_types: ['task'] })
    expect(screen.getByText('1 types')).toBeInTheDocument()
  })

  it('opened, saves a new name and description as they are left', async () => {
    const { onedit } = setup({}, true)
    const name = screen.getByLabelText('Category name')
    expect(name).toHaveValue('To do')
    await userEvent.clear(name)
    await userEvent.type(name, 'Soon{Enter}')
    expect(onedit).toHaveBeenCalledWith({ name: 'Soon' })
    const description = screen.getByLabelText('Description')
    expect(description).toHaveValue('Next up')
    await userEvent.clear(description)
    await userEvent.type(description, 'Later{Enter}')
    expect(onedit).toHaveBeenLastCalledWith({ description: 'Later' })
  })

  it('keeps the name when it is emptied', async () => {
    const { onedit } = setup({}, true)
    await userEvent.clear(screen.getByLabelText('Category name'))
    await userEvent.keyboard('{Enter}')
    expect(onedit).not.toHaveBeenCalled()
  })

  it('saves the types it takes', async () => {
    const { onedit } = setup({}, true)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Reference' }))
    expect(onedit).toHaveBeenCalledExactlyOnceWith({ accepted_types: ['task'] })
  })
})
