// Files in and out of the browser: every surface is a web page, so a file
// is saved by downloading it and opened by picking it.

/** A name safe to save a file under: no path or shell characters, at most 80 long. */
export function fileStem(name: string, fallback = 'file'): string {
  const stem = name.replace(/[\\/:*?"<>|]/g, '-').replace(/\s+/g, ' ').trim().slice(0, 80)
  return stem || fallback
}

/** Saves text as a file, through the browser's own download. */
export function downloadText(filename: string, text: string, mime = 'application/json'): void {
  const url = URL.createObjectURL(new Blob([text], { type: mime }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

/** Asks for one file and resolves its text, or null when the user backs out. */
export function pickTextFile(accept: string): Promise<string | null> {
  return new Promise((resolve) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = accept
    input.addEventListener('change', () => {
      const file = input.files?.[0]
      if (!file) return resolve(null)
      const reader = new FileReader()
      reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : null)
      reader.onerror = () => resolve(null)
      reader.readAsText(file)
    })
    input.addEventListener('cancel', () => resolve(null))
    input.click()
  })
}
