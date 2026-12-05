<script lang="ts">
  import { Columns2, ExternalLink, Eye, FolderSearch, Pencil } from 'lucide-svelte'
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

  // A text file of a workspace, open to edit. It saves by itself a second
  // after the typing stops; Ctrl+S saves now; closing (Escape, the X,
  // Ctrl+Enter) saves first. A Markdown file has a preview beside it.
  interface Props {
    vault: VaultStore
    file: OpenFile
    onclose: () => void
  }
  let { vault, file, onclose }: Props = $props()

  type Layout = 'edit' | 'split' | 'preview'
  const LAYOUTS = [
    { id: 'edit', icon: Pencil },
    { id: 'split', icon: Columns2 },
    { id: 'preview', icon: Eye },
  ] as const
  const LAYOUT_KEY = 'bruv-document-layout'

  const name = $derived(baseName(file.path))
  const markdown = $derived(isMarkdown(file.path))
  /** The file on this computer, where it has the workspace's files. */
  const here = $derived(new DeviceFiles(vault.repoId, file.projectId, vault.workspaces.projectId === file.projectId ? (vault.workspaces.workspace?.id ?? null) : null))
  /** What a button for this computer says when hovered: what it does, or why it can't. */
  const onComputer = (key: string): string => here.why || t(key)
  let chosen = $state<Layout>(LAYOUTS.find((option) => option.id === localStorage.getItem(LAYOUT_KEY))?.id ?? 'split')
  const layout = $derived(markdown ? chosen : 'edit')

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

  function setLayout(next: Layout): void {
    chosen = next
    localStorage.setItem(LAYOUT_KEY, next)
  }

  /** Saves, then closes. What couldn't be saved is only thrown away if the user says so. */
  async function close(): Promise<void> {
    if (session.status === 'ready' && !(await session.flush()) && session.dirty) {
      const sure = await askConfirm({ title: t('document.discard_title', { name }), message: t('document.discard_message'), confirmLabel: t('document.discard') })
      if (!sure) return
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

<Dialog title={name} size="large" onclose={() => void close()} {onenter}>
  {#snippet heading()}
    <span class="path" title={file.path}>{file.path}</span>
    {#if markdown}
      <span class="layouts" role="group" aria-label={t('document.layout')}>
        {#each LAYOUTS as option (option.id)}
          <button class="btn" class:primary={layout === option.id} aria-pressed={layout === option.id} title={t(`document.layout.${option.id}`)} onclick={() => setLayout(option.id)}><option.icon size={14} /><span>{t(`document.layout.${option.id}`)}</span></button>
        {/each}
      </span>
    {/if}
    <button class="icon-btn" disabled={!here.reachable} title={onComputer('workspace.device.open_file')} aria-label={t('workspace.device.open_file')} onclick={() => void here.open(file.path)}><ExternalLink size={16} /></button>
    <button class="icon-btn" disabled={!here.reachable} title={onComputer('workspace.device.reveal')} aria-label={t('workspace.device.reveal')} onclick={() => void here.reveal(file.path)}><FolderSearch size={16} /></button>
  {/snippet}

  {#if session.status === 'loading'}
    <p class="note">{t('common.loading')}</p>
  {:else if session.status === 'error'}
    <p class="form-failure" role="alert">{t('document.open_error', { name, error: session.loadError })}</p>
    <p class="form-hint">{t('document.open_error_hint')}</p>
  {:else}
    <div class="panes {layout}">
      {#if layout !== 'preview'}
        <textarea class="field" aria-label={t('document.text', { name })} spellcheck="true" data-autofocus value={session.text} oninput={(event) => session.edit(event.currentTarget.value)}></textarea>
      {/if}
      {#if layout !== 'edit'}
        <section class="preview" aria-label={t('document.preview')}><Markdown text={session.text} /></section>
      {/if}
    </div>
    <FileEditorStatus {session} onsave={() => void session.flush()} />
  {/if}
</Dialog>

{#if conflict}
  <FileConflictDialog {name} onanswer={answer} />
{/if}

<style>
  .path {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-primary);
    font-family: var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .layouts {
    display: flex;
    flex: none;
    gap: var(--space-1);
  }
  .note {
    color: var(--text-muted);
  }
  .panes {
    display: grid;
    gap: var(--space-3);
    height: 62vh;
    min-height: 240px;
  }
  .panes.split {
    grid-template-columns: 1fr 1fr;
  }
  textarea {
    height: 100%;
    padding: var(--space-3);
    font-family: var(--font-mono);
    line-height: 1.6;
    resize: none;
  }
  .preview {
    min-width: 0;
    padding: var(--space-3);
    overflow: auto;
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  @media (max-width: 900px) {
    .layouts span {
      display: none;
    }
    .panes.split {
      grid-template-columns: 1fr;
      grid-template-rows: 1fr 1fr;
    }
  }
</style>
