import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import InboxColumn from './InboxColumn.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>the cards</p>' }))
const base = { title: 'Activity', failure: '', onretry: () => {}, loading: false, empty: '', children }

describe('InboxColumn', () => {
  it('names itself and shows its content', () => {
    render(InboxColumn, base)
    expect(screen.getByRole('heading', { name: 'Activity' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Activity' })).toHaveTextContent('the cards')
  })

  it('offers Clear search under the empty line of a search that matched nothing', async () => {
    const onclear = vi.fn()
    render(InboxColumn, { ...base, empty: 'No activities match "zebra"', onclear })
    await userEvent.click(screen.getByRole('button', { name: 'Clear search' }))
    expect(onclear).toHaveBeenCalled()
  })

  it('says it is loading, or that there is nothing, in place of the content', async () => {
    const { rerender } = render(InboxColumn, { ...base, loading: true })
    expect(screen.getByText('Loading board…')).toBeInTheDocument()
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
