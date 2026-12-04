import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import UrlBlock from './UrlBlock.svelte'

function setup(value: unknown) {
  const onchange = vi.fn()
  render(UrlBlock, { block: block('url', value), onchange })
  return { onchange }
}

describe('UrlBlock', () => {
  it('takes an address, adding https when there is no scheme', async () => {
    const { onchange } = setup('')
    await userEvent.click(screen.getByRole('button', { name: 'Paste a link…' }))
    await userEvent.keyboard('example.com{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'https://example.com' } })
  })

  it('shows a link by its caption, opening in a new window', () => {
    setup({ url: 'https://example.com', caption: 'Example' })
    const link = screen.getByRole('link', { name: 'Example' })
    expect(link).toHaveAttribute('href', 'https://example.com')
    expect(link).toHaveAttribute('target', '_blank')
  })

  it('reads the bare string older versions wrote', () => {
    setup('https://old.example')
    expect(screen.getByRole('link', { name: 'https://old.example' })).toBeInTheDocument()
  })

  it('never makes a link of an address a browser should not follow', () => {
    setup({ url: 'javascript:alert(1)', caption: 'Click me' })
    expect(screen.queryByRole('link')).toBeNull()
    expect(screen.getByText('Click me')).toBeInTheDocument()
  })

  it('keeps the caption when the address changes', async () => {
    const { onchange } = setup({ url: 'https://a.example', caption: 'A' })
    await userEvent.click(screen.getByRole('button', { name: 'Edit link' }))
    await userEvent.keyboard('https://b.example{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'https://b.example', caption: 'A' } })
  })

  it('adds a caption', async () => {
    const { onchange } = setup({ url: 'https://a.example' })
    await userEvent.click(screen.getByRole('button', { name: 'Add a caption' }))
    await userEvent.keyboard('The A site{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'https://a.example', caption: 'The A site' } })
  })
})
