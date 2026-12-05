// For tests of the document editor. jsdom lays nothing out, so a test
// can't type into CodeMirror as a user would; it finds the editor's view
// and changes the text through it, as typing does.
import { EditorView } from '@codemirror/view'
import { screen, waitFor } from '@testing-library/svelte'

// CodeMirror measures text through ranges, which jsdom has no layout for:
// every range is an empty box at the top left.
const nowhere = (): DOMRect => new DOMRect(0, 0, 0, 0)
Range.prototype.getBoundingClientRect ??= nowhere
Range.prototype.getClientRects ??= () => ({ length: 0, item: () => null, [Symbol.iterator]: [][Symbol.iterator] }) as unknown as DOMRectList

/** The editor of the document called name, once it is open. */
export async function editorView(name: string): Promise<EditorView> {
  return waitFor(() => {
    const host = screen.getByRole('group', { name: `Text of ${name}` }).querySelector<HTMLElement>('.cm-editor')
    const view = host && EditorView.findFromDOM(host)
    if (!view) throw new Error(`${name} is not open`)
    return view
  })
}

/** Puts text in place of the whole document, as typing it would. */
export function typeText(view: EditorView, text: string): void {
  view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text }, selection: { anchor: text.length }, userEvent: 'input.type' })
}
