// Pending clips: the extension's half of BRUV's completion flow.
//
// When the server captures an address shared from a phone and the platform
// turns it away, the server can't read the post: it makes a PENDING card
// holding just the address, with its deck slide already added and bound to
// it. This extension, a real, logged-in browser, is what finishes the job:
// open the address, capture it with the same DOM plugins, and send the
// result back, which fills the card's blocks in place so the slide shows
// the post.
//
// Shared by the background worker (the toolbar badge's count) and the
// popup (the list of clips waiting to be completed).

import type { ClipperSettings } from './types'
import { loadSettings } from './api'
import { listPendingCaptures, type PendingCard } from './bruv'

export type { PendingCard }

// Badge amber: "waiting on you", not an error. Matches the pending accent
// used for capture states elsewhere in BRUV.
const BADGE_COLOR = '#d97706'

// loadPendingCards is the clips waiting, the most recently changed first.
export async function loadPendingCards(s: ClipperSettings, limit: number): Promise<PendingCard[]> {
  return (await listPendingCaptures(s)).slice(0, limit)
}

// refreshPendingBadge stamps the count of waiting clips onto the toolbar
// icon. Best-effort by design: offline or unpaired leaves the last known
// badge alone rather than flashing a misleading zero. This runs on alarms
// and startup, where the user isn't watching and can't act on an error.
export async function refreshPendingBadge(): Promise<void> {
  try {
    const settings = await loadSettings()
    if (!settings || !settings.repoID) return
    const n = (await listPendingCaptures(settings)).length
    await chrome.action.setBadgeText({ text: n > 0 ? String(n) : '' })
    await chrome.action.setBadgeBackgroundColor({ color: BADGE_COLOR })
  } catch (err) {
    console.warn('pending badge refresh failed:', err)
  }
}
