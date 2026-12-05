// Document formats: what the document editor knows about one kind of
// plain-text file that reads as something else (Markdown, a Fountain
// screenplay). Pure functions over the text, as 1.0's were, so they run
// in tests and anywhere the editor does; CodeMirror's half (highlighting)
// is in lib/editor/languages.ts, keyed by the format's id.

export type DocumentFormatId = 'markdown' | 'fountain' | 'plaintext'

/** One entry of the outline: a heading, a scene, a section. */
export interface OutlineNode {
  /** Unique within one outline: the line it starts on. */
  id: string
  /** How deep, 1 being the top. */
  level: number
  title: string
  /** The line it starts on, from 1: where the editor goes when it is clicked. */
  line: number
  /** A second line under the title (a Fountain synopsis). */
  description?: string
}

export interface DocumentFormat {
  id: DocumentFormatId
  /** Lower-case, with the dot: ['.md', '.markdown']. */
  extensions: string[]
  /** Headings, scenes or sections for the outline; a format without one has no outline. */
  outline?: (text: string) => OutlineNode[]
  /** Words for the status line; every word in the text when absent. */
  wordCount?: (text: string) => number
  /** Whether the preview is worth printing as it is (a screenplay is; plain text is not). */
  printable?: boolean
}
