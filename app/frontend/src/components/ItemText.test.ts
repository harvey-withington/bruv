import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { viewport } from '../lib/viewport.svelte'
import ItemText from './ItemText.svelte'

function setup(text = 'Buy **eggs**') {
  const onsave = vi.fn()
  render(ItemText, { text, label: 'Item', onsave })
  return { onsave }
}

describe('ItemText', () => {
  it('shows inline Markdown', () => {
    setup()
    expect(screen.getByText('eggs').tagName).toBe('STRONG')
  })

  it('edits on a click and saves the trimmed text', async () => {
    const { onsave } = setup('Old')
    await userEvent.click(screen.getByRole('button'))
    await userEvent.keyboard('New {Enter}')
    expect(onsave).toHaveBeenCalledExactlyOnceWith('New')
  })

  it('edits from the keyboard', async () => {
    const { onsave } = setup('Old')
    screen.getByRole('button').focus()
    await userEvent.keyboard(' New{Enter}')
    expect(onsave).toHaveBeenCalledExactlyOnceWith('New')
  })

  it('keeps the old text when saved empty', async () => {
    const { onsave } = setup('Old')
    await userEvent.click(screen.getByRole('button'))
    await userEvent.keyboard('{Backspace}{Enter}')
    expect(onsave).not.toHaveBeenCalled()
    expect(screen.getByRole('button')).toHaveTextContent('Old')
  })

  it('on a phone, Done saves and the tap does not open the edit again', async () => {
    viewport.layout = 'phone'
    const { onsave } = setup('Old')
    await userEvent.click(screen.getByRole('button'))
    await userEvent.keyboard('{Control>}a{/Control}New')
    await userEvent.click(screen.getByRole('button', { name: 'Done' }))
    expect(onsave).toHaveBeenCalledExactlyOnceWith('New')
    expect(screen.queryByLabelText('Item')).toBeNull()
    viewport.layout = 'wide'
  })

  it('edits a long item in a field that wraps', async () => {
    setup('a long item')
    await userEvent.click(screen.getByRole('button'))
    expect(screen.getByLabelText('Item').tagName).toBe('TEXTAREA')
  })

  it('follows a link in the text instead of editing', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    setup('see [site](https://example.com/)')
    await userEvent.click(screen.getByText('site'))
    expect(open).toHaveBeenCalled()
    expect(screen.queryByLabelText('Item')).toBeNull()
    open.mockRestore()
  })
})
