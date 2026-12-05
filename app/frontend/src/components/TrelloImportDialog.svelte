<script lang="ts">
  import { FileJson, UploadCloud } from 'lucide-svelte'
  import { onMount } from 'svelte'
  import type { TrelloImportResult } from '../lib/api/contract.gen'
  import { pickFile, readTextFile, type PickedFile } from '../lib/download'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import { ARCHIVE_MODES, boardImportSummary, TrelloAccess, type ArchiveMode, type PreferencesApi } from '../lib/trelloImport.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import Markdown from './Markdown.svelte'
  import Spinner from './Spinner.svelte'

  // Making a project of a Trello board, as 1.0's dialog: the board's JSON
  // export, a Trello API key and token (to bring its uploaded files along),
  // and what becomes of its archived cards. The import can take a while,
  // and the dialog stays, busy, until it is over.
  interface Props {
    vault: VaultStore
    /** Where the Trello key and token are kept. */
    server: PreferencesApi
    /** The stream the project is made in. */
    streamId: string
    /** The project was made, and the user told. Whoever opened the dialog closes it. */
    onimported: (result: TrelloImportResult) => void
    onclose: () => void
  }
  let { vault, server, streamId, onimported, onclose }: Props = $props()

  const fieldId = $props.id()
  const access = new TrelloAccess()
  onMount(() => void access.load(server))

  let file = $state<PickedFile | null>(null)
  let archiveMode = $state<ArchiveMode>('archive')
  let over = $state(false)
  let busy = $state(false)

  async function choose(): Promise<void> {
    file = (await pickFile('.json,application/json')) ?? file
  }

  async function drop(event: DragEvent): Promise<void> {
    event.preventDefault()
    over = false
    const dropped = event.dataTransfer?.files[0]
    if (!dropped || busy) return
    const read = await readTextFile(dropped)
    if (read) file = read
    else showToast(t('trello.read_error', { name: dropped.name }), 'error')
  }

  function dragOver(event: DragEvent): void {
    event.preventDefault()
    over = true
  }

  // The import is not something to walk away from half-way: the dialog
  // closes once it is over.
  function close(): void {
    if (!busy) onclose()
  }

  async function submit(): Promise<void> {
    if (!file || busy) return
    busy = true
    const result = await vault.importTrelloBoard(streamId, { json: file.text, archive_mode: archiveMode, ...access.given })
    if (result) await access.remember(server)
    busy = false
    if (!result) return
    showToast(boardImportSummary(result), 'success')
    onimported(result)
  }
</script>

