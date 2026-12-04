import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Block } from '../../lib/api/contract.gen'
import type { BlocksEdit } from '../../lib/blocks/ops'
import { confirmState } from '../../lib/confirm.svelte'
import BlockList from './BlockList.svelte'
import { block } from './fixtures'

const blocks = (): Block[] => [block('text', 'Some notes', { label: 'Notes' }), block('checklist', [{ id: 'ck-1', text: 'Book venue', done: false }], { label: 'Steps' })]

/** Renders the list and answers what an edit would make of the blocks. */
function setup(list: Block[] = blocks()) {
  const onedit = vi.fn<(change: BlocksEdit, failKey?: string) => void>()
  render(BlockList, { blocks: list, onedit })
  return { onedit, result: () => onedit.mock.lastCall![0](list) }
}

beforeEach(() => {
  confirmState.answer(false)
  localStorage.setItem('bruv:blockAccordionMode', 'multi')
})

describe('BlockList', () => {
  it('hands each change to its owner as an edit of the whole list', async () => {
    const { result } = setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Book venue' }))
    expect(result().map((item) => item.label)).toEqual(['Notes', 'Steps'])
    expect(result()[1]!.value).toEqual([{ id: 'ck-1', text: 'Book venue', done: true }])
  })

  it('asks before deleting a block', async () => {
    const { onedit, result } = setup()
    await userEvent.click(screen.getAllByRole('button', { name: 'Delete block' })[0]!)
    expect(onedit).not.toHaveBeenCalled()
    confirmState.answer(true)
    await vi.waitFor(() => expect(onedit).toHaveBeenCalled())
    expect(result().map((item) => item.label)).toEqual(['Steps'])
  })

  it('offers no card from a checklist item unless its owner can make one', () => {
    setup()
    expect(screen.queryByRole('button', { name: 'Make a card of this item' })).toBeNull()
  })

  it('opens the settings of a number and writes them to the block', async () => {
    const { result } = setup([block('number', 3, { label: 'Weight' })])
    await userEvent.click(screen.getByRole('button', { name: 'Settings' }))
    await userEvent.type(screen.getByLabelText('Unit'), 'kg{Enter}')
    expect(result()[0]!.meta).toEqual({ suffix: 'kg' })
    expect(screen.queryByRole('dialog')).toBeNull()
  })
})
