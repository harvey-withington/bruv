import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardTypeEdit, CardTypeInfo } from '../lib/api/contract.gen'
import { toasts } from '../lib/toast.svelte'
import { cardTypes, openVault } from './cardFixtures'
import CardTypeEditor from './CardTypeEditor.svelte'

const idea: CardTypeInfo = { id: 'idea', label: 'Idea', color: 'red', description: 'A thought', builtin: false }
const templates = [{ id: 't1', name: 'Bug report', blocks: [] }]

beforeEach(() => {
  toasts.items = []
})

describe('CardTypeEditor', () => {
  it('creates a type from what was typed', async () => {
    const createCardType = vi.fn(async () => idea)
    const onclose = vi.fn()
    const { vault } = await openVault({}, { createCardType, listCardTemplates: async () => templates })
    render(CardTypeEditor, { vault, type: null, onclose })
    expect(screen.getByRole('dialog', { name: 'New Card Type' })).toBeTruthy()

    await userEvent.type(screen.getByLabelText('Label'), 'Podcast Episode')
    expect(screen.getByText('podcast-episode')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: '#22c55e' }))
    await userEvent.click(screen.getByRole('button', { name: 'Template' }))
    await userEvent.click(screen.getByRole('option', { name: 'Bug report' }))
    await userEvent.type(screen.getByLabelText('Description'), 'A thought')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(createCardType).toHaveBeenCalledWith({ label: 'Podcast Episode', color: '#22c55e', icon: '', template_id: 't1', description: 'A thought', ai_hint: '' })
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
  })

  it('asks for a label before saving', async () => {
    const createCardType = vi.fn(async () => idea)
    const { vault } = await openVault({}, { createCardType })
    render(CardTypeEditor, { vault, type: null, onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(toasts.items.at(-1)?.message).toBe('Label is required')
    expect(createCardType).not.toHaveBeenCalled()
  })

  it('changes only the look and template of a built-in type', async () => {
    const updateCardType = vi.fn(async (_id: string, _edit: CardTypeEdit) => cardTypes[0]!)
    const { vault } = await openVault({}, { updateCardType })
    render(CardTypeEditor, { vault, type: cardTypes[0]!, onclose: vi.fn() })
    expect(screen.queryByLabelText('Label')).toBeNull()
    expect(screen.queryByLabelText('Description')).toBeNull()

    await userEvent.click(screen.getByRole('button', { name: '#ef4444' }))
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

  it('opens a new template from the type', async () => {
    const { vault } = await openVault()
    render(CardTypeEditor, { vault, type: idea, onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Create new template…' }))
    expect(screen.getByRole('dialog', { name: 'New Template' })).toBeTruthy()
  })
})
