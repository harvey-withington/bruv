import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardTypeInfo } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import * as download from '../lib/download'
import { cardTypes, openVault } from './cardFixtures'
import CardTypesDialog from './CardTypesDialog.svelte'

const idea: CardTypeInfo = { id: 'idea', label: 'Idea', color: 'red', description: 'A thought', template_id: 't1', builtin: false }
const templates = [{ id: 't1', name: 'Pitch', blocks: [] }]
const catalog = { listCardTypes: async () => [...cardTypes, idea], listCardTemplates: async () => templates }

beforeEach(() => {
  confirmState.answer(false)
  vi.restoreAllMocks()
})

describe('CardTypesDialog', () => {
  it('lists the vault\'s own types, the templates and the built-in types', async () => {
    const { vault } = await openVault({}, catalog)
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    const own = within(screen.getByRole('region', { name: 'Your types' }))
    expect(own.getByText('Idea')).toBeTruthy()
    expect(own.getByText('Pitch')).toBeTruthy()
    expect(within(screen.getByRole('region', { name: 'Templates' })).getByText('Idea')).toBeTruthy()
    const builtin = within(screen.getByRole('region', { name: 'Built-in types' }))
    expect(builtin.getByText('Task')).toBeTruthy()
    expect(builtin.queryByRole('button', { name: 'Delete Task' })).toBeNull()
  })

  it('says so when the vault has no types or templates of its own', async () => {
    const { vault } = await openVault()
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    expect(screen.getByText(/No types of your own yet/)).toBeTruthy()
    expect(screen.getByText(/No templates yet/)).toBeTruthy()
  })

  it('asks before deleting a type', async () => {
    const deleteCardType = vi.fn(async () => undefined)
    const { vault } = await openVault({}, { ...catalog, deleteCardType })
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Delete Idea' }))
    expect(confirmState.pending?.title).toBe('Delete the type "Idea"?')
    expect(deleteCardType).not.toHaveBeenCalled()
    confirmState.answer(true)
    await vi.waitFor(() => expect(deleteCardType).toHaveBeenCalledWith('idea'))
  })

  it('opens a type to edit and a new template to write', async () => {
    const { vault } = await openVault({}, catalog)
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Edit Idea' }))
    expect(screen.getByRole('dialog', { name: 'Edit type' })).toBeTruthy()
    await userEvent.click(within(screen.getByRole('dialog', { name: 'Edit type' })).getByRole('button', { name: 'Cancel' }))
    await userEvent.click(screen.getByRole('button', { name: 'New template' }))
    expect(screen.getByRole('dialog', { name: 'New template' })).toBeTruthy()
  })

  it('exports the types as a file', async () => {
    const doc = { format: 'bruv-card-types', version: 1, types: [], templates: [] }
    const saved = vi.spyOn(download, 'downloadText').mockImplementation(() => undefined)
    const { vault } = await openVault({}, { exportCardTypes: async () => doc })
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Export' }))
    await vi.waitFor(() => expect(saved).toHaveBeenCalledWith('bruv-card-types.json', JSON.stringify(doc, null, 2)))
  })
})
