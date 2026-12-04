import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { SlideField } from '../../lib/slides/contentTypes'
import { bindableBlocks } from '../../lib/slides/draft.svelte'
import { POST_CARD } from '../../lib/slides/fixtures'
import SlideFieldEditor from './SlideFieldEditor.svelte'

const TEXT: SlideField = { key: 'text', type: 'longtext' }
const AUTHOR: SlideField = { key: 'author', type: 'text' }
const MEDIA: SlideField = { key: 'media', type: 'image' }

function setup(field: SlideField, props: { value?: string; linked?: boolean; binding?: string; bound?: string } = {}) {
  const handlers = { oninput: vi.fn(), onbind: vi.fn(), onunbind: vi.fn() }
  const linked = props.linked ?? false
  render(SlideFieldEditor, { field, value: props.value ?? '', linked, blocks: linked ? bindableBlocks(POST_CARD, field.type) : [], binding: props.binding, bound: props.bound ?? '', choices: [], nameOf: (value: string) => value, ...handlers })
  return handlers
}

describe('SlideFieldEditor', () => {
  it('takes a line of text, or several for a long field', async () => {
    const short = setup(AUTHOR, { value: 'Good Egg' })
    const author = screen.getByRole('textbox', { name: 'Author' })
    expect(author).toHaveValue('Good Egg')
    await userEvent.type(author, '!')
    expect(short.oninput).toHaveBeenLastCalledWith('Good Egg!')
    setup(TEXT)
    expect(screen.getByRole('textbox', { name: 'Text' }).tagName).toBe('TEXTAREA')
  })

  it('keeps the binding choice visible but off until a card is linked, and says how to get it', () => {
    setup(AUTHOR)
    const source = screen.getByRole('combobox', { name: 'Where Author comes from' })
    expect(source).toBeDisabled()
    expect(source.parentElement).toHaveAttribute('title', 'Link a card above to show one of its blocks here')
  })

  it('binds the field to one of the linked card’s blocks that suit it', async () => {
    const { onbind } = setup(AUTHOR, { linked: true })
    const source = screen.getByRole('combobox', { name: 'Where Author comes from' })
    expect(source).toHaveDisplayValue('Written here')
    expect([...source.querySelectorAll('option')].map((option) => option.textContent)).toEqual(['Written here', 'Text', 'Author', 'Source'])
    await userEvent.selectOptions(source, 'Author')
    expect(onbind).toHaveBeenCalledExactlyOnceWith('b-author')
  })

  it('shows what a bound block says now in place of the field, and unbinds it', async () => {
    const { onunbind } = setup(TEXT, { linked: true, binding: 'b-text', bound: 'We are live.', value: 'Left over' })
    expect(screen.getByText('We are live.')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).toBeNull()
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Where Text comes from' }), 'Written here')
    expect(onunbind).toHaveBeenCalledTimes(1)
  })

  it('says so when the bound block is empty, and goes back to the field when the block is gone', () => {
    setup(TEXT, { linked: true, binding: 'b-text' })
    expect(screen.getByText('The block has nothing in it yet.')).toBeInTheDocument()
    setup(AUTHOR, { linked: true, binding: 'gone', value: 'Mine' })
    expect(screen.getByRole('textbox', { name: 'Author' })).toHaveValue('Mine')
  })

  it('edits a picture field as a list', () => {
    setup(MEDIA, { value: 'https://img.test/a.jpg' })
    expect(screen.getByRole('textbox', { name: 'Address for Pictures' })).toBeInTheDocument()
    expect(screen.getByText('https://img.test/a.jpg')).toBeInTheDocument()
  })
})
