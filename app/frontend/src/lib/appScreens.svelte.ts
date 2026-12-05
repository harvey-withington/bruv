// The app's own screens that more than one place opens: Settings (on a
// chosen tab), the user profile, the MCP servers, Card types, About and the
// keyboard shortcuts. The sidebar shows them; the top bar, the sidebar's
// own buttons and the ? key ask for them here.
class AppScreens {
  /** The Settings tab to show; null while Settings is closed, '' for its first tab. */
  settingsTab = $state<string | null>(null)
  /** 1.0's User Profile dialog, opened from the sidebar's footer. */
  profile = $state(false)
  /** 1.0's MCP Servers dialog, opened from the top bar. */
  mcpServers = $state(false)
  cardTypes = $state(false)
  about = $state(false)
  shortcuts = $state(false)

  openSettings(tab = ''): void {
    this.settingsTab = tab
  }

  closeAll(): void {
    this.settingsTab = null
    this.profile = false
    this.mcpServers = false
    this.cardTypes = false
    this.about = false
    this.shortcuts = false
  }
}

export const appScreens = new AppScreens()
