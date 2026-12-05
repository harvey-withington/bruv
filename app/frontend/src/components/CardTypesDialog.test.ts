import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardTypeInfo } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import * as download from '../lib/download'
import { toasts } from '../lib/toast.svelte'
import { cardTypes, openVault } from './cardFixtures'
import CardTypesDialog from './CardTypesDialog.svelte'

const idea: CardTypeInfo = { id: 'idea', label: 'Idea', color: 'red', description: 'A thought', template_id: 't1', builtin: false }
const templates = [{ id: 't1', name: 'Pitch', blocks: [] }]
const catalog = { listCardTypes: async () => [...cardTypes, idea], listCardTemplates: async () => templates }

beforeEach(() => {
  confirmState.answer(false)
  toasts.items = []
  vi.restoreAllMocks()
})

describe('CardTypesDialog', () => {
  it("lists the vault's own types, the built-in types and the templates", async () => {
    const { vault } = await openVault({}, catalog)
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    expect(screen.getByRole('dialog', { name: 'Card Types' })).toBeTruthy()
    const own = within(screen.getByRole('region', { name: 'Your Card Types' }))
    expect(own.getByText('Idea')).toBeTruthy()
    expect(own.getByText('A thought')).toBeTruthy()
    expect(within(screen.getByRole('region', { name: 'Templates' })).getByText('Pitch')).toBeTruthy()
    const builtin = within(screen.getByRole('region', { name: 'Built-in Types' }))
    expect(builtin.getByText('Task')).toBeTruthy()
    expect(builtin.getAllByText('Built-in').length).toBeGreaterThan(0)
    expect(builtin.queryByRole('button', { name: 'Delete Task' })).toBeNull()
  })

  it('says so when the vault has no types or templates of its own', async () => {
    const { vault } = await openVault()
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    expect(screen.getByText('No custom card types yet.')).toBeTruthy()
    expect(screen.getByText('No templates yet.')).toBeTruthy()
  })

  it('asks before deleting a type', async () => {
    const deleteCardType = vi.fn(async () => undefined)
    const { vault } = await openVault({}, { ...catalog, deleteCardType })
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Delete Idea' }))
    expect(confirmState.pending?.title).toBe('Delete card type "Idea"? Existing cards of this type will keep their blocks.')
    expect(deleteCardType).not.toHaveBeenCalled()
    confirmState.answer(true)
    await vi.waitFor(() => expect(deleteCardType).toHaveBeenCalledWith('idea'))
  })

  it('opens a type to edit, a new type and a new template', async () => {
    const { vault } = await openVault({}, catalog)
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Edit Idea' }))
    const editor = screen.getByRole('dialog', { name: 'Edit Card Type' })
    await userEvent.click(within(editor).getByRole('button', { name: 'Cancel' }))
    await userEvent.click(screen.getByRole('button', { name: 'Add type' }))
    await userEvent.click(within(screen.getByRole('dialog', { name: 'New Card Type' })).getByRole('button', { name: 'Cancel' }))
    await userEvent.click(screen.getByRole('button', { name: 'New template' }))
    expect(screen.getByRole('dialog', { name: 'New Template' })).toBeTruthy()
  })

  it('exports the types as a file from the header', async () => {
    const doc = { format: 'bruv-card-types', version: 1, types: [], templates: [] }
    const saved = vi.spyOn(download, 'downloadText').mockImplementation(() => undefined)
    const { vault } = await openVault({}, { exportCardTypes: async () => doc })
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Export card types to a portable file' }))
    await vi.waitFor(() => expect(saved).toHaveBeenCalledWith('bruv-card-types.json', JSON.stringify(doc, null, 2)))
    expect(toasts.items.at(-1)?.message).toBe('Card types exported successfully')
  })

  it('opens the import from the header', async () => {
    const { vault } = await openVault()
    render(CardTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Import card types from another vault or file' }))
    expect(screen.getByRole('dialog', { name: 'Import card types' })).toBeTruthy()
  })
})
