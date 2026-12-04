<script lang="ts">
  import type { CardTypesExport, CardTypesImportMode, CardTypesImportResult, RepoInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { pickTextFile } from '../lib/download'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'

  // Brings card types and templates into the vault, from a file exported
  // earlier or straight from another vault, and says how to treat the ones
  // the vault already has.
  interface Props {
    vault: VaultStore
    /** The vaults to bring types from. */
    otherVaults: RepoInfo[]
    onclose: () => void
  }
  let { vault, otherVaults, onclose }: Props = $props()

  const MODES: readonly CardTypesImportMode[] = ['merge', 'merge_overwrite', 'replace']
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

  function report(result: CardTypesImportResult): void {
    const added = result.types_added + result.templates_added
    const overwritten = result.types_overwritten + result.templates_overwritten
    const skipped = result.types_skipped + result.templates_skipped
    showToast(t('types.imported', { added, overwritten, skipped }), 'success')
  }

  async function run(): Promise<void> {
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
    if (mode === 'replace' && !(await askConfirm({ title: t('types.replace_title'), message: t('types.replace_message'), confirmLabel: t('types.replace_confirm') }))) return
    busy = true
    const picked = doc
    const result = await vault.changeCatalog('types.import_error', (api) => (picked ? api.importCardTypes(picked, mode) : api.importCardTypesFromRepo(source, mode)))
    busy = false
    if (!result) return
    report(result)
    onclose()
  }
</script>

<Dialog title={t('types.import_title')} size="small" {onclose}>
  <div class="form">
    <label class="form-label" for="{id}-source">{t('types.import_from')}</label>
    <select id="{id}-source" class="field" bind:value={source}>
      <option value="">{t('types.import_file')}</option>
      {#each otherVaults as other (other.id)}
        <option value={other.id}>{t('types.import_vault', { name: other.name })}</option>
      {/each}
    </select>

    <fieldset>
      <legend class="form-label">{t('types.import_mode')}</legend>
      {#each MODES as option (option)}
        <label class="mode">
          <input type="radio" name="{id}-mode" value={option} bind:group={mode} />
          <span>{t(`types.mode.${option}`)}<small>{t(`types.mode.${option}_hint`)}</small></span>
        </label>
      {/each}
    </fieldset>
  </div>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={busy} onclick={() => void run()}>{t(source ? 'types.import' : 'types.import_choose')}</button>
  {/snippet}
</Dialog>

<style>
  fieldset {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    border: none;
  }
  legend {
    padding: 0;
    margin-bottom: var(--space-1);
  }
  .mode {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    min-height: var(--hit);
    cursor: pointer;
  }
  .mode input {
    margin-top: 4px;
    accent-color: var(--accent);
  }
  small {
    display: block;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
