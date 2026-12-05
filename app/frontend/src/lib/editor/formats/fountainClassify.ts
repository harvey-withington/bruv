import { splitLines } from './text'

// Fountain (fountain.io): what each line of a screenplay is. The one
// grammar both the editor's highlighting and the preview read, as in 1.0.
// Fountain depends on the lines around a line (a character's name is an
// upper-case line with a blank line before it and text after it), so this
// is one pass over the whole script with a little state.

export type FountainLineKind =
  | 'title_page'
  | 'scene_heading'
  | 'action'
  | 'character'
  | 'parenthetical'
  | 'dialogue'
  | 'lyric'
  | 'transition'
  | 'centered'
  | 'page_break'
  | 'section'
  | 'synopsis'
  | 'note'
  | 'boneyard'
  | 'blank'

export interface FountainLine {
  /** From 1. */
  line: number
  kind: FountainLineKind
  /** The line as written. */
  raw: string
  /** The element's text: forcing character and markers gone, trimmed. */
  text: string
  /** Where the line starts in the text. */
  from: number
  /** A character who speaks at the same time as the one before (`^`). */
  dual?: boolean
  /** A section's depth: how many `#`. */
  level?: number
  /** A scene's number, written between hashes at the end of its heading (`#1A#`). */
  sceneNumber?: string
  /** Forced with a leading `.`, `!`, `@` or `>`. */
  forced?: boolean
}

export interface TitlePageEntry {
  key: string
  /** A value over several lines keeps its line breaks. */
  value: string
}

export interface FountainDocument {
  titlePage: TitlePageEntry[]
  lines: FountainLine[]
}

const SCENE_HEADING = /^(?:INT|EXT|EST|INT\.?\/EXT|I\/E)[. ]/i
const SCENE_NUMBER = /\s*#([A-Za-z0-9.\-]+)#\s*$/
const TITLE_KEY = /^([A-Za-z][A-Za-z ]*?):[ \t]*(.*)$/
// A script has a title page only when it opens with one of the keys the
// spec names: "Note: he enters" at the top is action.
const TITLE_START = /^(?:title|credit|authors?|source|notes?|draft date|date|contact|copyright|revision)\s*:/i
const CHARACTER_EXTENSION = /\([^)]*\)/g
const DUAL = /\^\s*$/
const HAS_LETTER = /\p{L}/u

function isBlank(s: string): boolean {
  return s.trim() === ''
}

/** Upper case with a letter in it, leaving out extensions such as (V.O.). */
function isCue(s: string): boolean {
  const bare = s.replace(CHARACTER_EXTENSION, '').replace(DUAL, '').trim()
  return bare !== '' && HAS_LETTER.test(bare) && bare === bare.toUpperCase()
}

interface OpenComment {
  kind: 'note' | 'boneyard'
  close: string
  startLine: number
  whole: boolean
}

/** The lines wholly inside a boneyard (/* … *\/) or a note ([[ … ]]). A note sharing a line with other text leaves the line's kind alone. */
function commentLines(lines: string[]): Map<number, 'note' | 'boneyard'> {
  const out = new Map<number, 'note' | 'boneyard'>()
  let open: OpenComment | null = null
  lines.forEach((s, i) => {
    let pos = 0
    while (pos <= s.length) {
      if (open) {
        const end = s.indexOf(open.close, pos)
        if (end === -1) {
          if (open.whole || i > open.startLine) out.set(i, open.kind)
          break
        }
        const rest = s.slice(end + open.close.length)
        if (isBlank(rest) && (i > open.startLine || open.whole)) out.set(i, open.kind)
        pos = end + open.close.length
        open = null
        continue
      }
      const b = s.indexOf('/*', pos)
      const n = s.indexOf('[[', pos)
      const next = b === -1 ? n : n === -1 ? b : Math.min(b, n)
      if (next === -1) break
      const kind = next === b ? 'boneyard' : 'note'
      open = { kind, close: kind === 'boneyard' ? '*/' : ']]', startLine: i, whole: isBlank(s.slice(0, next)) }
      pos = next + 2
    }
  })
  return out
}

/** The bare character name: extension and dual mark gone, upper case. */
export function characterName(cue: string): string {
  return cue.replace(CHARACTER_EXTENSION, '').replace(DUAL, '').trim().toUpperCase()
}

