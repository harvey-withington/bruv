// `attachment:<card id>/<attachment id>`: how a block's value names one of
// a card's attachments (an image, a clip, a slide's picture). When a card
// is imported or merged its attachments are uploaded again and get new
// ids, so every reference in its blocks has to follow the copies; left
// alone they would point at a card in another vault, or one deleted since.

export const ATTACHMENT_REF_PREFIX = 'attachment:'

export interface AttachmentRef {
  cardId: string
  attachmentId: string
}

/** Reads a reference; null for anything else (a plain URL, a bare id, nothing). */
export function parseAttachmentRef(value: string | null | undefined): AttachmentRef | null {
  if (!value || !value.startsWith(ATTACHMENT_REF_PREFIX)) return null
  const rest = value.slice(ATTACHMENT_REF_PREFIX.length)
  const slash = rest.indexOf('/')
  if (slash <= 0 || slash === rest.length - 1) return null
  return { cardId: rest.slice(0, slash), attachmentId: rest.slice(slash + 1) }
}

export function formatAttachmentRef(ref: AttachmentRef): string {
  return `${ATTACHMENT_REF_PREFIX}${ref.cardId}/${ref.attachmentId}`
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** The references on each line of a string: a slide with several images joins them with newlines. */
function refsIn(text: string): AttachmentRef[] {
  if (!text.includes(ATTACHMENT_REF_PREFIX)) return []
  return text.split('\n').flatMap((line) => parseAttachmentRef(line) ?? [])
}

/** Every attachment reference anywhere inside a value. */
export function collectAttachmentRefs(value: unknown): AttachmentRef[] {
  if (typeof value === 'string') return refsIn(value)
  if (Array.isArray(value)) return value.flatMap(collectAttachmentRefs)
  return isRecord(value) ? Object.values(value).flatMap(collectAttachmentRefs) : []
}

/**
 * A copy of the value with its references re-pointed: one whose attachment
 * is in `copies` (old id to new id) now names the copy on `cardId`, and a
 * slide linked to a card those attachments came from is linked to `cardId`
 * too. A reference to anything that was not copied is left as it was.
 */
export function rehomeAttachmentRefs<T>(value: T, copies: ReadonlyMap<string, string>, cardId: string): T {
  if (copies.size === 0) return value
  const sourceCards = new Set(
    collectAttachmentRefs(value)
      .filter((ref) => copies.has(ref.attachmentId))
      .map((ref) => ref.cardId),
  )

  const text = (line: string): string => {
    const ref = parseAttachmentRef(line)
    const copy = ref && copies.get(ref.attachmentId)
    return copy ? formatAttachmentRef({ cardId, attachmentId: copy }) : line
  }
  const walk = (inner: unknown): unknown => {
    if (typeof inner === 'string') return inner.includes(ATTACHMENT_REF_PREFIX) ? inner.split('\n').map(text).join('\n') : inner
    if (Array.isArray(inner)) return inner.map(walk)
    if (!isRecord(inner)) return inner
    return Object.fromEntries(Object.entries(inner).map(([key, item]) => [key, key === 'cardId' && typeof item === 'string' && sourceCards.has(item) ? cardId : walk(item)]))
  }
  // walk returns what it was given, shape for shape: only strings change.
  return walk(value) as T
}
