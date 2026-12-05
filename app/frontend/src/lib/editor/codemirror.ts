import { closeBrackets, closeBracketsKeymap } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { bracketMatching, indentOnInput } from '@codemirror/language'
import { closeSearchPanel, highlightSelectionMatches, search, searchKeymap, searchPanelOpen } from '@codemirror/search'
import { Compartment, EditorState, type Extension } from '@codemirror/state'
import { crosshairCursor, drawSelection, dropCursor, EditorView, highlightActiveLine, keymap, rectangularSelection } from '@codemirror/view'
import type { ActionReturn } from 'svelte/action'
import { pushLayer, type LayerHandle } from '../layers'
import { bruvEditorTheme } from './theme'

export interface CursorPosition {
  /** From 1. */
  line: number
  /** From 1. */
  col: number
}

/** What the host gets once the editor exists: moving about it without holding it. */
export interface CodeMirrorApi {
  goToLine(line: number): void
  focus(): void
}

export interface CodeMirrorOptions {
  /** The text. A value the editor did not send out itself (read again from disk) replaces what it shows. */
  doc: string
  /** The format's language and behaviour (languages.ts). */
  language: Extension
  /** CodeMirror's own words, localized (phrases.ts). */
  phrases: Record<string, string>
  onChange: (doc: string) => void
  onCursor?: (pos: CursorPosition) => void
  /** Ctrl/Cmd+S. */
  onSave?: () => void
  /** Ctrl/Cmd+Enter: save and close. CodeMirror would otherwise take it for a blank line. */
  onCommit?: () => void
  onReady?: (api: CodeMirrorApi) => void
}

/**
 * 1.0's CodeMirror 6 editor in `node`, as an action:
 *
 *   <div use:codemirror={{ doc, language, phrases, onChange }}></div>
 *
 * The host owns the text: every edit goes out through onChange, and a doc
 * that differs from the last one sent out is put in, the cursor kept
 * where it can be. Comparing with the last string sent, not the editor's,
 * keeps a keystroke's update cheap.
 *
 * While the find panel is open it is the top keyboard layer, so Escape
 * closes the panel and not the dialog around the editor.
 */
export function codemirror(node: HTMLElement, options: CodeMirrorOptions): ActionReturn<CodeMirrorOptions> {
  let opts = options
  let lastEmitted = opts.doc
  let findLayer: LayerHandle | null = null
  /** Putting in a text from outside: not an edit to send back. */
  let replacing = false
  const language = new Compartment()

  const view: EditorView = new EditorView({
    parent: node,
    state: EditorState.create({
      doc: opts.doc,
      extensions: [
        EditorState.phrases.of(opts.phrases),
        history(),
        drawSelection(),
        dropCursor(),
        rectangularSelection(),
        crosshairCursor(),
        highlightActiveLine(),
        highlightSelectionMatches(),
        bracketMatching(),
        closeBrackets(),
        indentOnInput(),
        search({ top: true }),
        EditorView.lineWrapping,
        bruvEditorTheme,
        keymap.of([
          { key: 'Mod-s', run: () => (opts.onSave?.(), true) },
          { key: 'Mod-Enter', run: () => (opts.onCommit?.(), true) },
          ...closeBracketsKeymap,
          ...searchKeymap,
          ...historyKeymap,
          ...defaultKeymap,
          indentWithTab,
        ]),
        language.of(opts.language),
        EditorView.updateListener.of((update) => {
          if (update.docChanged && !replacing) {
            lastEmitted = update.state.doc.toString()
            opts.onChange(lastEmitted)
          }
          if (update.selectionSet || update.docChanged) {
            const head = update.state.selection.main.head
            const line = update.state.doc.lineAt(head)
            opts.onCursor?.({ line: line.number, col: head - line.from + 1 })
          }
          followFindPanel(searchPanelOpen(update.state))
        }),
      ],
    }),
  })

  function followFindPanel(open: boolean): void {
    if (open && !findLayer) {
      findLayer = pushLayer({
        onEscape: () => {
          closeSearchPanel(view)
          view.focus()
        },
      })
    } else if (!open && findLayer) {
      findLayer.remove()
      findLayer = null
    }
  }

  const api: CodeMirrorApi = {
    goToLine(line) {
      const n = Math.max(1, Math.min(line, view.state.doc.lines))
      const pos = view.state.doc.line(n).from
      view.dispatch({ selection: { anchor: pos }, effects: EditorView.scrollIntoView(pos, { y: 'start', yMargin: 24 }) })
      view.focus()
    },
    focus() {
      view.focus()
    },
  }
  opts.onReady?.(api)
  view.focus()

  return {
    update(next) {
      const previousLanguage = opts.language
      opts = next
      if (next.language !== previousLanguage) view.dispatch({ effects: language.reconfigure(next.language) })
      if (next.doc !== lastEmitted) {
        lastEmitted = next.doc
        const head = Math.min(view.state.selection.main.head, next.doc.length)
        replacing = true
        try {
          view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: next.doc }, selection: { anchor: head } })
        } finally {
          replacing = false
        }
      }
    },
    destroy() {
      followFindPanel(false)
      view.destroy()
    },
  }
}
