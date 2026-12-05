// The names Save as works with, as 1.0's.

/** "post.md" gives "post (copy).md": the name Save as offers first. */
export function copyName(name: string): string {
  const dot = name.lastIndexOf('.')
  return dot > 0 ? `${name.slice(0, dot)} (copy)${name.slice(dot)}` : `${name} (copy)`
}

/** A typed name kept to the original's format: with no extension it gets the original's, so the copy opens in the same editor. */
export function saveAsName(typed: string, original: string): string {
  const name = typed.trim()
  const dot = original.lastIndexOf('.')
  if (!name || name.lastIndexOf('.') > 0 || dot <= 0) return name
  return name + original.slice(dot)
}