export function classifyFountain(text: string): FountainDocument {
  const rawLines = splitLines(text)
  const comments = commentLines(rawLines)
  const offsets: number[] = []
  let off = 0
  for (const l of rawLines) {
    offsets.push(off)
    off += l.length + 1
  }
  const result: FountainLine[] = []
  const titlePage: TitlePageEntry[] = []
  const rawAt = (i: number): string => rawLines[i] ?? ''

  const make = (i: number, kind: FountainLineKind, value: string, extra: Partial<FountainLine> = {}): FountainLine => ({
    line: i + 1,
    kind,
    raw: rawAt(i),
    text: value,
    from: offsets[i] ?? 0,
    ...extra,
  })

  // A line holding only a note counts as blank between elements, so a note
  // between two of them never glues them into one speech.
  const effectivelyBlank = (i: number): boolean => i < 0 || i >= rawLines.length || comments.has(i) || isBlank(rawAt(i))

  let i = 0
  // The title page: key: value pairs from the top to the first blank line.
  if (TITLE_START.test(rawAt(0))) {
    let current: TitlePageEntry | null = null
    for (; i < rawLines.length && !isBlank(rawAt(i)); i++) {
      const raw = rawAt(i)
      const m = TITLE_KEY.exec(raw)
      if (m && !/^\s/.test(raw)) {
        current = { key: (m[1] ?? '').trim(), value: (m[2] ?? '').trim() }
        titlePage.push(current)
      } else if (current) {
        current.value = current.value ? `${current.value}\n${raw.trim()}` : raw.trim()
      }
      result.push(make(i, 'title_page', raw.trim()))
    }
  }

  let inDialogue = false
  for (; i < rawLines.length; i++) {
    const raw = rawAt(i)
    const comment = comments.get(i)
    if (comment) {
      result.push(make(i, comment, raw.trim()))
      inDialogue = false
      continue
    }
    if (isBlank(raw)) {
      // Two spaces on an empty line keep a speech going.
      if (inDialogue && raw.length >= 2) {
        result.push(make(i, 'dialogue', ''))
      } else {
        result.push(make(i, 'blank', ''))
        inDialogue = false
      }
      continue
    }
    const s = raw.trim()
    const dual = DUAL.test(s) ? { dual: true } : {}

    if (/^={3,}\s*$/.test(s)) {
      result.push(make(i, 'page_break', ''))
      inDialogue = false
    } else if (s.startsWith('#')) {
      const level = (/^#+/.exec(s)?.[0] ?? '#').length
      result.push(make(i, 'section', s.slice(level).trim(), { level }))
      inDialogue = false
    } else if (s.startsWith('=')) {
      result.push(make(i, 'synopsis', s.slice(1).trim()))
      inDialogue = false
    } else if (s.startsWith('!')) {
      result.push(make(i, 'action', s.slice(1), { forced: true }))
      inDialogue = false
    } else if (s.startsWith('@')) {
      result.push(make(i, 'character', s.slice(1).replace(DUAL, '').trim(), { forced: true, ...dual }))
      inDialogue = true
    } else if (s.startsWith('~')) {
      result.push(make(i, 'lyric', s.slice(1).trim()))
    } else if (s.startsWith('.') && !s.startsWith('..')) {
      const num = SCENE_NUMBER.exec(s)?.[1]
      result.push(make(i, 'scene_heading', s.slice(1).replace(SCENE_NUMBER, '').trim(), { forced: true, ...(num ? { sceneNumber: num } : {}) }))
      inDialogue = false
    } else if (s.startsWith('>') && s.endsWith('<')) {
      result.push(make(i, 'centered', s.slice(1, -1).trim()))
      inDialogue = false
    } else if (s.startsWith('>')) {
      result.push(make(i, 'transition', s.slice(1).trim(), { forced: true }))
      inDialogue = false
    } else if (inDialogue) {
      result.push(make(i, s.startsWith('(') && s.endsWith(')') ? 'parenthetical' : 'dialogue', s))
    } else {
      result.push(classifyPlain(i, s, effectivelyBlank(i - 1), effectivelyBlank(i + 1)))
      inDialogue = result.at(-1)?.kind === 'character'
    }
  }

  /** A line with no forcing character: a scene heading, a transition, a character, or action. */
  function classifyPlain(at: number, s: string, blankBefore: boolean, blankAfter: boolean): FountainLine {
    // The spec wants a blank line after a scene heading too, but an INT./EXT.
    // line is a heading far more often than a character called "INT. HOUSE",
    // and asking for the blank makes the line flicker while it is typed.
    if (blankBefore && SCENE_HEADING.test(s)) {
      const num = SCENE_NUMBER.exec(s)?.[1]
      return make(at, 'scene_heading', s.replace(SCENE_NUMBER, '').trim(), num ? { sceneNumber: num } : {})
    }
    if (blankBefore && blankAfter && isCue(s) && /TO:$/.test(s)) return make(at, 'transition', s)
    if (blankBefore && !blankAfter && isCue(s)) return make(at, 'character', s.replace(DUAL, '').trim(), DUAL.test(s) ? { dual: true } : {})
    return make(at, 'action', s)
  }

  return { titlePage, lines: result }
}
