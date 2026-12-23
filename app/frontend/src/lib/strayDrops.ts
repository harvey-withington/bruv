// A file dropped where nothing takes it. Left alone, a browser opens it,
// possibly in place of BRUV, and the desktop app in a bare window of its
// own. Whatever does take files says so by preventing the
// event's default (the fileDrop action, UNCLI's chat), and is left to it.

function refuse(event: DragEvent): void {
  if (event.defaultPrevented || !event.dataTransfer?.types.includes('Files')) return
  event.preventDefault()
  event.dataTransfer.dropEffect = 'none'
}

/** Keeps files dropped outside any drop target from being opened. Returns what undoes it. */
export function refuseStrayDrops(): () => void {
  window.addEventListener('dragover', refuse)
  window.addEventListener('drop', refuse)
  return () => {
    window.removeEventListener('dragover', refuse)
    window.removeEventListener('drop', refuse)
  }
}
