import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import WaitingForApproval from './WaitingForApproval.svelte'

describe('WaitingForApproval', () => {
  it('says it is waiting for a paired device, and what to allow there', () => {
    render(WaitingForApproval, { hint: 'Choose Allow for Pixel.' })
    expect(screen.getByRole('status')).toHaveTextContent('Waiting for approval on a paired device')
    expect(screen.getByText('Choose Allow for Pixel.')).toBeInTheDocument()
  })
})
