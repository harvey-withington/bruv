import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import PairingCodeField from './PairingCodeField.svelte'

describe('PairingCodeField', () => {
  it('takes a code under its label, with what it is for', async () => {
    render(PairingCodeField, { value: '', hint: 'Show a code on a paired device.' })
    const field = screen.getByLabelText('Pairing code')
    await userEvent.type(field, 'abcde23456')
    expect(field).toHaveValue('abcde23456')
    expect(screen.getByText('Show a code on a paired device.')).toBeInTheDocument()
  })

  it('can be turned off while a request is on its way', () => {
    render(PairingCodeField, { value: 'ABC', hint: 'x', disabled: true })
    expect(screen.getByLabelText('Pairing code')).toBeDisabled()
  })
})
