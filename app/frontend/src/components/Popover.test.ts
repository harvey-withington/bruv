import { fireEvent, render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import Popover from './Popover.svelte'

const children = createRawSnippet(() => ({ render: () => '<button>Checklist</button>' }))

function setup() {
  const anchor = document.createElement('button')
  document.body.appendChild(anchor)
  const onclose = vi.fn()
  render(Popover, { props: { anchor, label: 'Promote to…', role: 'menu', onclose, children } })
  return { anchor, onclose }
}

describe('Popover', () => {
  it('shows its content over the page, named for assistive tech', () => {
    setup()
    const menu = screen.getByRole('menu', { name: 'Promote to…' })
    expect(menu.parentElement).toBe(document.body)
    expect(screen.getByRole('button', { name: 'Checklist' })).toBeInTheDocument()
  })

  it('closes on Escape, and lets the key go no further', async () => {
    const { onclose } = setup()
    expect(await fireEvent.keyDown(document.body, { key: 'Escape' })).toBe(false)
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('keeps Escape even when the close handler returns false', async () => {
    const anchor = document.createElement('button')
    let open = true
    render(Popover, { props: { anchor, label: 'Menu', onclose: () => (open = false), children } })
    expect(await fireEvent.keyDown(document.body, { key: 'Escape' })).toBe(false)
    expect(open).toBe(false)
  })

  it('closes on a press elsewhere, but leaves a press on its anchor to the anchor', async () => {
    const { anchor, onclose } = setup()
    await fireEvent.pointerDown(anchor)
    await fireEvent.pointerDown(screen.getByRole('button', { name: 'Checklist' }))
    expect(onclose).not.toHaveBeenCalled()
    await fireEvent.pointerDown(document.body)
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})
