<script lang="ts">
  import { ExternalLink, FolderSearch } from 'lucide-svelte'
  import { onMount } from 'svelte'
  import type { CodeMirrorApi, CursorPosition } from '../../lib/editor/codemirror'
  import { documentLayout, outlineShown, setDocumentLayout, setOutlineShown, type DocumentLayout } from '../../lib/editor/documentPrefs'
  import { documentFormatForPath, documentName, documentWords, type OutlineNode } from '../../lib/editor/formats'
  import { saveAsName } from '../../lib/editor/saveAs'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import { DocumentSession, type ConflictChoice, type DocumentSource, type SavedAs } from '../../lib/workspace/document.svelte'
  import Dialog from '../Dialog.svelte'
  import FileConflictDialog from '../workspace/FileConflictDialog.svelte'
  import FileEditorStatus from '../workspace/FileEditorStatus.svelte'
  import FileEditorToolbar from '../workspace/FileEditorToolbar.svelte'
  import DocumentOutline from './DocumentOutline.svelte'
  import EditorPane from './EditorPane.svelte'
  import PreviewPane from './PreviewPane.svelte'
  import SaveAsBar from './SaveAsBar.svelte'

  // 1.0's document editor, in a large box over everything: one document
  // from any DocumentSource (a workspace file, a card's text attachment),
  // in CodeMirror, with the format's outline and preview beside it. Edit,
  // Split or Preview is remembered for each format. It saves by itself a
  // second after the typing stops; Ctrl+S saves now; closing (Escape, the
  // X, Ctrl+Enter) saves first, and what couldn't be saved is only thrown
  // away if the user says so.
  interface Props {
    source: DocumentSource
    /** As the user knows it: the path in the workspace, or the attachment's name. */
    path: string
    onclose: () => void
    /** Save as made a copy (where the source can): show the copy, as 1.0 did. */
    onsavedas?: (saved: SavedAs) => void
    /** Why this computer can't open the file; empty when it can. */
    unreachable?: string
    /** The ways out to this computer, where the document is a file it can have. */
    onopenexternal?: () => void
    onreveal?: () => void
  }
  let { source, path, onclose, onsavedas, unreachable = '', onopenexternal, onreveal }: Props = $props()

  const name = $derived(documentName(path))
  const format = $derived(documentFormatForPath(path))

  /** Answers the question a change on disk raised, while it is being asked. */
  let conflict = $state<((choice: ConflictChoice) => void) | null>(null)
  // One session per source: Save as moves the editor onto the copy.
  const session = $derived(
    new DocumentSession(source, {
      resolveConflict: () => new Promise((resolve) => (conflict = resolve)),
      onReloaded: () => showToast(t('document.reloaded', { name }), 'info'),
    }),
  )
  $effect(() => {
    const current = session
    const docName = name
    void current.load()
    // Gone without being closed (the card closed under it): save the draft
    // rather than drop it, and say so when that wasn't possible.
    return () => {
      void current.close().then((saved) => {
        if (!saved) showToast(t('document.unsaved_lost', { name: docName }), 'error')
      })
    }
  })

  let layout = $state<DocumentLayout>('split')
  let outline = $state(true)
  let cursor = $state<CursorPosition>({ line: 1, col: 1 })
  let editor: CodeMirrorApi | null = null
  let closing = false
  let savingAs = $state<'closed' | 'open' | 'busy'>('closed')

  onMount(() => {
    layout = documentLayout(format.id)
    outline = outlineShown()
  })

  // The outline and the word count follow the typing a beat behind: both read the whole text.
  let analysis = $state<{ outline: OutlineNode[]; words: number }>({ outline: [], words: 0 })
  $effect(() => {
    const text = session.text
    const current = format
    const timer = setTimeout(() => (analysis = { outline: current.outline?.(text) ?? [], words: documentWords(current, text) }), 250)
    return () => clearTimeout(timer)
  })

  async function remember(write: () => Promise<void>): Promise<void> {
    try {
      await write()
    } catch (error) {
      showToast(t('document.layout_error', { error: errorMessage(error) }), 'error')
    }
  }

  function changeLayout(next: DocumentLayout): void {
    layout = next
    void remember(() => setDocumentLayout(format.id, next))
  }

  function toggleOutline(): void {
    outline = !outline
    void remember(() => setOutlineShown(outline))
  }

  /**
   * Prints the preview, as 1.0 did: it has to be showing, so Edit turns to
   * Split while printing, and app.css (body.printing-document) leaves
   * everything else out and lets the pages flow.
   */
  async function print(): Promise<void> {
    const previous = layout
    if (layout === 'edit') layout = 'split'
    await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()))
    document.body.classList.add('printing-document')
    const done = () => {
      document.body.classList.remove('printing-document')
      layout = previous
      window.removeEventListener('afterprint', done)
    }
    window.addEventListener('afterprint', done)
    window.print()
    // afterprint isn't promised everywhere: never leave the class behind.
    setTimeout(done, 60_000)
  }

  async function saveAs(typed: string): Promise<void> {
    savingAs = 'busy'
    try {
      const saved = await session.saveAs(saveAsName(typed, name))
      savingAs = 'closed'
      onsavedas?.(saved)
    } catch (error) {
      savingAs = 'open'
      showToast(t('document.save_as_error', { error: errorMessage(error) }), 'error')
    }
  }

  /** Saves, then closes. What couldn't be saved is only thrown away if the user says so. */
  async function close(): Promise<void> {
    if (closing) return
    closing = true
    try {
      if (session.status === 'ready' && !(await session.flush()) && session.dirty) {
        if (!(await askConfirm({ message: t('document.discard_confirm', { name }) }))) return
      }
      session.dispose()
      onclose()
    } finally {
      closing = false
    }
  }

  function answer(choice: ConflictChoice): void {
    const resolve = conflict
    conflict = null
    resolve?.(choice)
  }

  const checkDisk = () => void session.checkExternal()

  function onkeydown(event: KeyboardEvent): void {
    // The editor saves on its own Ctrl+S; this is for the rest of the box.
    if (event.defaultPrevented || !(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 's') return
    event.preventDefault()
    void session.flush()
  }

  const showEditor = $derived(layout !== 'preview')
  const showPreview = $derived(layout !== 'edit')
  const showOutline = $derived(outline && format.outline !== undefined)
</script>

<!-- Another program may have the file open: look at the disk whenever the window gets the focus back. -->
<svelte:window {onkeydown} onfocus={checkDisk} />

<Dialog title={name} size="picker" bare onclose={() => void close()} onenter={(event) => (event.ctrlKey || event.metaKey ? void close() : false)}>
  <div class="doc-editor">
    <FileEditorToolbar {path} {layout} onlayout={changeLayout} saving={session.saving} outline={format.outline ? outline : undefined} ontoggleoutline={toggleOutline} onprint={format.printable ? () => void print() : undefined} onsaveas={session.canSaveAs && onsavedas && session.status === 'ready' ? () => (savingAs = 'open') : undefined} {unreachable} {onopenexternal} {onreveal} onclose={() => void close()} />
    {#if savingAs !== 'closed'}
      <SaveAsBar original={name} busy={savingAs === 'busy'} onsave={(typed) => void saveAs(typed)} oncancel={() => (savingAs = 'closed')} />
    {/if}

    {#if session.status === 'loading'}
      <div class="state"><p class="loading">{t('common.loading')}</p></div>
    {:else if session.status === 'error'}
      <div class="state">
        <p class="error" role="alert">{t('document.open_error', { name, error: session.loadError })}</p>
        <div class="error-actions">
          {#if onopenexternal}<button class="way-out" disabled={unreachable !== ''} title={unreachable || undefined} onclick={onopenexternal}><ExternalLink size={13} /> {t('workspace.device.open_file')}</button>{/if}
          {#if onreveal}<button class="way-out" disabled={unreachable !== ''} title={unreachable || undefined} onclick={onreveal}><FolderSearch size={13} /> {t('workspace.device.reveal')}</button>{/if}
        </div>
      </div>
    {:else}
      <div class="doc-body" class:with-outline={showOutline} class:split={showEditor && showPreview}>
        {#if showOutline}
          <DocumentOutline nodes={analysis.outline} cursorLine={cursor.line} onselect={(line) => editor?.goToLine(line)} />
        {/if}
        <!-- The editor stays (hidden) in Preview, so its undo history and cursor survive a change of layout. -->
        <div class="doc-pane" hidden={!showEditor}>
          <EditorPane text={session.text} format={format.id} {name} onchange={(text) => session.edit(text)} oncursor={(pos) => (cursor = pos)} onsave={() => void session.flush()} oncommit={() => void close()} onready={(api) => (editor = api)} />
        </div>
        {#if showPreview}
          <!-- preview-host: the one pane that stays when printing (app.css). -->
          <div class="doc-pane preview-host">
            <PreviewPane text={session.text} format={format.id} />
          </div>
        {/if}
      </div>
      <FileEditorStatus {session} format={t(`document.format.${format.id}`)} words={analysis.words} {cursor} onsave={() => void session.flush()} />
    {/if}
  </div>
</Dialog>

{#if conflict}
  <FileConflictDialog {name} onanswer={answer} />
{/if}

<style>
  .doc-editor {
    display: flex;
    flex-direction: column;
    width: min(1280px, 94vw);
    height: min(88vh, 1000px);
    overflow: hidden;
    background: var(--bg-elevated);
    border-radius: inherit;
  }
  .doc-body {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
  }
  .doc-body.split {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }
  .doc-body.with-outline {
    grid-template-columns: 13rem minmax(0, 1fr);
  }
  .doc-body.with-outline.split {
    grid-template-columns: 13rem minmax(0, 1fr) minmax(0, 1fr);
  }
  .doc-pane {
    min-width: 0;
    height: 100%;
    min-height: 0;
  }
  .doc-pane[hidden] {
    display: none;
  }
  .doc-pane + .doc-pane {
    border-left: 1px solid var(--border-muted);
  }
  .state {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
  }
  .state p {
    margin: 0;
    font-size: 0.85rem;
  }
  .error {
    color: var(--danger);
  }
  .loading {
    color: var(--text-faint);
  }
  .error-actions {
    display: flex;
    gap: 0.5rem;
  }
  .way-out {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.75rem;
    background: none;
    border: 1px solid transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.78rem;
    cursor: pointer;
  }
  .way-out:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .way-out:disabled {
    opacity: 0.6;
    cursor: default;
  }
</style>
