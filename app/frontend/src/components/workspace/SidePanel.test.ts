import { fireEvent, render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { viewport } from '../../lib/viewport.svelte'
import { DEFAULT_WIDTH, workspacePanel } from '../../lib/workspace/panel.svelte'
import SidePanel from './SidePanel.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>The files</p>' }))

function setup() {
  const onclose = vi.fn()
  render(SidePanel, { props: { label: 'Workspace', layout: workspacePanel, onclose, children } })
  return { onclose, panel: screen.getByRole('complementary', { name: 'Workspace' }) }
}

beforeEach(() => {
  viewport.layout = 'wide'
  workspacePanel.reset()
})
afterEach(() => (viewport.layout = 'wide'))

describe('SidePanel', () => {
  it('sits beside the board at the width kept on the device', () => {
    const { panel } = setup()
    expect(panel.style.width).toBe(`${DEFAULT_WIDTH}px`)
    expect(screen.getByText('The files')).toBeInTheDocument()
  })

  it('is resized from its edge with the arrow keys, and keeps the width', async () => {
    const { panel } = setup()
    const splitter = screen.getByRole('slider', { name: 'Resize the panel' })
    await fireEvent.input(splitter, { target: { value: '508' } })
    expect([workspacePanel.width, panel.style.width]).toEqual([508, '508px'])
    expect(localStorage.getItem('bruv-workspace-panel-width')).toBeNull()
    await fireEvent.change(splitter)
    expect(localStorage.getItem('bruv-workspace-panel-width')).toBe('508')
  })

  it('is the whole screen on a phone, and Escape closes it', async () => {
    viewport.layout = 'phone'
    const { onclose, panel } = setup()
    expect(panel.parentElement).toBe(document.body)
    expect(screen.queryByRole('slider')).toBeNull()
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})
