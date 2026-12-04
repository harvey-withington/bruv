import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import ItemsBlock from './ItemsBlock.svelte'

const checklist = () => block('checklist', [{ id: 'ck-1', text: 'Book venue', done: true }, { id: 'ck-2', text: 'Send invites', done: false }])

function setup(of = checklist(), onpromote?: (text: string) => Promise<boolean>) {
  const onchange = vi.fn()
  render(ItemsBlock, { block: of, onchange, onpromote })
  return { onchange }
}

describe('ItemsBlock as a checklist', () => {
  it('shows each item with its tick and the progress', () => {
    setup()
    expect(screen.getByRole('checkbox', { name: 'Book venue' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Send invites' })).not.toBeChecked()
    expect(screen.getByRole('progressbar', { name: '1 of 2 checklist items done' })).toHaveAttribute('aria-valuenow', '1')
  })

  it('ticks an item', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Send invites' }))
    expect(onchange.mock.lastCall![0].value[1]).toEqual({ id: 'ck-2', text: 'Send invites', done: true })
  })

  it('unticks them all at once', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Untick all items' }))
    expect(onchange.mock.lastCall![0].value.map((item: { done: boolean }) => item.done)).toEqual([false, false])
  })

  it('adds an item at the end, not done', async () => {
    const { onchange } = setup()
    await userEvent.type(screen.getByLabelText('New item'), 'Order cake{Enter}')
    const added = onchange.mock.lastCall![0].value[2]
    expect(added).toMatchObject({ text: 'Order cake', done: false })
    expect(added.id).toMatch(/^ck-[0-9a-f]{8}$/)
  })

  it('edits and removes an item without asking', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByText('Send invites'))
    await userEvent.keyboard('Email invites{Enter}')
    expect(onchange.mock.lastCall![0].value[1].text).toBe('Email invites')
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove item' })[0]!)
    expect(onchange.mock.lastCall![0].value).toHaveLength(1)
  })

  it('makes a card of an item, then ticks it', async () => {
    const onpromote = vi.fn(async () => true)
    const { onchange } = setup(checklist(), onpromote)
    await userEvent.click(screen.getAllByRole('button', { name: 'Make a card of this item' })[1]!)
    expect(onpromote).toHaveBeenCalledWith('Send invites')
    await waitFor(() => expect(onchange.mock.lastCall![0].value[1].done).toBe(true))
  })
})

describe('ItemsBlock as a list', () => {
  it('has bullets, no ticks and no progress', () => {
    setup(block('list', [{ id: 'li-1', text: 'Apples' }]))
    expect(screen.getByText('Apples')).toBeInTheDocument()
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.queryByRole('progressbar')).toBeNull()
  })

  it('adds items with list ids', async () => {
    const { onchange } = setup(block('list', []))
    await userEvent.type(screen.getByLabelText('New item'), 'Pears{Enter}')
    expect(onchange.mock.lastCall![0].value[0].id).toMatch(/^li-/)
    expect('done' in onchange.mock.lastCall![0].value[0]).toBe(false)
  })
})
