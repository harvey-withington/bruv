// The app's own screens that more than one place opens: Settings (on a
// chosen tab), Card types, About and the keyboard shortcuts. The sidebar
// shows them; the top bar, the sidebar's own buttons and the ? key ask for
// them here.
class AppScreens {
  /** The Settings tab to show; null while Settings is closed, '' for its first tab. */
  settingsTab = $state<string | null>(null)
  cardTypes = $state(false)
  about = $state(false)
  shortcuts = $state(false)

  openSettings(tab = ''): void {
    this.settingsTab = tab
  }

  closeAll(): void {
    this.settingsTab = null
    this.cardTypes = false
    this.about = false
    this.shortcuts = false
  }
}

export const appScreens = new AppScreens()
