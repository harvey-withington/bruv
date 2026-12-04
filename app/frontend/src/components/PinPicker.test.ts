import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { openVault } from './cardFixtures'
import PinPicker from './PinPicker.svelte'

async function setup(exclude: string[] = []) {
  const { vault } = await openVault()
  const onpick = vi.fn()
  const onclose = vi.fn()
  render(PinPicker, { title: 'File in category', paths: vault.categoryPaths(), exclude, onpick, onclose })
  await waitFor(() => expect(screen.getByLabelText('Search categories…')).toHaveFocus())
  return { onpick, onclose }
}

describe('PinPicker', () => {
  it('lists every category by its path, with the search focused', async () => {
    await setup()
    await waitFor(() => expect(screen.getByLabelText('Search categories…')).toHaveFocus())
    expect(screen.getAllByRole('option').map((option) => option.textContent?.trim())).toEqual(['Good Egg › Apps › BRUV › Done', 'Good Egg › Apps › BRUV › To do'])
  })

  it('narrows as you type and picks with Enter', async () => {
    const { onpick } = await setup()
    await userEvent.keyboard('to do{Enter}')
    expect(onpick.mock.lastCall![0].category.id).toBe('todo')
  })

  it('moves the highlight with the arrows', async () => {
    const { onpick } = await setup()
    await userEvent.keyboard('{ArrowDown}{Enter}')
    expect(onpick.mock.lastCall![0].category.id).toBe('todo')
  })

  it('picks on a click, and leaves out where the card already is', async () => {
    const { onpick } = await setup(['todo'])
    expect(screen.getAllByRole('option')).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: /Done/ }))
    expect(onpick.mock.lastCall![0].category.id).toBe('done')
  })

  it('says so when nothing matches, and closes on Escape', async () => {
    const { onclose } = await setup()
    await userEvent.keyboard('zzz')
    expect(screen.getByText('No categories found.')).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalled()
  })
})
