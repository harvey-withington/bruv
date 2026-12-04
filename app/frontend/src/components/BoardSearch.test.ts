import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { boardFilter } from '../lib/boardFilter.svelte'
import BoardSearch from './BoardSearch.svelte'

beforeEach(() => boardFilter.reset())

describe('BoardSearch', () => {
  it('filters as you type and clears with the button or Escape', async () => {
    render(BoardSearch)
    const box = screen.getByRole('searchbox', { name: 'Search cards' })
    await userEvent.type(box, 'party')
    expect(boardFilter.query).toBe('party')
    await userEvent.click(screen.getByRole('button', { name: 'Clear the search' }))
    expect(boardFilter.query).toBe('')
    await userEvent.type(box, 'cake{Escape}')
    expect(boardFilter.query).toBe('')
  })

  it('switches off a field to match against', async () => {
    render(BoardSearch)
    const tags = screen.getByRole('button', { name: 'Match tags' })
    expect(tags.getAttribute('aria-pressed')).toBe('true')
    await userEvent.click(tags)
    expect(tags.getAttribute('aria-pressed')).toBe('false')
    expect(boardFilter.fields.has('tags')).toBe(false)
  })

  it('stays visible but off with no board, saying what is missing', () => {
    render(BoardSearch, { disabled: true })
    expect(screen.getByRole('searchbox')).toHaveProperty('disabled', true)
    expect(screen.getByRole('search').title).toBe('Search: open a project first')
  })
})
