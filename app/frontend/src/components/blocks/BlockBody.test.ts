import { render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import BlockBody from './BlockBody.svelte'
import { block } from './fixtures'

const show = (type: string, value: unknown) => render(BlockBody, { block: block(type, value), onchange: vi.fn() })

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

  it('shows a type it has no editor for as it is stored', () => {
    show('hologram', 'beam')
    expect(screen.getByText(/no editor for "hologram" blocks/)).toBeInTheDocument()
  })
})
