import { openSearchPanel } from '@codemirror/search'
import { EditorView } from '@codemirror/view'
import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import type { CodeMirrorApi } from '../../lib/editor/codemirror'
import '../../lib/editor/editor.fixtures'
import EditorPane from './EditorPane.svelte'

/** The CodeMirror view in the pane: jsdom lays nothing out, so tests type through it. */
function view(): EditorView {
  const found = EditorView.findFromDOM(screen.getByRole('group', { name: 'Text of today.md' }).querySelector<HTMLElement>('.cm-editor')!)
  if (!found) throw new Error('no editor')
  return found
}

function setup(text = '# Today\n\nWalk.') {
  const onchange = vi.fn()
  const oncursor = vi.fn()
  let api: CodeMirrorApi | null = null
  const result = render(EditorPane, { text, format: 'markdown', name: 'today.md', onchange, oncursor, onready: (ready: CodeMirrorApi) => (api = ready) })
  return { ...result, onchange, oncursor, api: () => api }
}

describe('EditorPane', () => {
  it('shows the text in CodeMirror, spellchecked as prose', () => {
    setup()
    const content = document.querySelector('.cm-content')
    expect(content).toHaveTextContent('# Today')
    expect(content).toHaveAttribute('spellcheck', 'true')
  })

  it('sends every edit out, and says where the cursor is', () => {
    const { onchange, oncursor } = setup()
    view().dispatch({ changes: { from: 0, to: 7, insert: '# Tomorrow' }, selection: { anchor: 10 } })
    expect(onchange).toHaveBeenLastCalledWith('# Tomorrow\n\nWalk.')
    expect(oncursor).toHaveBeenLastCalledWith({ line: 1, col: 11 })
  })

  it('takes the text again when it was read again from disk', async () => {
    const { rerender, onchange } = setup()
    await rerender({ text: 'From disk' })
    expect(view().state.doc.toString()).toBe('From disk')
    expect(onchange).not.toHaveBeenCalled()
  })

  it('goes to a line for the outline', () => {
    const { api, oncursor } = setup()
    api()?.goToLine(3)
    expect(oncursor).toHaveBeenLastCalledWith({ line: 3, col: 1 })
  })

  it("finds in the text with 1.0's words, and Escape puts the find bar away first", async () => {
    setup()
    openSearchPanel(view())
    expect(screen.getByPlaceholderText('Find')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'replace all' })).toBeInTheDocument()
    await fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByPlaceholderText('Find')).toBeNull()
  })
})
