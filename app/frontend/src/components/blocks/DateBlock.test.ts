import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import { isoToLocalInput } from '../../lib/dateTimeInput'
import { block } from './fixtures'
import DateBlock from './DateBlock.svelte'

function setup(value: unknown, meta?: Record<string, unknown>) {
  const onchange = vi.fn()
  render(DateBlock, { block: block('date', value, { label: 'Launch', meta }), onchange })
  return { onchange, field: screen.getByLabelText('Launch') as HTMLInputElement }
}

describe('DateBlock', () => {
  it('says so while no date is set', () => {
    const { field } = setup('')
    expect(field).toHaveAttribute('type', 'date')
    expect(screen.getByText('No date set')).toBeInTheDocument()
  })

  it('shows a day as written, even from a timestamp, and saves one as YYYY-MM-DD', async () => {
    const { onchange, field } = setup('2027-03-04T23:30:00-08:00')
    expect(field).toHaveValue('2027-03-04')
    expect(screen.queryByText('No date set')).toBeNull()
    await fireEvent.change(field, { target: { value: '2027-04-01' } })
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: '2027-04-01' })
  })

  it('saves an emptied date as empty text', async () => {
    const { onchange, field } = setup('2027-03-04')
    await fireEvent.change(field, { target: { value: '' } })
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: '' })
  })

  it('takes a time too when the block asks, kept as a UTC timestamp', async () => {
    const { onchange, field } = setup('2027-03-04T09:30:00.000Z', { format: 'date-time' })
    expect(field).toHaveAttribute('type', 'datetime-local')
    expect(field).toHaveValue(isoToLocalInput('2027-03-04T09:30:00.000Z'))
    await fireEvent.change(field, { target: { value: '2027-04-01T08:15' } })
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: new Date('2027-04-01T08:15').toISOString() })
    await fireEvent.change(field, { target: { value: '' } })
    expect(onchange).toHaveBeenLastCalledWith({ value: '' })
  })
})
