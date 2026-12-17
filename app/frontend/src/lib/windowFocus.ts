// The desktop window tells its shell whether the user is in it, so a chat
// waiting on them (a CLI's approval) is told through the OS only when
// they are elsewhere. A browser has no shell, and tells no one.
import type { ShellApi } from './api/contract.gen'

/** Reports the window's focus now and whenever it changes; the result stops it. */
export function reportWindowFocus(shell: ShellApi): () => void {
  let last: boolean | null = null
  const report = () => {
    const focused = document.hasFocus() && document.visibilityState === 'visible'
    if (focused === last) return
    last = focused
    // Missed, the worst is a notification the user didn't need.
    shell.updateWindowFocus(focused).catch(() => (last = null))
  }
  window.addEventListener('focus', report)
  window.addEventListener('blur', report)
  document.addEventListener('visibilitychange', report)
  report()
  return () => {
    window.removeEventListener('focus', report)
    window.removeEventListener('blur', report)
    document.removeEventListener('visibilitychange', report)
  }
}
