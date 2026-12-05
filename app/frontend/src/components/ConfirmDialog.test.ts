import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { askConfirm } from '../lib/confirm.svelte'
import ConfirmDialog from './ConfirmDialog.svelte'

const question = { title: 'Delete this card?', message: "It can't be brought back.", confirmLabel: 'Delete' }

describe('ConfirmDialog', () => {
  it('asks with one message and Confirm, as 1.0 did', async () => {
    render(ConfirmDialog)
    const answer = askConfirm({ message: 'Delete 2 cards? This cannot be undone.' })
    const dialog = await screen.findByRole('alertdialog', { name: 'Delete 2 cards? This cannot be undone.' })
    expect(dialog).toHaveTextContent('Delete 2 cards? This cannot be undone.')
    await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }))
    await expect(answer).resolves.toBe(true)
  })

  it('asks with a title and a verb, and resolves true when confirmed', async () => {
    render(ConfirmDialog)
    const answer = askConfirm(question)
    const dialog = await screen.findByRole('alertdialog', { name: 'Delete this card?' })
    expect(dialog).toHaveTextContent("It can't be brought back.")
    await fireEvent.click(screen.getByRole('button', { name: 'Delete' }))
    await expect(answer).resolves.toBe(true)
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
  })

  it('resolves false on Cancel and on Escape', async () => {
    render(ConfirmDialog)
    const cancelled = askConfirm(question)
    await fireEvent.click(await screen.findByRole('button', { name: 'Cancel' }))
    await expect(cancelled).resolves.toBe(false)

    const escaped = askConfirm(question)
    await screen.findByRole('alertdialog')
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    await expect(escaped).resolves.toBe(false)
  })

  it('confirms on Enter, unless Cancel has the focus', async () => {
    render(ConfirmDialog)
    const confirmed = askConfirm(question)
    await screen.findByRole('alertdialog')
    await fireEvent.keyDown(document.body, { key: 'Enter' })
    await expect(confirmed).resolves.toBe(true)

    const cancelled = askConfirm(question)
    const cancel = await screen.findByRole('button', { name: 'Cancel' })
    cancel.focus()
    await fireEvent.keyDown(cancel, { key: 'Enter' })
    await expect(cancelled).resolves.toBe(false)
  })

  it('answers no to a question that a newer one replaces', async () => {
    render(ConfirmDialog)
    const first = askConfirm(question)
    const second = askConfirm({ ...question, title: 'Delete this project?' })
    await expect(first).resolves.toBe(false)
    await fireEvent.click(await screen.findByRole('button', { name: 'Delete' }))
    await expect(second).resolves.toBe(true)
  })
})
