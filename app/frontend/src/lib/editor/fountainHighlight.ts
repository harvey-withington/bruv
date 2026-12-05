import { EditorState, RangeSetBuilder, type Extension } from '@codemirror/state'
import { Decoration, EditorView, ViewPlugin, type DecorationSet, type ViewUpdate } from '@codemirror/view'
import { classifyFountain, type FountainLineKind } from './formats/fountainClassify'

// Fountain in the editor: the classifier says what every line is, and
// this only dresses the lines. One grammar for this and the preview. A
// pass over the script is cheap enough to redo on every change.

const lineClass: Record<FountainLineKind, string | null> = {
  title_page: 'cm-fn-title-page',
  scene_heading: 'cm-fn-scene-heading',
  action: null,
  character: 'cm-fn-character',
  parenthetical: 'cm-fn-parenthetical',
  dialogue: 'cm-fn-dialogue',
  lyric: 'cm-fn-lyric',
  transition: 'cm-fn-transition',
  centered: 'cm-fn-centered',
  page_break: 'cm-fn-page-break',
  section: 'cm-fn-section',
  synopsis: 'cm-fn-synopsis',
  note: 'cm-fn-note',
  boneyard: 'cm-fn-boneyard',
  blank: null,
}

const lineDecorations = new Map(Object.entries(lineClass).map(([kind, cls]) => [kind, cls ? Decoration.line({ class: cls }) : null]))
const inlineNote = Decoration.mark({ class: 'cm-fn-note-inline' })
const INLINE_NOTE = /\[\[[\s\S]*?\]\]/g

function decorate(state: EditorState): DecorationSet {
  const builder = new RangeSetBuilder<Decoration>()
  for (const l of classifyFountain(state.doc.toString()).lines) {
    const deco = lineDecorations.get(l.kind)
    if (deco) builder.add(l.from, l.from, deco)
    if (l.kind === 'note' || l.kind === 'boneyard') continue
    for (const m of l.raw.matchAll(INLINE_NOTE)) {
      builder.add(l.from + m.index, l.from + m.index + m[0].length, inlineNote)
    }
  }
  return builder.finish()
}

const highlighter = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet
    constructor(view: EditorView) {
      this.decorations = decorate(view.state)
    }
    update(update: ViewUpdate) {
      if (update.docChanged) this.decorations = decorate(update.state)
    }
  },
  { decorations: (plugin) => plugin.decorations },
)

// The script's shape while it is typed: Courier, names and speeches set
// in the way the page will have them. Each rule names .cm-line too, so its
// indent wins over the editor's own line padding (theme.ts).
const theme = EditorView.theme({
  '.cm-content': { fontFamily: '"Courier Prime", "Courier New", Courier, monospace', fontSize: '0.95rem' },
  '.cm-line.cm-fn-title-page': { color: 'var(--text-secondary)' },
  '.cm-line.cm-fn-scene-heading': { fontWeight: '700', textTransform: 'uppercase', paddingTop: '0.8em' },
  '.cm-line.cm-fn-character': { paddingLeft: '13em', textTransform: 'uppercase' },
  '.cm-line.cm-fn-parenthetical': { paddingLeft: '9.5em', color: 'var(--text-secondary)' },
  '.cm-line.cm-fn-dialogue': { paddingLeft: '6em', paddingRight: '6em' },
  '.cm-line.cm-fn-lyric': { paddingLeft: '6em', fontStyle: 'italic' },
  '.cm-line.cm-fn-transition': { textAlign: 'right', textTransform: 'uppercase' },
  '.cm-line.cm-fn-centered': { textAlign: 'center' },
  '.cm-line.cm-fn-page-break': { color: 'var(--text-faint)', letterSpacing: '0.2em' },
  '.cm-line.cm-fn-section': { color: 'var(--accent-light)', fontWeight: '700' },
  '.cm-line.cm-fn-synopsis': { color: 'var(--text-muted)', fontStyle: 'italic' },
  '.cm-line.cm-fn-note, .cm-fn-note-inline': { color: 'var(--text-muted)', fontStyle: 'italic' },
  '.cm-line.cm-fn-boneyard': { color: 'var(--text-faint)' },
})

export const fountainExtensions: Extension = [highlighter, theme, EditorState.languageData.of(() => [{ closeBrackets: { brackets: ['(', '['] } }])]
