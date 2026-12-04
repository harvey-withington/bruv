import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ProjectTag } from '../lib/api/contract.gen'
import TagsField from './TagsField.svelte'

const projectTags: ProjectTag[] = [
  { id: 't1', name: 'Bug', color: 'rgb(200, 0, 0)' },
  { id: 't2', name: 'Idea', color: 'rgb(0, 0, 200)' },
]

function setup(tags: string[] = ['Bug']) {
  const onchange = vi.fn()
  render(TagsField, { tags, projectTags, onchange })
  return { onchange, field: screen.getByRole('combobox', { name: 'Add a tag' }) }
}

describe('TagsField', () => {
  it('shows the card tags as chips, coloured by the project', () => {
    setup()
    expect(screen.getByText('Bug').parentElement).toHaveClass('colored')
  })

  it('adds what is typed on Enter', async () => {
    const { onchange, field } = setup()
    await userEvent.type(field, 'urgent{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith(['Bug', 'urgent'])
    expect(field).toHaveValue('')
  })

  it('adds at a comma, and several at once', async () => {
    const { onchange, field } = setup([])
    await userEvent.type(field, 'one,')
    expect(onchange).toHaveBeenLastCalledWith(['one'])
    await userEvent.click(field)
    await userEvent.paste('two, three')
    await userEvent.keyboard('{Enter}')
    expect(onchange).toHaveBeenLastCalledWith(['two', 'three'])
  })

  it('ignores a tag the card already has', async () => {
    const { onchange, field } = setup()
    await userEvent.type(field, 'bug{Enter}')
    expect(onchange).not.toHaveBeenCalled()
  })

  it('offers the project tags the card lacks, and adds the one picked', async () => {
    const { onchange, field } = setup()
    await userEvent.click(field)
    expect(screen.getAllByRole('option').map((option) => option.textContent?.trim())).toEqual(['Idea'])
    await userEvent.click(screen.getByRole('option', { name: 'Idea' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith(['Bug', 'Idea'])
  })

  it('picks an offer with the arrow keys', async () => {
    const { onchange, field } = setup([])
    await userEvent.click(field)
    await userEvent.keyboard('{ArrowDown}{ArrowDown}{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith(['Idea'])
  })

  it('says a new name will be created', async () => {
    const { field } = setup()
    await userEvent.type(field, 'fresh')
    expect(screen.getByText('Press Enter to create "fresh"')).toBeInTheDocument()
  })

  it('removes a tag from its chip', async () => {
    const { onchange } = setup(['Bug', 'later'])
    await userEvent.click(screen.getByRole('button', { name: 'Remove tag Bug' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith(['later'])
  })

  it('closes the offers on the first Escape and empties the field on the second', async () => {
    const { field } = setup()
    await userEvent.type(field, 'dra')
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(field).toHaveValue('dra')
    await userEvent.keyboard('{Escape}')
    expect(field).toHaveValue('')
    expect(field).not.toHaveFocus()
  })
})
