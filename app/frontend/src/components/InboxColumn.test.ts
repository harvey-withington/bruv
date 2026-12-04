import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import InboxColumn from './InboxColumn.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>the cards</p>' }))
const base = { title: 'Activity', count: 3, failure: '', onretry: () => {}, loading: false, empty: '', children }

describe('InboxColumn', () => {
  it('names itself, counts, and shows its content', () => {
    render(InboxColumn, base)
    expect(screen.getByRole('region', { name: 'Activity' })).toHaveTextContent('3')
    expect(screen.getByText('the cards')).toBeInTheDocument()
  })

  it('says it is loading, or that there is nothing, in place of the content', async () => {
    const { rerender } = render(InboxColumn, { ...base, loading: true })
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    expect(screen.queryByText('the cards')).toBeNull()
    await rerender({ ...base, empty: 'No recent activity.' })
    expect(screen.getByText('No recent activity.')).toBeInTheDocument()
  })

  it('shows a failed load as a failure that can be tried again', async () => {
    const onretry = vi.fn()
    render(InboxColumn, { ...base, failure: "Couldn't load the activity: offline", onretry })
    expect(screen.getByRole('alert')).toHaveTextContent('offline')
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(onretry).toHaveBeenCalled()
  })
})
