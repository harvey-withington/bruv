import { splitLines, stripInlineMarkdown } from './text'
import type { DocumentFormat, OutlineNode } from './types'

// Markdown. The preview is the app's own Markdown (components/Markdown),
// so a workspace .md reads exactly as a card's text does. The outline is
// 1.0's line scanner: both heading syntaxes, and a "#" inside fenced code
// is not a heading.

const ATX = /^ {0,3}(#{1,6})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$/
const ATX_EMPTY = /^ {0,3}#{1,6}[ \t]*$/
const FENCE = /^ {0,3}(`{3,}|~{3,})/
const SETEXT_H1 = /^ {0,3}=+[ \t]*$/
const SETEXT_H2 = /^ {0,3}-+[ \t]*$/
const BLANK = /^[ \t]*$/
const LIST_OR_QUOTE = /^ {0,3}(?:[-*+]|\d+[.)])[ \t]|^ {0,3}>/

export function markdownOutline(text: string): OutlineNode[] {
  const out: OutlineNode[] = []
  const lines = splitLines(text)
  let fence: string | null = null
  // The line before, while it could be a setext heading's text.
  let paragraphLine: string | null = null
  lines.forEach((raw, i) => {
    const fenceMatch = FENCE.exec(raw)
    if (fence !== null) {
      const marker = fenceMatch?.[1]
      if (marker && marker[0] === fence[0] && marker.length >= fence.length) fence = null
      paragraphLine = null
      return
    }
    if (fenceMatch) {
      fence = fenceMatch[1] ?? null
      paragraphLine = null
      return
    }
    const atx = ATX.exec(raw)
    if (atx || ATX_EMPTY.test(raw)) {
      const title = atx ? stripInlineMarkdown(atx[2] ?? '') : ''
      if (atx && title) out.push({ id: String(i + 1), level: (atx[1] ?? '#').length, title, line: i + 1 })
      paragraphLine = null
      return
    }
    // Setext: a paragraph's line with === (h1) or --- (h2) under it. Only
    // the one line before counts, so a rule under a list item is no heading.
    if (paragraphLine !== null && (SETEXT_H1.test(raw) || SETEXT_H2.test(raw))) {
      out.push({ id: String(i), level: SETEXT_H1.test(raw) ? 1 : 2, title: stripInlineMarkdown(paragraphLine), line: i })
      paragraphLine = null
      return
    }
    paragraphLine = BLANK.test(raw) || LIST_OR_QUOTE.test(raw) ? null : raw
  })
  return out
}

export const markdownFormat: DocumentFormat = {
  id: 'markdown',
  extensions: ['.md', '.markdown', '.mdown', '.mkd'],
  outline: markdownOutline,
}
