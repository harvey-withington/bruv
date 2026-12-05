import { classifyFountain } from './fountainClassify'
import { countWords } from './text'
import type { DocumentFormat, OutlineNode } from './types'

// Fountain screenplays: sections and scenes for the outline, the words a
// reader sees for the status line, and a preview that prints as a script.

/** Sections, by depth, and scene headings, each with the synopsis under it. */
export function fountainOutline(text: string): OutlineNode[] {
  const out: OutlineNode[] = []
  let sectionLevel = 0
  for (const l of classifyFountain(text).lines) {
    const last = out.at(-1)
    if (l.kind === 'section') {
      sectionLevel = l.level ?? 1
      out.push({ id: String(l.line), level: sectionLevel, title: l.text, line: l.line })
    } else if (l.kind === 'scene_heading') {
      out.push({ id: String(l.line), level: sectionLevel + 1, title: l.sceneNumber ? `${l.sceneNumber}. ${l.text}` : l.text, line: l.line })
    } else if (l.kind === 'synopsis' && last && last.description === undefined) {
      last.description = l.text
    }
  }
  return out
}

const COUNTED = new Set(['scene_heading', 'action', 'character', 'parenthetical', 'dialogue', 'lyric', 'transition', 'centered'])

/** The words a reader sees: no title page, sections, synopses, notes or boneyard. */
export function fountainWordCount(text: string): number {
  let n = 0
  for (const l of classifyFountain(text).lines) {
    if (COUNTED.has(l.kind)) n += countWords(l.text)
  }
  return n
}

export const fountainFormat: DocumentFormat = {
  id: 'fountain',
  extensions: ['.fountain', '.spmd'],
  outline: fountainOutline,
  wordCount: fountainWordCount,
  printable: true,
}
