// An entity's icon is one string, holding one of:
//
//   ''                          no icon
//   <name>                      one of the curated icons (lib/icons.ts)
//   data:image/png;base64,...   an uploaded image
//   c:#rrggbb:<either>          either of those, in a chosen colour
//
// The colour runs from offset 2 to the next ':'. A hex colour never holds
// a ':', so this is unambiguous even around a data: URL.

export interface IconValue {
  color: string | null
  /** The icon without its colour: a name or a data: URL. */
  inner: string
}

export function parseIconValue(value: string): IconValue {
  if (value.startsWith('c:')) {
    const end = value.indexOf(':', 2)
    if (end > 2) return { color: value.slice(2, end), inner: value.slice(end + 1) }
  }
  return { color: null, inner: value }
}

/** The icon in a colour, or without one when color is null. */
export function withIconColor(inner: string, color: string | null): string {
  if (!inner) return ''
  return color ? `c:${color}:${inner}` : inner
}

export function isImageIcon(inner: string): boolean {
  return inner.startsWith('data:')
}
