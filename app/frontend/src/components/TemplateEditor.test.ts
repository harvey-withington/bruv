import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardTemplate, CardTemplateDraft, CardTemplateEdit } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import { openVault } from './cardFixtures'
import TemplateEditor from './TemplateEditor.svelte'

const bug: CardTemplate = { id: 't1', name: 'Bug report', blocks: [{ id: 'b1', type: 'text', label: 'Steps', key: 'steps', value: '' }] }

beforeEach(() => confirmState.answer(false))

describe('TemplateEditor', () => {
  it('creates a template whose added blocks get keys', async () => {
    const createCardTemplate = vi.fn(async (draft: CardTemplateDraft) => ({ id: 't2', ...draft }))
    const onclose = vi.fn()
    const { vault } = await openVault({}, { createCardTemplate })
    render(TemplateEditor, { vault, template: null, onclose })
    await userEvent.type(screen.getByLabelText('Template Name'), 'Recipe')
    await userEvent.click(screen.getByRole('button', { name: 'Add block' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Checklist' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    const draft = createCardTemplate.mock.lastCall![0]
    expect(draft.name).toBe('Recipe')
    expect(draft.blocks).toMatchObject([{ type: 'checklist', label: 'Checklist', key: 'checklist' }])
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
  })

  it('saves nothing until Save, then the template as edited', async () => {
    const updateCardTemplate = vi.fn(async (_id: string, _edit: CardTemplateEdit) => bug)
    const { vault } = await openVault({}, { updateCardTemplate })
    render(TemplateEditor, { vault, template: bug, onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Delete block' }))
    confirmState.answer(true)
    await vi.waitFor(() => expect(screen.queryByRole('listitem', { name: 'Steps' })).toBeNull())
    expect(updateCardTemplate).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateCardTemplate).toHaveBeenCalledWith('t1', { name: 'Bug report', blocks: [] })
  })

  it('asks before throwing changes away', async () => {
    const onclose = vi.fn()
    const { vault } = await openVault()
    render(TemplateEditor, { vault, template: bug, onclose })
    await userEvent.type(screen.getByLabelText('Template Name'), ' v2')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(confirmState.pending?.title).toBe('Discard the changes to this template?')
    expect(onclose).not.toHaveBeenCalled()
    confirmState.answer(true)
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
  })

  it('closes at once when nothing changed', async () => {
    const onclose = vi.fn()
    const { vault } = await openVault()
    render(TemplateEditor, { vault, template: bug, onclose })
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
  })

  it("shows 1.0's badge, the types using it, and a line while it has no blocks", async () => {
    const { vault } = await openVault()
    vault.cardTypes = [{ id: 'bug', label: 'Bug', color: '#ef4444', description: '', builtin: false, template_id: 't1' }]
    render(TemplateEditor, { vault, template: { ...bug, blocks: [] }, onclose: vi.fn() })
    expect(screen.getByText('Template')).toBeInTheDocument()
    expect(screen.getByText('Edit Template')).toBeInTheDocument()
    expect(screen.getByText('Used by')).toBeInTheDocument()
    expect(screen.getByText('Bug')).toBeInTheDocument()
    expect(screen.getByText('No blocks yet. Add one below.')).toBeInTheDocument()
  })

  it('lists each block as a row, and keeps what Pre-populate sets until Save', async () => {
    const updateCardTemplate = vi.fn(async (_id: string, _edit: CardTemplateEdit) => bug)
    const { vault } = await openVault({}, { updateCardTemplate })
    render(TemplateEditor, { vault, template: { ...bug, blocks: [{ ...bug.blocks[0]!, value: 'Repro' }] }, onclose: vi.fn() })
    expect(screen.getByRole('listitem', { name: 'Steps' })).toHaveTextContent('Text')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pre-populate' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateCardTemplate).toHaveBeenCalledWith('t1', { name: 'Bug report', blocks: [{ id: 'b1', type: 'text', label: 'Steps', key: 'steps', value: '' }] })
  })
})
