import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import LoadError from './LoadError.svelte'

describe('LoadError', () => {
  it('shows what went wrong and retries when asked', async () => {
    const onretry = vi.fn()
    render(LoadError, { message: "BRUV isn't answering.", onretry })
    expect(screen.getByRole('alert')).toHaveTextContent("BRUV isn't answering.")
    await fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(onretry).toHaveBeenCalledOnce()
  })
})
