<script lang="ts">
  import type { RepoDraft, RepoInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { errorMessage } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'

  // Adds a vault: a folder that already holds one is opened as it is; any
  // other folder gets a new vault with the name given.
  interface Props {
    /** True when the folder is on this computer rather than a server. */
    local: boolean
    oncreate: (draft: RepoDraft) => Promise<RepoInfo>
    onclose: () => void
  }
  let { local, oncreate, onclose }: Props = $props()

  let path = $state('')
  let name = $state('')
  let busy = $state(false)
  let failure = $state('')
  const pathId = $props.id()
  const ready = $derived(path.trim() !== '' && !busy)

  async function submit(): Promise<void> {
    if (!ready) return
    busy = true
    failure = ''
    try {
      await oncreate({ path: path.trim(), name: name.trim() })
      onclose()
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('vault.add_title')} size="small" {onclose} onenter={() => void submit()}>
  <form onsubmit={(event) => event.preventDefault()}>
    <label for="{pathId}-path">{t('vault.folder')}</label>
    <input id="{pathId}-path" class="field" type="text" autocomplete="off" spellcheck="false" bind:value={path} />
    <p class="hint">{t(local ? 'vault.folder_hint_local' : 'vault.folder_hint_server')}</p>

    <label for="{pathId}-name">{t('vault.name')}</label>
    <input id="{pathId}-name" class="field" type="text" autocomplete="off" bind:value={name} />
    <p class="hint">{t('vault.name_hint')}</p>

    {#if failure}
      <p class="failure" role="alert">{t('vault.add_error', { error: failure })}</p>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void submit()}>{t('vault.add')}</button>
  {/snippet}
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-1);
  }
  label {
    margin-top: var(--space-2);
    color: var(--text-body);
    font-weight: 500;
  }
  .hint,
  .failure {
    margin: 0;
    font-size: var(--text-sm);
  }
  .hint {
    color: var(--text-muted);
  }
  .failure {
    margin-top: var(--space-2);
    padding: var(--space-2);
    background: var(--danger-bg);
    border: 1px solid var(--danger-border);
    border-radius: var(--radius-sm);
    color: var(--danger-text);
  }
</style>
