<script lang="ts">
  import { askConfirm } from '../../lib/confirm.svelte'
  import { formatSize } from '../../lib/files'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  // Brings a template folder into the vault's library: a folder on the
  // machine serving the vault, by its full path, for every brand or for
  // one. The folder is looked at first: one that is no template is
  // refused, and a big one asks before it is copied.
  interface Props {
    vault: VaultStore
    onimported: () => void
  }
  let { vault, onimported }: Props = $props()

  const id = $props.id()
  let path = $state('')
  let brandId = $state('')
  let busy = $state(false)
  let failure = $state('')
  let issues = $state<string[]>([])
  const brands = $derived(vault.tree?.brands ?? [])
  const ready = $derived(path.trim() !== '' && !busy)

  async function submit(): Promise<void> {
    if (!ready) return
    const from = path.trim()
    busy = true
    failure = ''
    issues = []
    try {
      const inspection = await vault.workspaces.inspectTemplate(from)
      if (!inspection.is_template) {
        failure = t('foldertemplate.import.not_template')
        return
      }
      issues = inspection.issues
      if (inspection.large_warning) {
        const sure = await askConfirm({ title: t('foldertemplate.import.large_title', { size: formatSize(inspection.size_bytes) }), message: t('foldertemplate.import.large_message'), confirmLabel: t('foldertemplate.import.submit'), danger: false })
        if (!sure) return
      }
      const made = await vault.workspaces.importTemplate(from, brandId)
      showToast(t('foldertemplate.import.done', { name: made.name }), 'success')
      path = ''
      onimported()
    } catch (error) {
      failure = t('foldertemplate.import.error', { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }

  function onkeydown(event: KeyboardEvent): void {
    if (event.key !== 'Enter' || event.isComposing) return
    event.preventDefault()
    void submit()
  }
</script>

<fieldset class="form" disabled={busy}>
  <legend class="form-label">{t('foldertemplate.import.title')}</legend>
  <label class="visually-hidden" for="{id}-path">{t('foldertemplate.import.path')}</label>
  <div class="row">
    <input id="{id}-path" class="field" type="text" autocomplete="off" spellcheck="false" placeholder={t('foldertemplate.import.placeholder')} bind:value={path} {onkeydown} />
    <select class="field brand" aria-label={t('foldertemplate.import.for')} bind:value={brandId}>
      <option value="">{t('foldertemplate.scope.global')}</option>
      {#each brands as brand (brand.id)}
        <option value={brand.id}>{brand.name}</option>
      {/each}
    </select>
    <button type="button" class="btn" disabled={!ready} onclick={() => void submit()}>{t('foldertemplate.import.submit')}</button>
  </div>
  <p class="form-hint">{t('foldertemplate.import.hint')}</p>
  {#each issues as issue (issue)}
    <p class="form-warning">{issue}</p>
  {/each}
  {#if failure}
    <p class="form-failure" role="alert">{failure}</p>
  {/if}
</fieldset>

<style>
  fieldset {
    min-width: 0;
    margin: var(--space-3) 0 0;
    padding: var(--space-3) 0 0;
    border: none;
    border-top: 1px solid var(--border-muted);
  }
  legend {
    float: left;
    width: 100%;
    margin: 0 0 var(--space-1);
    padding: 0;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    clear: both;
  }
  .row input {
    flex: 1 1 220px;
    width: auto;
  }
  .brand {
    flex: 0 1 160px;
    width: auto;
  }
</style>
