import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { TypeQuestion } from '../lib/transfer/importFlow.svelte'
import { cardTypes } from './cardFixtures'
import ImportConfirmDialog from './ImportConfirmDialog.svelte'

function setup(props: Partial<TypeQuestion> = {}) {
  const onanswer = vi.fn()
  render(ImportConfirmDialog, { typeName: 'recipe', categoryName: 'To do', reason: 'unknown', choices: cardTypes, onanswer, ...props })
  return onanswer
}

describe('ImportConfirmDialog', () => {
  it('says the vault has no such type, and offers its types and none', () => {
    setup()
    expect(screen.getByRole('dialog', { name: 'Import card' })).toHaveTextContent('This vault has no "recipe" card type. Import it as one of your types instead:')
    expect(screen.getAllByRole('radio').map((radio) => radio.closest('label')?.textContent?.trim())).toEqual(['Task', 'Reference', 'None'])
    expect(screen.getByRole('button', { name: 'Import' })).toBeDisabled()
  })

  it('says the category does not take the type', () => {
    setup({ reason: 'not_accepted', typeName: 'Reference', choices: [cardTypes[0]!] })
    expect(screen.getByRole('dialog')).toHaveTextContent("To do doesn't take Reference cards. Import it as one of the types it takes instead:")
    expect(screen.getAllByRole('radio')).toHaveLength(2)
  })

  it('imports as the type picked, keeping the imported blocks exactly unless told otherwise', async () => {
    const onanswer = setup()
    await userEvent.click(screen.getByRole('radio', { name: 'Task' }))
    expect(screen.getByRole('group', { name: 'Add the fields a Task card has to the imported card, or keep the imported blocks exactly?' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Keep the imported blocks exactly' })).toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    expect(onanswer).toHaveBeenCalledWith({ type: 'task', addTypeFields: false })
  })

  it('adds the type\'s fields when asked', async () => {
    const onanswer = setup()
    await userEvent.click(screen.getByRole('radio', { name: 'Reference' }))
    await userEvent.click(screen.getByRole('radio', { name: "Add the type's own fields" }))
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    expect(onanswer).toHaveBeenCalledWith({ type: 'reference', addTypeFields: true })
  })

  it('imports with no type, which has no fields to ask about', async () => {
    const onanswer = setup()
    await userEvent.click(screen.getByRole('radio', { name: 'Task' }))
    await userEvent.click(screen.getByRole('radio', { name: "Add the type's own fields" }))
    await userEvent.click(screen.getByRole('radio', { name: 'None' }))
    expect(screen.queryByRole('radio', { name: 'Keep the imported blocks exactly' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    expect(onanswer).toHaveBeenCalledWith({ type: '', addTypeFields: false })
  })

  it('calls the import off on Cancel, Close and Escape', async () => {
    const onanswer = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await userEvent.click(screen.getByTitle('Close'))
    await userEvent.keyboard('{Escape}')
    expect(onanswer.mock.calls).toEqual([[null], [null], [null]])
  })
})
