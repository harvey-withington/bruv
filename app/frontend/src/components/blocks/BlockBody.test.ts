import { render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import BlockBody from './BlockBody.svelte'
import { block } from './fixtures'

const show = (type: string, value: unknown, meta?: Record<string, unknown>) => render(BlockBody, { block: block(type, value, { label: `My ${type}`, meta }), onchange: vi.fn() })
const sizes = { options: ['Small', 'Large'] }

describe('BlockBody', () => {
  it('gives each type its editor', () => {
    show('text', 'Some notes')
    expect(screen.getByText('Some notes')).toBeInTheDocument()
    show('checklist', [{ id: 'ck-1', text: 'Book venue', done: false }])
    expect(screen.getByRole('checkbox', { name: 'Book venue' })).toBeInTheDocument()
    show('url', { url: 'https://example.com' })
    expect(screen.getByRole('link')).toBeInTheDocument()
    show('divider', null)
    expect(screen.getByRole('separator')).toBeInTheDocument()
  })

  it('gives each kind of field its editor', () => {
    show('media', [{ id: 'med-1', url: 'https://a.example/cat.png', caption: 'A cat' }])
    expect(screen.getByRole('img', { name: 'A cat' })).toBeInTheDocument()
    show('select', 'Small', sizes)
    expect(screen.getByRole('button', { name: 'Small' })).toHaveAttribute('aria-haspopup', 'listbox')
    show('number', 12)
    expect(screen.getByRole('spinbutton', { name: 'My number' })).toHaveValue(12)
    show('date', '2027-03-04')
    expect(screen.getByLabelText('My date')).toHaveValue('2027-03-04')
    show('rating', 3)
    expect(screen.getByRole('group', { name: '3 of 5 stars' })).toBeInTheDocument()
    show('checkbox', true)
    expect(screen.getByRole('switch', { name: 'My checkbox' })).toBeChecked()
    show('radio', 'Large', sizes)
    expect(screen.getByRole('radio', { name: 'Large' })).toBeChecked()
    show('checkbox_group', ['Small'], sizes)
    expect(screen.getByRole('checkbox', { name: 'Small' })).toBeChecked()
    show('image', { url: 'https://a.example/dog.png', caption: 'A dog' })
    expect(screen.getByRole('img', { name: 'A dog' })).toBeInTheDocument()
    show('progress', 40)
    expect(screen.getByRole('slider', { name: 'My progress' })).toHaveValue('40')
    show('alarm', null)
    expect(screen.getByText('No alarm set')).toBeInTheDocument()
    show('survey', [{ id: 'sq-1', prompt: 'How was it?', type: 'text' }])
    expect(screen.getByLabelText('Question')).toHaveValue('How was it?')
  })

  it('shows a type it has no editor for as it is stored', () => {
    show('hologram', 'beam')
    expect(screen.getByText(/no editor for "hologram" blocks/)).toBeInTheDocument()
  })

  it('says a slide deck is filled in on a card when it is in a template', () => {
    show('slide_deck', { slides: [] })
    expect(screen.getByText('A slide deck is filled in on a card.')).toBeInTheDocument()
  })

  it('says where files are added when a files block is in a template', () => {
    show('workspace_files', [])
    expect(screen.getByText('Files are added on a card, from the workspace of its project.')).toBeInTheDocument()
  })
})
