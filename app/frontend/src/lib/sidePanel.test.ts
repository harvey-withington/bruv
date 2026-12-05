import { beforeEach, describe, expect, it } from 'vitest'
import { clampWidth, DEFAULT_WIDTH, MAX_WIDTH, MIN_WIDTH, sidePanel } from './sidePanel.svelte'

beforeEach(() => {
  localStorage.clear()
  sidePanel.reset()
})

describe('the side panel beside the board', () => {
  it('starts closed on the chat, at its default width', () => {
    expect([sidePanel.open, sidePanel.tab, sidePanel.width]).toEqual([false, 'chat', DEFAULT_WIDTH])
  })

  it("opens on a tab, switches to another, and closes when that tab's button is pressed again, as 1.0's", () => {
    sidePanel.toggle('workspace')
    expect([sidePanel.showing('workspace'), sidePanel.showing('chat')]).toEqual([true, false])
    sidePanel.toggle('chat')
    expect([sidePanel.open, sidePanel.tab]).toEqual([true, 'chat'])
    sidePanel.toggle('chat')
    expect([sidePanel.open, sidePanel.tab]).toEqual([false, 'chat'])
  })

  it('remembers whether it is open and the tab in front, and survives junk in storage', () => {
    sidePanel.show('workspace')
    sidePanel.open = false
    sidePanel.reset()
    expect([sidePanel.open, sidePanel.tab]).toEqual([true, 'workspace'])
    localStorage.setItem('bruv-side-panel-tab', 'files')
    sidePanel.reset()
    expect(sidePanel.tab).toBe('chat')
  })

  it('keeps its width within limits, and remembers it once the drag ends', () => {
    expect([clampWidth(10), clampWidth(5000), clampWidth(Number.NaN)]).toEqual([MIN_WIDTH, MAX_WIDTH, DEFAULT_WIDTH])
    sidePanel.resize(512.4)
    expect(localStorage.getItem('bruv-side-panel-width')).toBeNull()
    sidePanel.keep()
    sidePanel.reset()
    expect(sidePanel.width).toBe(512)
  })
})
