import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import CardTypeLook from './CardTypeLook.svelte'

describe('CardTypeLook', () => {
  it('shows the badge it makes and offers the colours and an icon', async () => {
    render(CardTypeLook, { color: '#6366f1', icon: '', preview: 'Episode' })
    expect(screen.getByText('Episode')).toBeTruthy()
    expect(screen.getByRole('button', { name: '#6366f1' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: '#22c55e' })).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(screen.getByRole('button', { name: '#22c55e' }))
    expect(screen.getByRole('button', { name: '#22c55e' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: /No icon/ })).toBeTruthy()
    expect(screen.getByText('Pick icon')).toBeTruthy()
  })
})
