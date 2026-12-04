import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import Icon from './Icon.svelte'

describe('Icon', () => {
  it('draws a curated icon, in its colour when it has one', () => {
    const { container } = render(Icon, { value: 'c:#ff0000:rocket' })
    expect(container.querySelector('svg')).toBeInTheDocument()
    expect(container.querySelector('.icon')).toHaveStyle({ color: '#ff0000' })
  })

  it('shows an uploaded image', () => {
    const { container } = render(Icon, { value: 'data:image/png;base64,AAA', size: 20 })
    const img = container.querySelector('img')
    expect(img).toHaveAttribute('src', 'data:image/png;base64,AAA')
    expect(img).toHaveAttribute('width', '20')
  })

  it('shows a placeholder naming an icon it does not know', () => {
    render(Icon, { value: 'no-such-icon' })
    expect(screen.getByRole('img', { name: 'Unknown icon: no-such-icon' })).toHaveTextContent('?')
  })

  it('draws nothing for no icon', () => {
    const { container } = render(Icon, { value: '' })
    expect(container.querySelector('.icon')).not.toBeInTheDocument()
  })
})
