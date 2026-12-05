// This device's own presentation settings, kept by the desktop shell.
// Where there is no shell (a browser) the defaults apply; the settings
// dialog says so beside the controls it cannot offer.
import type { ShellApi, UIPreferences } from './api/contract.gen'

export const DEFAULT_RECENT_LIMIT = 21
export const DEFAULT_ACTIVITY_LIMIT = 25
export const MAX_RECENT_LIMIT = 100
export const MAX_ACTIVITY_LIMIT = 500

/** A stored limit as one the Inbox can use: whole, at least 1, at most `max`; anything else is the default. */
export function usableLimit(stored: number | undefined, fallback: number, max: number): number {
  if (stored === undefined || !Number.isFinite(stored) || stored < 1) return fallback
  return Math.min(max, Math.floor(stored))
}

export type TypeBadgeDisplay = 'text' | 'color' | 'hidden'

class DevicePreferences {
  value = $state<UIPreferences | null>(null)

  /** How many cards the Inbox's Recently Updated shows. */
  get recentLimit(): number {
    return usableLimit(this.value?.inbox_recent_cards_limit, DEFAULT_RECENT_LIMIT, MAX_RECENT_LIMIT)
  }

  /** How many entries the Inbox's Activity shows. */
  get activityLimit(): number {
    return usableLimit(this.value?.inbox_activity_limit, DEFAULT_ACTIVITY_LIMIT, MAX_ACTIVITY_LIMIT)
  }

  /** How a category shows the card types it takes: a bar of their colours (as 1.0 starts), their names, or not at all. */
  get typeBadgeDisplay(): TypeBadgeDisplay {
    const stored = this.value?.type_badge_display
    return stored === 'text' || stored === 'hidden' ? stored : 'color'
  }

  async load(shell: ShellApi | null): Promise<void> {
    this.value = null
    if (!shell) return
    try {
      this.value = await shell.getUIPreferences()
    } catch {
      // The defaults stand; the settings dialog shows the failure where the settings are.
    }
  }
}

export const devicePreferences = new DevicePreferences()
