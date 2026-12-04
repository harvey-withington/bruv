// Colours that come from data (a tag's, a card type's), never from the
// theme: the only question asked of them is which text reads on them.

/** The red, green and blue of a "#rgb" or "#rrggbb" colour, 0 to 255; null for anything else. */
export function parseHex(color: string): [number, number, number] | null {
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(color.trim())?.[1]
  if (!hex) return null
  const full = hex.length === 3 ? [...hex].map((digit) => digit + digit).join('') : hex
  return [0, 2, 4].map((at) => parseInt(full.slice(at, at + 2), 16)) as [number, number, number]
}

/** What a person typed as a colour, as "#rrggbb" in lower case; null unless it is six hex digits, with or without the "#". */
export function normalizeHex(text: string): string | null {
  const digits = /^#?([0-9a-f]{6})$/i.exec(text.trim())?.[1]
  return digits ? `#${digits.toLowerCase()}` : null
}

/** Whether a colour is light enough that dark text reads better on it than white. */
export function isLight(color: string | undefined): boolean {
  const rgb = color ? parseHex(color) : null
  if (!rgb) return false
  const [r, g, b] = rgb.map((channel) => {
    const share = channel / 255
    return share <= 0.03928 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4
  }) as [number, number, number]
  // WCAG relative luminance; above this, black has the better contrast.
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.4
}
