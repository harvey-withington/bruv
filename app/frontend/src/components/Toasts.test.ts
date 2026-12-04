import { fireEvent, render, screen } from '@testing-library/svelte'
import { afterEach, describe, expect, it } from 'vitest'
import { showToast, toasts } from '../lib/toast.svelte'
import Toasts from './Toasts.svelte'

afterEach(() => {
  for (const toast of [...toasts.items]) toasts.dismiss(toast.id)
})

describe('Toasts', () => {
  it('shows an error as an alert and removes it when dismissed', async () => {
    render(Toasts)
    showToast("Couldn't save the card", 'error')
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save the card")
    await fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
