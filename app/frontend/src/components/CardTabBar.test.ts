import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { ClipboardList, Timer } from 'lucide-svelte'
import { describe, expect, it, vi } from 'vitest'
import CardTabBar from './CardTabBar.svelte'

describe('CardTabBar', () => {
  it('marks the active tab, asks for another, and shows counts and dots', async () => {
    const onselect = vi.fn()
    render(CardTabBar, {
      tabs: [
        { id: 'details', label: 'Details', icon: ClipboardList, count: 3 },
        { id: 'agent', label: 'Agent', icon: Timer, dot: 'running' },
      ],
      active: 'details',
      label: 'Card sections',
      onselect,
    })
    expect(screen.getByRole('tablist', { name: 'Card sections' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: /Details/ })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: /Details/ })).toHaveTextContent('3')
    expect(screen.getByRole('status', { name: 'Running' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: /Agent/ }))
    expect(onselect).toHaveBeenCalledWith('agent')
  })

  it('shows no count of nothing', () => {
    render(CardTabBar, { tabs: [{ id: 'a', label: 'Attachments', icon: ClipboardList, count: 0 }], active: 'a', label: 'x', onselect: () => {} })
    expect(screen.getByRole('tab')).toHaveTextContent(/^Attachments$/)
  })
})
