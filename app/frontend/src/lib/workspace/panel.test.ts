import { beforeEach, describe, expect, it } from 'vitest'
import { clampWidth, DEFAULT_WIDTH, MAX_WIDTH, MIN_WIDTH, workspacePanel } from './panel.svelte'

beforeEach(() => {
  localStorage.clear()
  workspacePanel.reset()
})

describe('the Workspace panel layout', () => {
  it('starts closed, at its default width, with its sections folded', () => {
    expect([workspacePanel.open, workspacePanel.width, workspacePanel.shows('details')]).toEqual([false, DEFAULT_WIDTH, false])
  })

  it('remembers whether it is open', () => {
    workspacePanel.toggle()
    expect(workspacePanel.open).toBe(true)
    workspacePanel.open = false
    workspacePanel.reset()
    expect(workspacePanel.open).toBe(true)
  })

  it('keeps its width within limits, and remembers it once the drag ends', () => {
    expect([clampWidth(10), clampWidth(5000), clampWidth(Number.NaN)]).toEqual([MIN_WIDTH, MAX_WIDTH, DEFAULT_WIDTH])
    workspacePanel.resize(512.4)
    expect(localStorage.getItem('bruv-workspace-panel-width')).toBeNull()
    workspacePanel.keep()
    workspacePanel.reset()
    expect(workspacePanel.width).toBe(512)
  })

  it('remembers which sections are unfolded, and survives junk in storage', () => {
    workspacePanel.setSection('publishing', true)
    workspacePanel.reset()
    expect([workspacePanel.shows('publishing'), workspacePanel.shows('settings')]).toEqual([true, false])
    localStorage.setItem('bruv-workspace-panel-sections', 'not json')
    workspacePanel.reset()
    expect(workspacePanel.shows('publishing')).toBe(false)
  })
})
