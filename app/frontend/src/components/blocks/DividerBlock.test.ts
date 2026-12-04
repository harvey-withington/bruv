import { render, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import DividerBlock from './DividerBlock.svelte'

it('is a line', () => {
  render(DividerBlock)
  expect(screen.getByRole('separator')).toBeInTheDocument()
})
