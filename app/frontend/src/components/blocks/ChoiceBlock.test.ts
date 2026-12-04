import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import ChoiceBlock from './ChoiceBlock.svelte'

const sizes = { options: ['Small', 'Medium', 'Large'] }

function setup(type: 'radio' | 'checkbox_group', value: unknown, meta: Record<string, unknown> = sizes, id = `blk-${type}`) {
  const onchange = vi.fn()
  render(ChoiceBlock, { block: block(type, value, { id, label: 'Size', meta }), onchange })
  return { onchange }
}

describe('ChoiceBlock as a radio group', () => {
  it('shows each option, with the one picked', () => {
    setup('radio', 'Medium')
    expect(screen.getByRole('radiogroup', { name: 'Size' })).toHaveClass('vertical')
    expect(screen.getAllByRole('radio')).toHaveLength(3)
    expect(screen.getByRole('radio', { name: 'Medium' })).toBeChecked()
  })

  it('saves the option picked', async () => {
    const { onchange } = setup('radio', 'Medium')
    await userEvent.click(screen.getByRole('radio', { name: 'Large' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 'Large' })
  })

  it('keeps two radio groups on a card apart', () => {
    setup('radio', 'Small', sizes, 'blk-a')
    setup('radio', 'Large', sizes, 'blk-b')
    expect(screen.getAllByRole('radio', { name: 'Small' }).map((radio) => radio.getAttribute('name'))).toEqual(['blk-a', 'blk-b'])
    expect(screen.getAllByRole('radio', { checked: true })).toHaveLength(2)
  })

  it('runs across when the block asks', () => {
    setup('radio', '', { ...sizes, orientation: 'horizontal' })
    expect(screen.getByRole('radiogroup')).toHaveClass('horizontal')
  })

  it('says so when the block has no options', () => {
    setup('radio', '', {})
    expect(screen.getByText('No options defined')).toBeInTheDocument()
  })
})

describe('ChoiceBlock as a checkbox group', () => {
  it('ticks any number, kept in the order ticked', async () => {
    const { onchange } = setup('checkbox_group', ['Large'])
    expect(screen.getByRole('checkbox', { name: 'Large' })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Small' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: ['Large', 'Small'] })
  })

  it('unticks one', async () => {
    const { onchange } = setup('checkbox_group', ['Large', 'Small'])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Large' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: ['Small'] })
  })
})
