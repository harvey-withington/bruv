import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import SettingsSearchBox from './SettingsSearchBox.svelte'

describe('SettingsSearchBox', () => {
  it('offers to clear what was typed, and clears it', async () => {
    render(SettingsSearchBox, { value: '' })
    const field = screen.getByRole('textbox', { name: 'Search settings…' })
    expect(screen.queryByRole('button', { name: 'Clear the search' })).toBeNull()
    await userEvent.type(field, 'smtp')
    await userEvent.click(screen.getByRole('button', { name: 'Clear the search' }))
    expect(field).toHaveValue('')
    expect(field).toHaveFocus()
  })
})
