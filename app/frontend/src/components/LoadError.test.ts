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
    expect(screen.getAllByRole('button')).toHaveLength(1)
  })

  it('offers the other ways out there are', async () => {
    const onother = vi.fn()
    const offline = vi.fn()
    render(LoadError, { message: "BRUV isn't answering.", onretry: vi.fn(), ways: [{ label: 'Use this computer', run: onother }, { label: 'Work offline', run: offline }] })
    await fireEvent.click(screen.getByRole('button', { name: 'Use this computer' }))
    expect(onother).toHaveBeenCalledOnce()
    await fireEvent.click(screen.getByRole('button', { name: 'Work offline' }))
    expect(offline).toHaveBeenCalledOnce()
  })
})
