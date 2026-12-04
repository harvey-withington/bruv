// Addresses as people type them.

/** Gives a typed address a scheme: "example.com" becomes "https://example.com". */
export function withScheme(address: string): string {
  const url = address.trim()
  if (!url || /^(https?:\/\/|\/)/i.test(url)) return url
  return `https://${url}`
}

const VIDEO = /\.(mp4|webm|ogg|mov)(?:[?#]|$)/i

/** Whether an address (or the mime kept with it) is a video. */
export function isVideo(url: string, mime = ''): boolean {
  return mime.startsWith('video') || VIDEO.test(url)
}

/** The kind of media an address looks like, kept with the item when it is added. */
export function mediaKind(url: string): string {
  if (isVideo(url)) return 'video'
  return /\.gif(?:[?#]|$)/i.test(url) ? 'image/gif' : 'image'
}

/** Whether an address is one a browser can be sent to: a web address or a path, never a script or a reference. */
export function canOpen(url: string): boolean {
  return /^(https?:\/\/|\/)/i.test(url.trim())
}
