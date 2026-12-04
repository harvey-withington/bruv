// The capture dialog, opened from wherever a capture starts: the header,
// a slide deck, or another app sharing to the installed one.
import type { DeckTarget, SharedPost } from './options'

export interface CaptureRequest {
  /** What to start from: an address shared to the app, with what came with it. */
  shared?: SharedPost
  /** The deck the post can be added to as a slide. */
  deck?: DeckTarget
  /** Capture without asking when the vault's preferences say nothing needs deciding. */
  quick?: boolean
}

class CaptureDialogState {
  request = $state<CaptureRequest | null>(null)

  open(request: CaptureRequest = {}): void {
    this.request = request
  }

  close(): void {
    this.request = null
  }
}

export const captureDialog = new CaptureDialogState()
