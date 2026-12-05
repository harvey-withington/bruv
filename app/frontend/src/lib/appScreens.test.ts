import { describe, expect, it } from 'vitest'
import { appScreens } from './appScreens.svelte'

describe('appScreens', () => {
  it('opens Settings on its first tab or a named one, and closes everything', () => {
    expect(appScreens.settingsTab).toBeNull()
    appScreens.openSettings()
    expect(appScreens.settingsTab).toBe('')
    appScreens.openSettings('capture')
    appScreens.profile = true
    appScreens.mcpServers = true
    appScreens.cardTypes = true
    appScreens.about = true
    appScreens.shortcuts = true
    expect(appScreens.settingsTab).toBe('capture')
    appScreens.closeAll()
    expect([appScreens.settingsTab, appScreens.profile, appScreens.mcpServers, appScreens.cardTypes, appScreens.about, appScreens.shortcuts]).toEqual([null, false, false, false, false, false])
  })
})
