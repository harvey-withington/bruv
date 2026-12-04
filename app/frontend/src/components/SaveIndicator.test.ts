import { render, screen } from '@testing-library/svelte'
import { afterEach, expect, it, vi } from 'vitest'
import SaveIndicator from './SaveIndicator.svelte'

afterEach(() => vi.useRealTimers())

it('says nothing until something is saved', () => {
  render(SaveIndicator, { saving: false })
  expect(screen.getByRole('status')).toBeEmptyDOMElement()
})

it('says saving, then saved for a while, then nothing', async () => {
  vi.useFakeTimers()
  const { rerender } = render(SaveIndicator, { saving: true, lingerMs: 1000 })
  expect(screen.getByRole('status')).toHaveTextContent('Saving…')
  await rerender({ saving: false, lingerMs: 1000 })
  expect(screen.getByRole('status')).toHaveTextContent('Saved')
  await vi.advanceTimersByTimeAsync(1000)
  expect(screen.getByRole('status')).toBeEmptyDOMElement()
})
