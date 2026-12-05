import { describe, expect, it } from 'vitest'
import { appScreens } from './appScreens.svelte'

describe('appScreens', () => {
  it('opens Settings on its first tab or a named one, and closes everything', () => {
    expect(appScreens.settingsTab).toBeNull()
    appScreens.openSettings()
    expect(appScreens.settingsTab).toBe('')
    appScreens.openSettings('mcp-servers')
    appScreens.cardTypes = true
    appScreens.about = true
    appScreens.shortcuts = true
    expect(appScreens.settingsTab).toBe('mcp-servers')
    appScreens.closeAll()
    expect([appScreens.settingsTab, appScreens.cardTypes, appScreens.about, appScreens.shortcuts]).toEqual([null, false, false, false])
  })
})
