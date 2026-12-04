// Paths inside a workspace: always relative to its folder, with "/"
// between the parts, whatever the machine holding the files uses.

/** The last part of a path: what a row in the tree is called. */
export function baseName(path: string): string {
  const cut = path.lastIndexOf('/')
  return cut === -1 ? path : path.slice(cut + 1)
}

/** The folder a path is in; '' is the workspace's own folder. */
export function parentPath(path: string): string {
  const cut = path.lastIndexOf('/')
  return cut === -1 ? '' : path.slice(0, cut)
}

/** A path as the workspace keeps it: "/" between the parts, none at either end, no empty part. */
export function cleanPath(path: string): string {
  return path.replace(/\\/g, '/').split('/').map((part) => part.trim()).filter(Boolean).join('/')
}

/** A name typed for something inside a folder, as a path from the workspace's folder. */
export function childPath(dir: string, name: string): string {
  return cleanPath(`${dir}/${name}`)
}

/** Every folder above a path, outermost first: 'a/b/c.md' gives ['a', 'a/b']. */
export function ancestors(path: string): string[] {
  const parts = cleanPath(path).split('/').slice(0, -1)
  return parts.map((_, index) => parts.slice(0, index + 1).join('/'))
}

/** Whether a path is one the server lists: a path with an empty part has no place in a tree. */
export function isListable(path: string): boolean {
  return path.length > 0 && !path.startsWith('/') && !path.endsWith('/') && !path.includes('//')
}

const MARKDOWN = /\.(md|markdown|mdown|mkd)$/i

/** Whether a file is shown with a Markdown preview beside its text. */
export function isMarkdown(path: string): boolean {
  return MARKDOWN.test(path)
}
