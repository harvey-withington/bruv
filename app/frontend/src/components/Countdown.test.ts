import { render, screen } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Countdown from './Countdown.svelte'

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date('2027-01-01T00:00:00Z'))
})
afterEach(() => vi.useRealTimers())

describe('Countdown', () => {
  it('shows the time left and counts it down', async () => {
    render(Countdown, { until: '2027-01-01T00:04:30Z' })
    expect(screen.getByText('4:30')).toBeInTheDocument()
    await vi.advanceTimersByTimeAsync(31_000)
    expect(screen.getByText('3:59')).toBeInTheDocument()
  })

  it('says when the moment comes, once, and stays at nothing', async () => {
    const onexpire = vi.fn()
    render(Countdown, { until: '2027-01-01T00:00:02Z', onexpire })
    await vi.advanceTimersByTimeAsync(1000)
    expect(onexpire).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(5000)
    expect(onexpire).toHaveBeenCalledTimes(1)
    expect(screen.getByText('0:00')).toBeInTheDocument()
  })
})
