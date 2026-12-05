// What the UI needs to know about a file: how big to call it, what kind
// of thing it is, and how to hand its bytes to the vault.

/** "512 B", "1.5 KB", "3.2 MB", "3.5 GB": one decimal above bytes. */
export function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`
  return `${(bytes / 1024 ** 3).toFixed(1)} GB`
}

export type FileKind = 'image' | 'video' | 'audio' | 'pdf' | 'html' | 'text' | 'other'

const TEXT_EXTENSIONS = ['md', 'markdown', 'mdown', 'mkd', 'txt', 'fountain', 'spmd', 'json', 'yaml', 'yml', 'csv', 'xml', 'log']
const TEXT_MIMES = ['application/json', 'application/xml', 'application/yaml', 'application/x-yaml']

function extension(name: string): string {
  const dot = name.lastIndexOf('.')
  return dot < 0 ? '' : name.slice(dot + 1).toLowerCase()
}

/** What a file is, for choosing its icon and how to show it. HTML is never text: it is shown sandboxed. */
export function fileKind(name: string, mime: string): FileKind {
  const type = mime.toLowerCase().split(';')[0]!.trim()
  const ext = extension(name)
  if (ext === 'html' || ext === 'htm' || type === 'text/html') return 'html'
  if (type.startsWith('image/')) return 'image'
  if (type.startsWith('video/')) return 'video'
  if (type.startsWith('audio/')) return 'audio'
  if (type === 'application/pdf') return 'pdf'
  if (TEXT_EXTENSIONS.includes(ext) || type.startsWith('text/') || TEXT_MIMES.includes(type)) return 'text'
  return 'other'
}

/** A file's bytes as base64, the way the vault takes them. */
export function readBase64(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      const url = typeof reader.result === 'string' ? reader.result : ''
      resolve(url.slice(url.indexOf(',') + 1))
    }
    reader.onerror = () => reject(reader.error ?? new Error('unreadable file'))
    reader.readAsDataURL(file)
  })
}

/** A file's bytes as text. */
export function readText(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : '')
    reader.onerror = () => reject(reader.error ?? new Error('unreadable file'))
    reader.readAsText(file)
  })
}

/** The file that base64 from the vault (or from a card file) holds. Throws when it is not base64. */
export function fileFromBase64(data: string, name: string, mime: string): File {
  const binary = atob(data)
  const bytes = new Uint8Array(binary.length)
  for (let at = 0; at < binary.length; at++) bytes[at] = binary.charCodeAt(at)
  return new File([bytes], name, { type: mime })
}
