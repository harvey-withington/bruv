<script lang="ts">
  import { codemirror, type CodeMirrorApi, type CursorPosition } from '../../lib/editor/codemirror'
  import type { DocumentFormatId } from '../../lib/editor/formats'
  import { languageExtensions } from '../../lib/editor/languages'
  import { editorPhrases } from '../../lib/editor/phrases'
  import { t } from '../../lib/i18n'

  // 1.0's CodeMirror editor. It holds no document of its own: the text
  // comes in as a prop and goes out through onchange; another format
  // changes the language in place.
  interface Props {
    text: string
    format: DocumentFormatId
    /** The document's name, for assistive tech. */
    name: string
    onchange: (text: string) => void
    oncursor?: (pos: CursorPosition) => void
    /** Ctrl/Cmd+S. */
    onsave?: () => void
    /** Ctrl/Cmd+Enter: save and close. */
    oncommit?: () => void
    onready?: (api: CodeMirrorApi) => void
  }
  let { text, format, name, onchange, oncursor, onsave, oncommit, onready }: Props = $props()

  const language = $derived(languageExtensions(format))
  const phrases = editorPhrases()
</script>

<div class="editor-pane" role="group" aria-label={t('document.text', { name })} use:codemirror={{ doc: text, language, phrases, onChange: onchange, onCursor: oncursor, onSave: onsave, onCommit: oncommit, onReady: onready }}></div>

<style>
  .editor-pane {
    height: 100%;
    min-width: 0;
    min-height: 0;
  }
  .editor-pane :global(.cm-editor) {
    height: 100%;
  }
</style>
