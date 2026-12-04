import { render } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import Spinner from './Spinner.svelte'

describe('Spinner', () => {
  it('draws its circle at the size asked, hidden from assistive tech', () => {
    const { container } = render(Spinner, { size: 20 })
    const spinner = container.querySelector('.spinner')
    expect(spinner).toHaveAttribute('aria-hidden', 'true')
    expect(spinner?.querySelector('svg')).toHaveAttribute('width', '20')
  })
})
