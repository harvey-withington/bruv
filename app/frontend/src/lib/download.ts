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

/** A file the user picked or dropped, read as text. */
export interface PickedFile {
  name: string
  text: string
}

/** Reads a file as text; null when it cannot be read. */
export function readTextFile(file: File): Promise<PickedFile | null> {
  return new Promise((resolve) => {
    const reader = new FileReader()
    reader.onload = () => resolve(typeof reader.result === 'string' ? { name: file.name, text: reader.result } : null)
    reader.onerror = () => resolve(null)
    reader.readAsText(file)
  })
}

/** Asks for one file and resolves its name and text, or null when the user backs out. */
export function pickFile(accept: string): Promise<PickedFile | null> {
  return new Promise((resolve) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = accept
    input.addEventListener('change', () => {
      const file = input.files?.[0]
      resolve(file ? readTextFile(file) : null)
    })
    input.addEventListener('cancel', () => resolve(null))
    input.click()
  })
}

/** Asks for one file and resolves its text, or null when the user backs out. */
export async function pickTextFile(accept: string): Promise<string | null> {
  return (await pickFile(accept))?.text ?? null
}
