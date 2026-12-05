// Bytes the server hands out at an address rather than through a call:
// an attachment, by the short-lived URL the API gives for it.

// String.fromCharCode takes only so many arguments at once.
const CHUNK = 0x8000

/** What is at an address, as base64. Rejects when it cannot be fetched. */
export async function fetchBase64(url: string, send: typeof fetch = fetch): Promise<string> {
  const response = await send(url)
  if (!response.ok) throw new Error(`${response.status} ${response.statusText}`.trim())
  const bytes = new Uint8Array(await response.arrayBuffer())
  let binary = ''
  for (let at = 0; at < bytes.length; at += CHUNK) binary += String.fromCharCode(...bytes.subarray(at, at + CHUNK))
  return btoa(binary)
}

/** What is at an address, as it is. Rejects when it cannot be fetched. */
export async function fetchBlob(url: string, send: typeof fetch = fetch): Promise<Blob> {
  const response = await send(url)
  if (!response.ok) throw new Error(`${response.status} ${response.statusText}`.trim())
  return response.blob()
}
