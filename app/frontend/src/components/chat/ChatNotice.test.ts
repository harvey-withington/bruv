import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import ChatNotice from './ChatNotice.svelte'

describe('ChatNotice', () => {
  it('warns when the reply is missing or incomplete', () => {
    render(ChatNotice, { notice: { code: 'cut_off', used: 4000 } })
    const note = screen.getByRole('note')
    expect(note).toHaveTextContent(`Ran out of room and was cut off (${(4000).toLocaleString()} tokens).`)
    expect(note).toHaveClass('warning')
  })

  it('only informs when the reply was stopped', () => {
    render(ChatNotice, { notice: { code: 'stopped' }, footer: true })
    const note = screen.getByRole('note')
    expect(note).toHaveTextContent('Stopped.')
    expect(note).not.toHaveClass('warning')
    expect(note).toHaveClass('footer')
  })
})
