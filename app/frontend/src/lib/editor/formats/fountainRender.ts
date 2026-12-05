import { escapeHtml } from '../../html'
import { classifyFountain, type FountainDocument, type FountainLine } from './fountainClassify'

// A screenplay as HTML, from the classifier's lines. The page (Courier,
// indents, dual dialogue side by side, page breaks) is all CSS, in
// fountain.css, so the same markup prints as it shows. As 1.0's.

/** Emphasis in a line: ***bold italic***, **bold**, *italic*, _underline_; notes muted; boneyard gone. */
export function renderFountainInline(text: string): string {
  return escapeHtml(text)
    // Boneyard inside a line goes; a note stays on screen, muted, and is left out of print.
    .replace(/\/\*[\s\S]*?\*\//g, '')
    .replace(/\[\[([\s\S]*?)\]\]/g, '<span class="fn-note">$1</span>')
    // Escaped markers first, so they never pair.
    .replace(/\\\*/g, '&#42;')
    .replace(/\\_/g, '&#95;')
    .replace(/\*\*\*(.+?)\*\*\*/g, '<strong><em>$1</em></strong>')
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*(.+?)\*/g, '<em>$1</em>')
    .replace(/_(.+?)_/g, '<u>$1</u>')
}

const TITLE_CENTER = new Set(['title', 'credit', 'author', 'authors', 'source'])

function renderTitlePage(doc: FountainDocument): string {
  if (doc.titlePage.length === 0) return ''
  const centered: string[] = []
  const corner: string[] = []
  for (const entry of doc.titlePage) {
    const key = entry.key.toLowerCase()
    const value = entry.value.split('\n').map(renderFountainInline).join('<br>')
    const html = `<p class="fn-tp fn-tp-${key.replace(/[^a-z]+/g, '-')}">${value}</p>`
    if (TITLE_CENTER.has(key)) centered.push(html)
    else corner.push(html)
  }
  return `<section class="fn-title-page"><div class="fn-tp-center">${centered.join('')}</div><div class="fn-tp-corner">${corner.join('')}</div></section>`
}

interface DialogueBlock {
  kind: 'dialogue'
  character: string
  dual: boolean
  parts: { kind: 'parenthetical' | 'dialogue' | 'lyric'; text: string }[]
}
interface SimpleBlock {
  kind: 'action' | 'scene_heading' | 'transition' | 'centered' | 'page_break' | 'section' | 'synopsis' | 'note' | 'lyric'
  lines: FountainLine[]
}
type Block = DialogueBlock | SimpleBlock

/** The lines grouped into what renders together: a run of action, one speech… */
function blocks(doc: FountainDocument): Block[] {
  const out: Block[] = []
  let current: Block | null = null
  const start = (block: Block): void => {
    out.push(block)
    current = block
  }
  for (const l of doc.lines) {
    const open = current as Block | null
    switch (l.kind) {
      case 'title_page':
      case 'boneyard':
        break
      case 'blank':
        current = null
        break
      case 'character':
        start({ kind: 'dialogue', character: l.text, dual: l.dual === true, parts: [] })
        break
      case 'parenthetical':
      case 'dialogue':
      case 'lyric':
        if (open?.kind === 'dialogue') open.parts.push({ kind: l.kind, text: l.text })
        else start({ kind: l.kind === 'lyric' ? 'lyric' : 'action', lines: [l] })
        break
      case 'action':
      case 'note':
        if (open?.kind === l.kind) open.lines.push(l)
        else start({ kind: l.kind, lines: [l] })
        break
      default:
        out.push({ kind: l.kind, lines: [l] })
        current = null
    }
  }
  return out
}

function renderDialogue(block: DialogueBlock): string {
  const parts = block.parts
    .map((part) => {
      if (part.kind === 'parenthetical') return `<p class="fn-parenthetical">${renderFountainInline(part.text)}</p>`
      if (part.kind === 'lyric') return `<p class="fn-dialogue fn-lyric">${renderFountainInline(part.text)}</p>`
      return `<p class="fn-dialogue">${part.text === '' ? '&nbsp;' : renderFountainInline(part.text)}</p>`
    })
    .join('')
  return `<div class="fn-dialogue-block"><p class="fn-character">${renderFountainInline(block.character)}</p>${parts}</div>`
}

function renderBlock(block: SimpleBlock): string {
  const [first] = block.lines
  const text = renderFountainInline(first?.text ?? '')
  switch (block.kind) {
    case 'action':
      return `<p class="fn-action">${block.lines.map((l) => renderFountainInline(l.forced ? l.raw.replace(/^\s*!/, '') : l.raw.trimEnd())).join('<br>')}</p>`
    case 'scene_heading': {
      const num = first?.sceneNumber ? `<span class="fn-scene-number">${escapeHtml(first.sceneNumber)}</span>` : ''
      return `<p class="fn-scene-heading">${text}${num}</p>`
    }
    case 'transition':
    case 'centered':
    case 'synopsis':
      return `<p class="fn-${block.kind}">${text}</p>`
    case 'lyric':
      return `<p class="fn-lyric">${block.lines.map((l) => renderFountainInline(l.text)).join('<br>')}</p>`
    case 'page_break':
      return '<hr class="fn-page-break">'
    case 'section':
      return `<p class="fn-section fn-section-${Math.min(first?.level ?? 1, 6)}">${text}</p>`
    case 'note':
      return `<p class="fn-note-block">${block.lines.map((l) => renderFountainInline(l.text.replace(/^\[\[|\]\]$/g, ''))).join('<br>')}</p>`
  }
}

/** The screenplay's HTML: its title page, then the script. Every bit of the text is escaped. */
export function renderFountain(text: string): string {
  const doc = classifyFountain(text)
  const body: string[] = []
  const list = blocks(doc)
  for (let i = 0; i < list.length; i++) {
    const block = list[i]!
    if (block.kind !== 'dialogue') {
      body.push(renderBlock(block))
      continue
    }
    // Dual dialogue: the speech marked ^ shares the page with the one before it.
    const next = list[i + 1]
    if (next?.kind === 'dialogue' && next.dual) {
      body.push(`<div class="fn-dual">${renderDialogue(block)}${renderDialogue(next)}</div>`)
      i++
    } else {
      body.push(renderDialogue(block))
    }
  }
  return `${renderTitlePage(doc)}<section class="fn-script">${body.join('')}</section>`
}
