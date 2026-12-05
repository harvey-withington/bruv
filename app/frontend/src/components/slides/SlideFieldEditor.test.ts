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

  it('offers binding only once a card is linked', () => {
    setup(AUTHOR)
    expect(screen.queryByRole('button', { name: 'Bind to a card block' })).toBeNull()
  })

  it('binds the field to one of the linked card’s blocks that suit it, from the link button', async () => {
    const { onbind } = setup(AUTHOR, { linked: true })
    await userEvent.click(screen.getByRole('button', { name: 'Bind to a card block' }))
    expect(screen.getByRole('button', { name: 'Text' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Source' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Author' }))
    expect(onbind).toHaveBeenCalledExactlyOnceWith('b-author')
    expect(screen.queryByRole('button', { name: 'Source' })).toBeNull()
  })

  it('closes the block list on Escape', async () => {
    setup(AUTHOR, { linked: true })
    await userEvent.click(screen.getByRole('button', { name: 'Bind to a card block' }))
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('button', { name: 'Source' })).toBeNull()
  })

  it('shows what a bound block says now in place of the field, and unbinds it', async () => {
    const { onunbind } = setup(TEXT, { linked: true, binding: 'b-text', bound: 'We are live.', value: 'Left over' })
    expect(screen.getByText('We are live.')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).toBeNull()
    await userEvent.click(screen.getByTitle('Unbind'))
    expect(onunbind).toHaveBeenCalledTimes(1)
  })

  it('shows a dash for an empty bound block, and goes back to the field when the block is gone', () => {
    setup(TEXT, { linked: true, binding: 'b-text' })
    expect(screen.getByText('—')).toBeInTheDocument()
    setup(AUTHOR, { linked: true, binding: 'gone', value: 'Mine' })
    expect(screen.getByRole('textbox', { name: 'Author' })).toHaveValue('Mine')
  })

  it('edits a picture field as a list', () => {
    setup(MEDIA, { value: 'https://img.test/a.jpg' })
    expect(screen.getByRole('textbox', { name: 'Address for Media' })).toHaveValue('https://img.test/a.jpg')
  })
})
