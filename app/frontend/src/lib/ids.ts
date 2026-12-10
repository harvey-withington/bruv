// Random ids made in the browser. Never the crypto object's own UUID
// maker: a browser offers it only to a secure page, and BRUV is often opened over plain
// http on the home network (a phone going to http://<server>:9871), where
// calling it throws and whatever was being made silently isn't.
// crypto.getRandomValues is there on every page.

/** `bytes` random bytes as lowercase hex. */
export function randomHex(bytes: number): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(bytes)), (byte) => byte.toString(16).padStart(2, '0')).join('')
}

/** A random (version 4) UUID, for an id the server requires to be one. */
export function uuid(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6]! & 0x0f) | 0x40
  bytes[8] = (bytes[8]! & 0x3f) | 0x80
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}
