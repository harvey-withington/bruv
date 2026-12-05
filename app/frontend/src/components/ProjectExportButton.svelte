<script lang="ts">
  import { downloadText, fileStem } from '../lib/download'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'

  // Project settings' Export, as 1.0's: saves the project on show as one
  // JSON file (its categories, tags and cards, with their comments).
  interface Props {
    vault: VaultStore
  }
  let { vault }: Props = $props()

  let busy = $state(false)

  async function save(): Promise<void> {
    if (busy) return
    busy = true
    const exported = await vault.exportProject()
    busy = false
    if (!exported) return
    const file = `${fileStem(exported.project.slug, 'project')}-export.json`
    downloadText(file, JSON.stringify(exported, null, 2), 'application/json;charset=utf-8')
    showToast(t('export.done', { file }), 'success')
  }
</script>

<button class="export-btn" disabled={busy} onclick={() => void save()}>{t(busy ? 'common.loading' : 'export.open')}</button>

<style>
  /* 1.0's export button in project settings. */
  .export-btn {
    align-self: flex-start;
    padding: 0.4rem 0.9rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-body);
    font-family: inherit;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .export-btn:hover:not(:disabled) {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .export-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
