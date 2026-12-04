import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import SecretField from './SecretField.svelte'

describe('SecretField', () => {
  it('hides what it holds until asked to show it', async () => {
    const { container } = render(SecretField, { id: 'pw', value: 'hunter2' })
    const field = container.querySelector('input')!
    expect(field).toHaveValue('hunter2')
    expect(field).toHaveAttribute('type', 'password')
    await userEvent.click(screen.getByRole('button', { name: 'Show' }))
    expect(field).toHaveAttribute('type', 'text')
    await userEvent.click(screen.getByRole('button', { name: 'Hide' }))
    expect(field).toHaveAttribute('type', 'password')
  })
})
