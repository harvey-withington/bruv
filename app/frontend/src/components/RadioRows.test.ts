import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import RadioRows from './RadioRows.svelte'

const rows = [
  { value: 'all', label: 'Store everything', hint: 'Galleries included.' },
  { value: 'none', label: 'Store nothing' },
]

describe('RadioRows', () => {
  it('offers each choice under the name of what is chosen, with what it means', async () => {
    const onchange = vi.fn()
    render(RadioRows, { legend: 'Pictures', rows, value: 'all', onchange })
    const group = screen.getByRole('group', { name: 'Pictures' })
    expect(group).toHaveTextContent('Galleries included.')
    expect(screen.getByRole('radio', { name: /Store everything/ })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: 'Store nothing' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith('none')
  })

  it('leaves the mark where it was until its owner agrees to the choice', async () => {
    render(RadioRows, { legend: 'Pictures', rows, value: 'all', onchange: vi.fn() })
    await userEvent.click(screen.getByRole('radio', { name: 'Store nothing' }))
    expect(screen.getByRole('radio', { name: /Store everything/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: 'Store nothing' })).not.toBeChecked()
  })

  it('shows the choice but takes none while it is off', async () => {
    const onchange = vi.fn()
    render(RadioRows, { legend: 'Pictures', rows, value: 'all', onchange, disabled: true })
    await userEvent.click(screen.getByRole('radio', { name: 'Store nothing' }))
    expect(onchange).not.toHaveBeenCalled()
  })
})
