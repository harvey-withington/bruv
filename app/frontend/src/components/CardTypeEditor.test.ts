import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CardTypeEdit, CardTypeInfo } from '../lib/api/contract.gen'
import { cardTypes, openVault } from './cardFixtures'
import CardTypeEditor from './CardTypeEditor.svelte'

const idea: CardTypeInfo = { id: 'idea', label: 'Idea', color: 'red', description: 'A thought', builtin: false }
const templates = [{ id: 't1', name: 'Bug report', blocks: [] }]

describe('CardTypeEditor', () => {
  it('creates a type from what was typed, once it has a name', async () => {
    const createCardType = vi.fn(async () => idea)
    const onclose = vi.fn()
    const { vault } = await openVault({}, { createCardType, listCardTemplates: async () => templates })
    render(CardTypeEditor, { vault, type: null, onclose })
    const save = screen.getByRole('button', { name: 'Save' })
    expect(save).toHaveProperty('disabled', true)

    await userEvent.type(screen.getByLabelText('Name'), 'Idea')
    await userEvent.click(screen.getByRole('radio', { name: '#22c55e' }))
    await userEvent.selectOptions(screen.getByLabelText('Template'), 'Bug report')
    await userEvent.type(screen.getByLabelText('Description'), 'A thought{Enter}')

    expect(createCardType).toHaveBeenCalledWith({ label: 'Idea', color: '#22c55e', icon: '', template_id: 't1', description: 'A thought', ai_hint: '' })
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
  })

  it('changes only the look and template of a built-in type', async () => {
    const updateCardType = vi.fn(async (_id: string, _edit: CardTypeEdit) => cardTypes[0]!)
    const { vault } = await openVault({}, { updateCardType })
    render(CardTypeEditor, { vault, type: cardTypes[0]!, onclose: vi.fn() })
    expect(screen.getByLabelText('Name')).toHaveProperty('disabled', true)
    expect(screen.queryByLabelText('Description')).toBeNull()

    await userEvent.click(screen.getByRole('radio', { name: '#ef4444' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateCardType).toHaveBeenCalledWith('task', { color: '#ef4444', icon: '', template_id: '' })
  })

  it('stays open when the save fails', async () => {
    const onclose = vi.fn()
    const { vault } = await openVault({}, { updateCardType: async () => Promise.reject(new Error('disk full')) })
    render(CardTypeEditor, { vault, type: idea, onclose })
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await vi.waitFor(() => expect(screen.getByRole('button', { name: 'Save' })).toHaveProperty('disabled', false))
    expect(onclose).not.toHaveBeenCalled()
  })
})
