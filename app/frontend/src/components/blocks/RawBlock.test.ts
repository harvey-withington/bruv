import { render, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import { block } from './fixtures'
import RawBlock from './RawBlock.svelte'

it('says there is no editor and shows what the block holds', () => {
  render(RawBlock, { block: block('video', { src: 'a.mp4' }) })
  expect(screen.getByText(/no editor for "video" blocks/)).toBeInTheDocument()
  expect(screen.getByText(/"src": "a.mp4"/)).toBeInTheDocument()
})

it('shows nothing more for an empty block', () => {
  const { container } = render(RawBlock, { block: block('video', null) })
  expect(container.querySelector('pre')).toBeNull()
})
