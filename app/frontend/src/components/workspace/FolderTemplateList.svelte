<script lang="ts">
  import { Pencil, Trash2 } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { isVaultTemplate, scopeLabel } from '../../lib/workspace/templates.svelte'
  import LoadError from '../LoadError.svelte'
  import FolderTemplateEditorDialog from './FolderTemplateEditorDialog.svelte'
  import FolderTemplateImport from './FolderTemplateImport.svelte'

  // 1.0's template rows: name, description and who it is for, with edit
  // and delete beside each, and Import template folder… under them. With
  // a project given, the templates kept in its workspace come first.
  interface Props {
    vault: VaultStore
    /** List what this project can use; left out, the vault's own. */
    projectId?: string
    onchoose: (template: FolderTemplate) => void
    /** When the workspace holds exactly one template, choose it without asking. */
    chooseOnly?: boolean
  }
  let { vault, projectId, onchoose, chooseOnly = false }: Props = $props()

  const workspaces = $derived(vault.workspaces)
  const list = untrack(() => vault.workspaces.templates(projectId))
  let editing = $state<FolderTemplate | null>(null)
  let offered = false

  $effect(() => {
    void workspaces.templatesRevision
    if (projectId) void workspaces.revision(projectId)
    void list.refresh()
  })

  $effect(() => {
    if (!chooseOnly || offered || list.state !== 'ready') return
    offered = true
    const own = list.items.filter((template) => !isVaultTemplate(template))
    if (own.length === 1) onchoose(own[0]!)
  })

  const brandName = (id: string) => vault.tree?.brands.find((brand) => brand.id === id)?.name

  async function remove(template: FolderTemplate): Promise<void> {
    const sure = await askConfirm({ title: t('foldertemplate.delete_title', { name: template.name }), confirmLabel: t('common.delete') })
    if (!sure || !(await workspaces.deleteTemplate(template.id))) return
    showToast(t('foldertemplate.deleted'), 'success')
    void list.refresh()
  }
</script>

{#if list.state === 'error'}
  <LoadError message={t('foldertemplate.error.list', { error: list.error })} onretry={() => void list.refresh()} />
{:else if list.state !== 'ready'}
  <p class="muted">{t('common.loading')}</p>
{:else if list.items.length === 0}
  <p class="muted">{t('foldertemplate.none')}</p>
{:else}
  <ul aria-label={t('foldertemplate.list')}>
    {#each list.items as template (template.id)}
      {@const owned = isVaultTemplate(template)}
      <li>
        <button class="template-row" onclick={() => onchoose(template)}>
          <strong>{template.name}</strong>
          {#if template.description}<span class="desc">{template.description}</span>{/if}
          <span class="scope">{scopeLabel(template, brandName)}</span>
        </button>
        <button class="icon-btn" title={t('foldertemplate.edit')} aria-label={t('foldertemplate.edit_named', { name: template.name })} onclick={() => (editing = template)}><Pencil size={13} /></button>
        <button class="icon-btn danger" disabled={!owned} title={t(owned ? 'foldertemplate.delete' : 'foldertemplate.delete_in_workspace')} aria-label={t('foldertemplate.delete_named', { name: template.name })} onclick={() => void remove(template)}><Trash2 size={13} /></button>
      </li>
    {/each}
  </ul>
{/if}

<FolderTemplateImport {vault} onimported={() => void list.refresh()} />

{#if editing}
  <FolderTemplateEditorDialog {vault} template={editing} onclose={() => (editing = null)} />
{/if}

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: stretch;
    gap: 0.25rem;
  }
  li .icon-btn {
    align-self: center;
  }
  .template-row {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.15rem;
    min-width: 0;
    padding: 0.55rem 0.7rem;
    background: none;
    border: 1px solid var(--border-muted);
    border-radius: 7px;
    color: var(--text-secondary);
    text-align: left;
    cursor: pointer;
  }
  .template-row:hover {
    border-color: var(--accent);
  }
  .template-row strong {
    color: var(--text-primary);
    font-size: 0.82rem;
  }
  .desc {
    color: var(--text-muted);
    font-size: 0.74rem;
  }
  .scope {
    color: var(--text-faint);
    font-size: 0.66rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
</style>
