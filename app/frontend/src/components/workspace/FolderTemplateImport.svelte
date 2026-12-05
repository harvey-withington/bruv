<script lang="ts">
  import { FolderInput } from 'lucide-svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { formatSize } from '../../lib/files'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import FolderField from '../FolderField.svelte'

  // 1.0's Import template folder… under the template rows. The folder is
  // on the machine serving the vault, so the button opens a line for its
  // full path (Browse picks it where that machine is this one) and who
  // the template is for. The folder is looked at first: one that is no
  // template is refused, and a big one asks before it is copied.
  interface Props {
    vault: VaultStore
    onimported: () => void
  }
  let { vault, onimported }: Props = $props()

  const id = $props.id()
  let open = $state(false)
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
        const sure = await askConfirm({ title: t('foldertemplate.import.large_title', { size: formatSize(inspection.size_bytes) }), confirmLabel: t('foldertemplate.import.submit'), danger: false })
        if (!sure) return
      }
      await vault.workspaces.importTemplate(from, brandId)
      showToast(t('foldertemplate.import.done'), 'success')
      path = ''
      open = false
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

{#if open}
  <fieldset disabled={busy}>
    <legend class="visually-hidden">{t('foldertemplate.import.title')}</legend>
    <label class="visually-hidden" for="{id}-path">{t('foldertemplate.import.path')}</label>
    <div class="row">
      <FolderField id="{id}-path" label={t('foldertemplate.import.title')} autofocus placeholder={t('foldertemplate.import.placeholder')} bind:value={path} {onkeydown} />
      <select class="field brand" aria-label={t('foldertemplate.import.for')} bind:value={brandId}>
        <option value="">{t('foldertemplate.scope.global')}</option>
        {#each brands as brand (brand.id)}
          <option value={brand.id}>{brand.name}</option>
        {/each}
      </select>
      <button type="button" class="btn primary" disabled={!ready} onclick={() => void submit()}>{t('foldertemplate.import.submit')}</button>
    </div>
    <p class="hint">{t('foldertemplate.import.hint')}</p>
    {#each issues as issue (issue)}
      <p class="form-warning">{issue}</p>
    {/each}
    {#if failure}
      <p class="form-failure" role="alert">{failure}</p>
    {/if}
  </fieldset>
{:else}
  <button type="button" class="btn subtle import-btn" onclick={() => (open = true)}><FolderInput size={14} />{t('foldertemplate.import.title')}</button>
{/if}

<style>
  .import-btn {
    align-self: flex-start;
    margin-top: 0.2rem;
  }
  fieldset {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    min-width: 0;
    margin: 0.2rem 0 0;
    padding: 0;
    border: none;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }
  .brand {
    flex: 0 1 140px;
    width: auto;
  }
  .hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.72rem;
  }
  .form-warning,
  .form-failure {
    margin: 0;
  }
</style>
