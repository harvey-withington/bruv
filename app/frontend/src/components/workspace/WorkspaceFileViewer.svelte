<script lang="ts">
  import { ExternalLink, FolderSearch } from 'lucide-svelte'
  import { onDestroy, onMount, untrack } from 'svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { DeviceFiles } from '../../lib/workspace/deviceFiles.svelte'
  import { DocumentSession, type ConflictChoice } from '../../lib/workspace/document.svelte'
  import { baseName, isMarkdown } from '../../lib/workspace/paths'
  import type { OpenFile } from '../../lib/workspace/workspaces.svelte'
  import Dialog from '../Dialog.svelte'
  import Markdown from '../Markdown.svelte'
  import FileConflictDialog from './FileConflictDialog.svelte'
  import FileEditorStatus from './FileEditorStatus.svelte'
  import FileEditorToolbar, { type DocumentLayout } from './FileEditorToolbar.svelte'

  // 1.0's document editor: a text file of a workspace in a large box over
  // everything, its toolbar on top and its status line under it. It saves
  // by itself a second after the typing stops; Ctrl+S saves now; closing
  // (Escape, the X, Ctrl+Enter) saves first. Edit, Split or Preview, kept
  // on the device.
  interface Props {
    vault: VaultStore
    file: OpenFile
    onclose: () => void
  }
  let { vault, file, onclose }: Props = $props()

  const LAYOUT_KEY = 'bruv-document-layout'
  const LAYOUTS: readonly DocumentLayout[] = ['edit', 'split', 'preview']

  const name = $derived(baseName(file.path))
  const markdown = $derived(isMarkdown(file.path))
  /** The file on this computer, where it has the workspace's files. */
  const here = $derived(new DeviceFiles(vault.repoId, file.projectId, vault.workspaces.projectId === file.projectId ? (vault.workspaces.workspace?.id ?? null) : null))
  const stored = localStorage.getItem(LAYOUT_KEY)
  let layout = $state<DocumentLayout>(LAYOUTS.find((option) => option === stored) ?? 'split')
  let cursor = $state({ line: 1, col: 1 })

  /** Answers the question a change on disk raised, while it is being asked. */
  let conflict = $state<((choice: ConflictChoice) => void) | null>(null)
  const session = new DocumentSession(
    untrack(() => vault.workspaces.document(file)),
    {
      resolveConflict: () => new Promise((resolve) => (conflict = resolve)),
      onReloaded: () => showToast(t('document.reloaded', { name }), 'info'),
    },
  )

  const checkDisk = () => void session.checkExternal()
  onMount(() => {
    void session.load()
    window.addEventListener('focus', checkDisk)
  })
  onDestroy(() => {
    window.removeEventListener('focus', checkDisk)
    session.dispose()
  })

  function answer(choice: ConflictChoice): void {
    const resolve = conflict
    conflict = null
    resolve?.(choice)
  }

  function setLayout(next: DocumentLayout): void {
    layout = next
    localStorage.setItem(LAYOUT_KEY, next)
  }

  /** Where the cursor is, as 1.0's status line said it: line and column from 1. */
  function track(event: Event): void {
    const area = event.currentTarget as HTMLTextAreaElement
    const before = area.value.slice(0, area.selectionStart)
    const lines = before.split('\n')
    cursor = { line: lines.length, col: (lines.at(-1)?.length ?? 0) + 1 }
  }

  /** Saves, then closes. What couldn't be saved is only thrown away if the user says so. */
  async function close(): Promise<void> {
    if (session.status === 'ready' && !(await session.flush()) && session.dirty) {
      if (!(await askConfirm({ message: t('document.discard_confirm', { name }) }))) return
    }
    onclose()
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false // a new line in the text
    void close()
  }

  function onkeydown(event: KeyboardEvent): void {
    if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 's') return
    event.preventDefault()
    void session.flush()
  }
</script>

<svelte:window {onkeydown} />

<Dialog title={name} size="picker" bare onclose={() => void close()} {onenter}>
  <div class="doc-editor">
    <FileEditorToolbar path={file.path} {layout} onlayout={setLayout} saving={session.saving} unreachable={here.why} onopenexternal={() => void here.open(file.path)} onreveal={() => void here.reveal(file.path)} onclose={() => void close()} />

    {#if session.status === 'loading'}
      <div class="state"><p class="loading">{t('common.loading')}</p></div>
    {:else if session.status === 'error'}
      <div class="state">
        <p class="error" role="alert">{t('document.open_error', { name, error: session.loadError })}</p>
        <div class="error-actions">
          <button class="way-out" disabled={!here.reachable} title={here.why} onclick={() => void here.open(file.path)}><ExternalLink size={13} /> {t('workspace.device.open_file')}</button>
          <button class="way-out" disabled={!here.reachable} title={here.why} onclick={() => void here.reveal(file.path)}><FolderSearch size={13} /> {t('workspace.device.reveal')}</button>
        </div>
      </div>
    {:else}
      <div class="body" class:split={layout === 'split'}>
        {#if layout !== 'preview'}
          <textarea class="pane editor" aria-label={t('document.text', { name })} spellcheck="true" data-autofocus value={session.text} oninput={(event) => { session.edit(event.currentTarget.value); track(event) }} onkeyup={track} onclick={track} onselect={track}></textarea>
        {/if}
        {#if layout !== 'edit'}
          <section class="pane preview" aria-label={t('document.preview')}>
            <div class="doc-preview">
              {#if markdown}<Markdown text={session.text} />{:else}<pre class="doc-plain">{session.text}</pre>{/if}
            </div>
          </section>
        {/if}
      </div>
      <FileEditorStatus {session} format={t(markdown ? 'document.format.markdown' : 'document.format.plaintext')} {cursor} onsave={() => void session.flush()} />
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
  .body {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
  }
  .body.split {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }
  .pane {
    min-width: 0;
    height: 100%;
    min-height: 0;
  }
  .pane + .pane {
    border-left: 1px solid var(--border-muted);
  }
  /* The text, as 1.0's editor set it: the app's font at a reading size, on the base. */
  .editor {
    display: block;
    width: 100%;
    margin: 0;
    padding: 1rem 1.25rem;
    background: var(--bg-base);
    border: none;
    border-radius: 0;
    color: var(--text-primary);
    caret-color: var(--text-primary);
    font-size: 0.95rem;
    line-height: 1.65;
    resize: none;
  }
  .editor:focus {
    outline: none;
  }
  .preview {
    padding: 1rem 1.5rem 3rem;
    overflow: auto;
    background: var(--bg-surface);
  }
  .doc-preview {
    max-width: 46rem;
    margin: 0 auto;
  }
  .doc-plain {
    margin: 0;
    color: var(--text-body);
    font-family: inherit;
    font-size: 0.85rem;
    white-space: pre-wrap;
    word-break: break-word;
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
