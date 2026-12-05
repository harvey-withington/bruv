import { fountainFormat } from './fountain'
import { markdownFormat } from './markdown'
import { countWords } from './text'
import type { DocumentFormat } from './types'

export type * from './types'
export { countWords } from './text'

// The formats the editor knows, chosen by a file's extension. A file no
// format claims is plain text: still edited, previewed as it is.

const plaintextFormat: DocumentFormat = { id: 'plaintext', extensions: [] }

const FORMATS: readonly DocumentFormat[] = [markdownFormat, fountainFormat]

/** The format of a file, by its extension; plain text when none claims it. */
export function documentFormatForPath(path: string): DocumentFormat {
  const name = documentName(path)
  const dot = name.lastIndexOf('.')
  if (dot <= 0) return plaintextFormat
  const ext = name.slice(dot).toLowerCase()
  return FORMATS.find((format) => format.extensions.includes(ext)) ?? plaintextFormat
}

/** A path's file name: the editor's title. */
export function documentName(path: string): string {
  return path.slice(Math.max(path.lastIndexOf('/'), path.lastIndexOf('\\')) + 1)
}

/** The words in a text, as its format counts them. */
export function documentWords(format: DocumentFormat, text: string): number {
  return (format.wordCount ?? countWords)(text)
}
