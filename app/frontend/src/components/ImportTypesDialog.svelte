<script lang="ts">
  import { FolderOpen } from 'lucide-svelte'
  import type { CardTypesExport, CardTypesImportMode, CardTypesImportResult, RepoInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { pickTextFile } from '../lib/download'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'

  // Brings card types and templates into the vault, as 1.0's: from a file
  // exported earlier or straight from another vault, and what to do about
  // the ones the vault already has.
  interface Props {
    vault: VaultStore
    /** The vaults to bring types from. */
    otherVaults: RepoInfo[]
    onclose: () => void
  }
  let { vault, otherVaults, onclose }: Props = $props()

  const MODES: readonly CardTypesImportMode[] = ['merge', 'merge_overwrite', 'replace']
  /** The result's counts, in the order 1.0 told them. */
  const COUNTS = ['types_added', 'types_overwritten', 'types_skipped', 'templates_added', 'templates_overwritten', 'templates_skipped'] as const
  let mode = $state<CardTypesImportMode>('merge')
  /** The vault to bring types from; '' for a file. */
  let source = $state('')
  let busy = $state(false)
  const id = $props.id()

  function parse(text: string): CardTypesExport | null {
    try {
      const doc: unknown = JSON.parse(text)
      if (typeof doc === 'object' && doc !== null && 'types' in doc && Array.isArray(doc.types)) return doc as CardTypesExport
    } catch {
      // not JSON at all: said below, with everything else that isn't an export
    }
    return null
  }

  function summary(result: CardTypesImportResult): string {
    const parts = COUNTS.filter((count) => result[count] > 0).map((count) => t(`types.import_result.${count}`, { count: result[count] }))
    return parts.length > 0 ? parts.join(', ') : t('types.import_result_nothing')
  }

  async function run(): Promise<void> {
    if (mode === 'replace' && !(await askConfirm({ title: t('types.replace_title'), confirmLabel: t('types.replace_confirm') }))) return
    let doc: CardTypesExport | null = null
    if (!source) {
      const text = await pickTextFile('.json,application/json')
      if (text === null) return
      doc = parse(text)
      if (!doc) {
        showToast(t('types.import_not_export'), 'error')
        return
      }
    }
    busy = true
    const picked = doc
    const result = await vault.changeCatalog('types.import_error', (api) => (picked ? api.importCardTypes(picked, mode) : api.importCardTypesFromRepo(source, mode)))
    busy = false
    if (!result) return
    showToast(summary(result), 'success')
    onclose()
  }
</script>

<Dialog title={t('types.import_title')} size="small" {onclose}>
  <div class="import">
    <p class="import-hint">{t('types.import_intro')}</p>

    <div class="import-section" role="radiogroup" aria-labelledby="{id}-source">
      <span class="import-section-label" id="{id}-source">{t('types.import_from')}</span>
      <label class="radio-row">
        <input type="radio" name="{id}-source" value="" bind:group={source} />
        <span><span class="source"><FolderOpen size={12} /> {t('types.import_file')}</span></span>
      </label>
      {#each otherVaults as other (other.id)}
        <label class="radio-row">
          <input type="radio" name="{id}-source" value={other.id} bind:group={source} />
          <span><span class="source"><FolderOpen size={12} /> {t('types.import_vault', { name: other.name })}</span></span>
        </label>
      {/each}
    </div>

    <div class="import-section" role="radiogroup" aria-labelledby="{id}-mode">
      <span class="import-section-label" id="{id}-mode">{t('types.import_mode')}</span>
      {#each MODES as option (option)}
        <label class="radio-row">
          <input type="radio" name="{id}-mode" value={option} bind:group={mode} />
          <span>
            <strong class:danger-text={option === 'replace'}>{t(`types.mode.${option}`)}</strong>
            <em>{t(`types.mode.${option}_hint`)}</em>
          </span>
        </label>
      {/each}
    </div>
  </div>
  {#snippet footer()}
    <button class="btn btn-ghost" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn btn-primary" disabled={busy} onclick={() => void run()}>{t('types.import')}</button>
  {/snippet}
</Dialog>

<style>
  /* 1.0's import dialog, inside its CardTypesTab. */
  .import { padding-top: 0.25rem; }
  .import-hint {
    margin: 0 0 14px;
    color: var(--text-muted);
    font-size: 12px;
    line-height: 1.5;
  }
  .import-section {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 16px;
  }
  .import-section-label {
    margin-bottom: 2px;
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .radio-row {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    cursor: pointer;
  }
  .radio-row:hover { background: var(--bg-hover); }
  .radio-row input { margin-top: 3px; }
  .radio-row > span {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 12px;
  }
  .source { display: inline-flex; align-items: center; gap: 4px; }
  .radio-row strong { font-weight: 600; color: var(--text-primary); }
  .radio-row em { font-style: normal; color: var(--text-muted); font-size: 11px; }
  .radio-row strong.danger-text { color: var(--danger); }

  .btn {
    min-height: 0;
    padding: 6px 14px;
    background: transparent;
    border: 1px solid var(--border);
    border-radius: 0;
    color: var(--text-primary);
    font-size: 12px;
    cursor: pointer;
  }
  .btn:hover { background: var(--bg-hover); }
  .btn-primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .btn-primary:hover { filter: brightness(1.1); background: var(--accent); }
</style>
