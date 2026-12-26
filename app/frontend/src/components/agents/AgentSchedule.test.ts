import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { cardAgent, config } from '../../lib/agents/fixtures'
import type { CardAgent, SchedulePreview } from '../../lib/api/contract.gen'
import AgentSchedule from './AgentSchedule.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent, answer: (schedule: SchedulePreview) => Promise<string[]> = async () => ['2026-03-01T12:00:00Z', '2026-03-01T18:00:00Z']) {
  const made = await openEditor(agent)
  const preview = vi.fn(answer)
  render(AgentSchedule, { editor: made.editor, preview, delay: 0 })
  return { ...made, preview }
}

describe('AgentSchedule', () => {
  it('shows when the schedule would next run, as the server works it out', async () => {
    const { preview } = await setup()
    const upcoming = await screen.findByRole('list', { name: 'Next runs' })
    expect(within(upcoming).getAllByRole('listitem').map((row) => row.textContent)).toEqual(['2026-03-01 12:00', '2026-03-01 18:00'])
    expect(screen.getByText("Times are in the local time of the server.")).toBeInTheDocument()
    expect(preview).toHaveBeenCalledExactlyOnceWith({ schedule: '6h', start_date: null, end_date: null, active_window_start: '', active_window_end: '', timezone: '' })
  })

  it('asks again as the schedule is typed, and says when it cannot be read', async () => {
    const { editor, preview } = await setup(undefined, async (schedule) => (schedule.schedule === '6h' ? ['2026-03-01T12:00:00Z'] : Promise.reject(new Error('expected exactly 5 fields'))))
    await screen.findByRole('list', { name: 'Next runs' })
    const field = screen.getByRole('textbox', { name: 'Schedule' })
    await userEvent.clear(field)
    await userEvent.type(field, 'whenever')
    expect(editor.draft.schedule).toBe('whenever')
    const invalid = await screen.findByRole('alert')
    expect(invalid).toHaveTextContent('Invalid schedule — check the format')
    expect(invalid).toHaveAttribute('title', 'expected exactly 5 fields')
    await waitFor(() => expect(field).toHaveAttribute('aria-invalid', 'true'))
    expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ schedule: 'whenever' }))
  })

  it('shows no preview for an agent with no schedule, without asking the server', async () => {
    const { preview } = await setup(cardAgent({ config: config({ schedule: '' }) }))
    expect(screen.queryByRole('list', { name: 'Next runs' })).toBeNull()
    expect(preview).not.toHaveBeenCalled()
  })

  it('fills the schedule from a preset chip', async () => {
    const { editor } = await setup()
    await userEvent.click(screen.getByRole('button', { name: '@daily' }))
    expect(editor.draft.schedule).toBe('@daily')
    expect(screen.getByRole('button', { name: '@daily' })).toHaveAttribute('aria-pressed', 'true')
  })

  it('says when nothing is coming up', async () => {
    await setup(undefined, async () => [])
    expect(await screen.findByText('No upcoming runs')).toBeInTheDocument()
  })

  it('takes the dates, the hours, the timezone and running once', async () => {
    const { editor, preview } = await setup(cardAgent({ config: config({ timezone: 'Mars/Olympus' }) }))
    const zone = screen.getByRole('combobox', { name: 'Timezone' })
    // A zone this browser doesn't list is still shown as chosen.
    expect(zone).toHaveValue('Mars/Olympus')
    await userEvent.selectOptions(zone, '')
    expect(editor.draft.timezone).toBe('')

    const from = screen.getByLabelText('From')
    await userEvent.type(from, '09:00')
    await userEvent.tab()
    await waitFor(() => expect(editor.draft.active_window_start).toBe('09:00'))
    await waitFor(() => expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ active_window_start: '09:00' })))

    const start = screen.getByLabelText('Start Date')
    await userEvent.type(start, '2026-04-01T08:30')
    await userEvent.tab()
    await waitFor(() => expect(editor.draft.start_date).toBe(new Date('2026-04-01T08:30').toISOString()))

    await userEvent.click(screen.getByRole('checkbox', { name: 'Run once then disable' }))
    expect(editor.draft.one_shot).toBe(true)
  })
})