<Dialog title={t('trello.title')} size="small" onclose={close} onenter={submitOnEnter(() => void submit())}>
  {#snippet heading()}
    <FileJson size={16} />
    <h2>{t('trello.title')}</h2>
  {/snippet}
  <div class="import-body">
    <div class="import-field">
      <span class="import-label" id="{fieldId}-file">{t('trello.file')}</span>
      <div class="import-dropzone" class:active={over} class:has-file={file !== null} role="group" aria-labelledby="{fieldId}-file" ondragenter={dragOver} ondragover={dragOver} ondragleave={() => (over = false)} ondrop={(event) => void drop(event)}>
        <UploadCloud size={20} />
        {#if file}
          <p class="import-dropzone-file">{file.name}</p>
        {:else}
          <p class="import-dropzone-hint">{t('trello.drop_hint')}</p>
        {/if}
        <button type="button" class="import-pick-btn" disabled={busy} data-autofocus onclick={() => void choose()}>{t('trello.choose')}</button>
      </div>
    </div>

    <div class="import-field">
      <span class="import-label">{t('trello.credentials')}</span>
      <div class="import-creds-row">
        <input class="import-input" type="text" autocomplete="off" spellcheck="false" placeholder={t('trello.key')} aria-label={t('trello.key')} disabled={busy} bind:value={access.key} />
        <input class="import-input" type="password" autocomplete="off" placeholder={t('trello.token')} aria-label={t('trello.token')} disabled={busy} bind:value={access.token} />
      </div>
      <p class="import-help-text"><Markdown text={t('trello.credentials_hint')} inline /></p>
    </div>

    <div class="import-field" role="radiogroup" aria-labelledby="{fieldId}-archived">
      <span class="import-label" id="{fieldId}-archived">{t('trello.archived')}</span>
      <div class="import-archive-choices">
        {#each ARCHIVE_MODES as mode (mode)}
          <label class="import-archive-choice" class:active={archiveMode === mode}>
            <input type="radio" name="{fieldId}-archived" value={mode} disabled={busy} bind:group={archiveMode} />
            <span class="import-archive-text">
              <span class="import-archive-label">{t(`trello.archived.${mode}`)}</span>
              <span class="import-archive-hint">{t(`trello.archived_hint.${mode}`)}</span>
            </span>
          </label>
        {/each}
      </div>
    </div>

    {#if busy}
      <p class="import-help-text working" role="status"><Spinner />{t('trello.working_hint')}</p>
    {/if}
  </div>
  {#snippet footer()}
    <button class="import-cancel" disabled={busy} onclick={close}>{t('common.cancel')}</button>
    <button class="import-submit" disabled={!file || busy} title={file ? undefined : t('trello.need_file')} onclick={() => void submit()}>{t(busy ? 'trello.working' : 'trello.submit')}</button>
  {/snippet}
</Dialog>

<style>
  /* 1.0's ImportTrelloDialog. */
  h2 {
    flex: 1;
    margin: 0;
    color: var(--text-primary);
    font-size: 0.95rem;
    font-weight: 600;
  }
  .import-body { display: flex; flex-direction: column; gap: 1rem; padding-top: 0.25rem; }
  .import-field { display: flex; flex-direction: column; gap: 0.35rem; }
  .import-label {
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .import-creds-row { display: flex; gap: 0.5rem; }
  .import-input {
    flex: 1;
    min-width: 0;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    transition: border-color 0.15s;
  }
  .import-input:focus { border-color: var(--accent); outline: none; }
  .import-help-text { margin: 0.2rem 0 0; color: var(--text-muted); font-size: 0.75rem; }
  .import-help-text :global(a) { color: var(--accent); text-decoration: none; }
  .import-help-text :global(a:hover) { text-decoration: underline; }
  .working { display: flex; align-items: center; gap: 0.5rem; }

  .import-dropzone {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    padding: 1rem;
    background: var(--bg-elevated);
    border: 2px dashed var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    transition: border-color 0.15s, background 0.15s;
  }
  .import-dropzone.active { border-color: var(--accent); background: var(--bg-surface); }
  .import-dropzone.has-file { border-style: solid; border-color: var(--accent); }
  .import-dropzone-hint { margin: 0; color: var(--text-muted); font-size: 0.8rem; }
  .import-dropzone-file {
    margin: 0;
    color: var(--text-primary);
    font-size: 0.85rem;
    font-weight: 500;
    text-align: center;
    word-break: break-all;
  }
  .import-pick-btn {
    padding: 0.35rem 0.8rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-body);
    font-family: inherit;
    font-size: 0.8rem;
    cursor: pointer;
  }
  .import-pick-btn:hover:not(:disabled) { background: var(--accent); border-color: var(--accent); color: var(--on-color); }
  .import-pick-btn:disabled { opacity: 0.5; cursor: not-allowed; }

  .import-archive-choices { display: flex; flex-direction: column; gap: 0.3rem; }
  .import-archive-choice {
    display: flex;
    align-items: flex-start;
    gap: 0.5rem;
    padding: 0.55rem 0.7rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    cursor: pointer;
  }
  .import-archive-choice:hover { border-color: var(--accent); }
  .import-archive-choice.active { border-color: var(--accent); background: var(--bg-surface); }
  .import-archive-choice input { margin-top: 0.25rem; accent-color: var(--accent); }
  .import-archive-text { display: flex; flex-direction: column; gap: 0.1rem; }
  .import-archive-label { color: var(--text-primary); font-size: 0.85rem; font-weight: 500; }
  .import-archive-hint { color: var(--text-muted); font-size: 0.75rem; }

  .import-cancel,
  .import-submit {
    padding: 0.4rem 1rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    font-family: inherit;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .import-cancel { background: var(--bg-surface); color: var(--text-body); }
  .import-cancel:hover { background: var(--bg-elevated); }
  .import-submit { background: var(--accent); border-color: var(--accent); color: var(--on-color); }
  .import-submit:hover:not(:disabled) { filter: brightness(1.1); }
  .import-cancel:disabled,
  .import-submit:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
