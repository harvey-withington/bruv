import { beforeEach, describe, expect, it } from 'vitest'
import { workspacePanel } from './panel.svelte'

beforeEach(() => {
  localStorage.clear()
  workspacePanel.reset()
})

describe('the Workspace panel layout', () => {
  it('starts with its sections folded', () => {
    expect([workspacePanel.shows('device'), workspacePanel.shows('details')]).toEqual([false, false])
  })

  it('remembers which sections are unfolded, and survives junk in storage', () => {
    workspacePanel.setSection('device', true)
    workspacePanel.reset()
    expect([workspacePanel.shows('device'), workspacePanel.shows('details')]).toEqual([true, false])
    localStorage.setItem('bruv-workspace-panel-sections', 'not json')
    workspacePanel.reset()
    expect(workspacePanel.shows('device')).toBe(false)
  })
})
