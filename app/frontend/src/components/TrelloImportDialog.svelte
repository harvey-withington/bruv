<script lang="ts">
  import { FileJson } from 'lucide-svelte'
  import { onMount } from 'svelte'
  import type { TrelloImportResult } from '../lib/api/contract.gen'
  import { pickFile, readTextFile, type PickedFile } from '../lib/download'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { joinPath } from '../lib/pins'
  import { showToast } from '../lib/toast.svelte'
  import { ARCHIVE_MODES, boardImportSummary, TrelloAccess, type ArchiveMode, type PreferencesApi } from '../lib/trelloImport.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import Markdown from './Markdown.svelte'
  import SecretField from './SecretField.svelte'
  import Spinner from './Spinner.svelte'

  // Making a project of a Trello board: the board's JSON export, what
  // becomes of its archived cards, and (to bring its uploaded files along)
  // a Trello API key and token. The import can take a while, and the
  // dialog stays, busy, until it is over.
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

  const place = $derived(
    (vault.tree?.brands ?? []).flatMap((brand) => brand.streams.filter((stream) => stream.id === streamId).map((stream) => joinPath([brand.name, stream.name])))[0] ?? '',
  )
  const ready = $derived(file !== null && !busy)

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
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <p class="form-hint">{t('trello.intro', { stream: place })}</p>

    <span class="form-label" id="{fieldId}-file">{t('trello.file')}</span>
    <button type="button" class="dropzone" class:over aria-describedby="{fieldId}-file" disabled={busy} data-autofocus ondragenter={dragOver} ondragover={dragOver} ondragleave={() => (over = false)} ondrop={(event) => void drop(event)} onclick={() => void choose()}>
      <FileJson size={16} />
      <span class="chosen">{file ? file.name : t('trello.choose')}</span>
      <span class="form-hint">{t(file ? 'trello.choose_other' : 'trello.drop_hint')}</span>
    </button>

    <fieldset disabled={busy}>
      <legend class="form-label">{t('trello.archived')}</legend>
      {#each ARCHIVE_MODES as mode (mode)}
        <label class="choice">
          <input type="radio" name="{fieldId}-archived" value={mode} bind:group={archiveMode} />
          <span>
            {t(`trello.archived.${mode}`)}
            <span class="form-hint">{t(`trello.archived_hint.${mode}`)}</span>
          </span>
        </label>
      {/each}
    </fieldset>

    <fieldset class="credentials" disabled={busy}>
      <legend class="form-label">{t('trello.credentials')}</legend>
      <label for="{fieldId}-key">{t('trello.key')}</label>
      <input id="{fieldId}-key" class="field" type="text" autocomplete="off" spellcheck="false" bind:value={access.key} />
      <label for="{fieldId}-token">{t('trello.token')}</label>
      <SecretField id="{fieldId}-token" bind:value={access.token} />
      <p class="form-hint"><Markdown text={t('trello.credentials_hint')} inline /></p>
    </fieldset>

    {#if busy}
      <p class="form-hint working" role="status"><Spinner />{t('trello.working_hint')}</p>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" disabled={busy} onclick={close}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} title={file ? undefined : t('trello.need_file')} onclick={() => void submit()}>{t(busy ? 'trello.working' : 'trello.submit')}</button>
  {/snippet}
</Dialog>

<style>
  .dropzone {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: center;
    gap: 0 var(--space-2);
    padding: var(--space-3);
    background: var(--bg-base);
    border: 1px dashed var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .dropzone:hover:not(:disabled),
  .dropzone.over {
    border-color: var(--accent);
  }
  .dropzone:disabled {
    opacity: 0.5;
    cursor: default;
  }
  /* The zone itself is the only drag target: leaving a child is not leaving it. */
  .dropzone > :global(*) {
    pointer-events: none;
  }
  .chosen {
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dropzone .form-hint {
    grid-column: 2;
  }
  fieldset {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
    margin: var(--space-2) 0 0;
    padding: 0;
    border: none;
  }
  legend {
    padding: 0;
    margin-bottom: var(--space-1);
  }
  .credentials {
    gap: var(--space-1);
  }
  .choice {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    cursor: pointer;
  }
  .choice input {
    margin: 0;
    accent-color: var(--accent);
  }
  .choice .form-hint {
    display: block;
  }
  .working {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }
</style>
