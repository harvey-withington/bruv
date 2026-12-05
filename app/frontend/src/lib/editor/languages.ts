import { markdown, markdownLanguage } from '@codemirror/lang-markdown'
import { EditorState, type Extension } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { fountainExtensions } from './fountainHighlight'
import type { DocumentFormatId } from './formats'

// CodeMirror's half of each format: how it highlights and behaves. Kept
// apart from lib/editor/formats so those stay plain functions.

const prose: Extension = [
  // Writers want the spellcheck on prose.
  EditorView.contentAttributes.of({ spellcheck: 'true', autocorrect: 'off', autocapitalize: 'off' }),
  // Quotes are never paired: an apostrophe mid-sentence must not bring a closing one.
  EditorState.languageData.of(() => [{ closeBrackets: { brackets: ['(', '[', '{'] } }]),
]

// GFM (tables, task lists, strikethrough), the Markdown the preview renders.
const markdownExtensions: Extension = [markdown({ base: markdownLanguage, addKeymap: true }), markdownLanguage.data.of({ closeBrackets: { brackets: ['(', '[', '{', '`'] } }), prose]

const fountainBundle: Extension = [fountainExtensions, prose]

/** The same value for a format every time: the editor reconfigures only when it changes. */
export function languageExtensions(format: DocumentFormatId): Extension {
  switch (format) {
    case 'markdown':
      return markdownExtensions
    case 'fountain':
      return fountainBundle
    default:
      return prose
  }
}
