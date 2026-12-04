import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import Toggle from './Toggle.svelte'

it('is a switch that reports the other state when pressed', async () => {
  const onchange = vi.fn()
  render(Toggle, { checked: false, label: 'Allow several', text: 'No', onchange })
  const toggle = screen.getByRole('switch', { name: 'Allow several' })
  expect(toggle).toHaveAttribute('aria-checked', 'false')
  expect(toggle).toHaveTextContent('No')
  await userEvent.click(toggle)
  expect(onchange).toHaveBeenCalledExactlyOnceWith(true)
})

it('does nothing while disabled', async () => {
  const onchange = vi.fn()
  render(Toggle, { checked: true, label: 'Allow several', disabled: true, onchange })
  await userEvent.click(screen.getByRole('switch'))
  expect(onchange).not.toHaveBeenCalled()
})
