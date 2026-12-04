import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { alarmWhen } from '../../lib/blocks/alarm'
import { isoToLocalInput } from '../../lib/dateTimeInput'
import { block } from './fixtures'
import AlarmBlock from './AlarmBlock.svelte'

const AT = '2027-03-04T09:30:00.000Z'

function setup(meta: Record<string, unknown> = { alarm_channels: 'in-app,system' }, value: unknown = null) {
  const onchange = vi.fn()
  render(AlarmBlock, { block: block('alarm', value, { meta }), onchange })
  return { onchange, field: screen.getByLabelText('Alarm time') as HTMLInputElement }
}

describe('AlarmBlock', () => {
  it('says so while no alarm is set', () => {
    const { field } = setup()
    expect(screen.getByRole('status')).toHaveTextContent('No alarm set')
    expect(field).toHaveValue('')
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('sets the time as UTC, with its channels, no longer fired', async () => {
    const { onchange, field } = setup({ alarm_channels: 'in-app,system', alarm_fired: true })
    await fireEvent.change(field, { target: { value: '2027-04-01T08:15' } })
    expect(onchange).toHaveBeenCalledTimes(1)
    const change = onchange.mock.lastCall![0]
    expect(change.value).toBe('2027-04-01T08:15')
    expect(change.meta).toEqual({ alarm_time: new Date('2027-04-01T08:15').toISOString(), alarm_fired: undefined, alarm_channels: 'in-app,system' })
    expect('alarm_fired' in change.meta).toBe(true)
  })

  it('changes nothing when the time is emptied', async () => {
    const { onchange, field } = setup({ alarm_time: AT })
    await fireEvent.change(field, { target: { value: '' } })
    expect(onchange).not.toHaveBeenCalled()
  })

  it('shows when a set alarm is for, and clears it', async () => {
    const { onchange, field } = setup({ alarm_time: AT, alarm_channels: 'in-app' }, '2027-03-04T09:30')
    expect(screen.getByRole('status')).toHaveTextContent(alarmWhen(AT))
    expect(field).toHaveValue(isoToLocalInput(AT))
    await userEvent.click(screen.getByRole('button', { name: 'Clear alarm' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: null, meta: { alarm_time: undefined, alarm_fired: undefined } })
  })

  it('says when it has fired, and resets keeping the time', async () => {
    const { onchange } = setup({ alarm_time: AT, alarm_fired: true })
    expect(screen.getByRole('status')).toHaveTextContent('Alarm fired')
    await userEvent.click(screen.getByRole('button', { name: 'Reset' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ meta: { alarm_fired: undefined } })
  })

  it('turns the system and email channels on and off, always keeping in-app', async () => {
    const { onchange } = setup()
    expect(screen.getByRole('checkbox', { name: 'System' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Email' })).not.toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Email' }))
    expect(onchange).toHaveBeenLastCalledWith({ meta: { alarm_channels: 'in-app,system,email' } })
    await userEvent.click(screen.getByRole('checkbox', { name: 'System' }))
    expect(onchange).toHaveBeenLastCalledWith({ meta: { alarm_channels: 'in-app' } })
  })
})
