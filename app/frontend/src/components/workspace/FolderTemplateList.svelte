<script lang="ts">
  import { LayoutTemplate, Pencil, Trash2 } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { isVaultTemplate, scopeLabel } from '../../lib/workspace/templates.svelte'
  import LoadError from '../LoadError.svelte'
  import FolderTemplateEditorDialog from './FolderTemplateEditorDialog.svelte'
  import FolderTemplateImport from './FolderTemplateImport.svelte'

  // The folder templates to choose from, and the library's upkeep in the
  // same place: edit one, delete one of the vault's, import another. With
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
    const sure = await askConfirm({ title: t('foldertemplate.delete_title', { name: template.name }), message: t('foldertemplate.delete_message'), confirmLabel: t('common.delete') })
    if (sure && (await workspaces.deleteTemplate(template.id))) void list.refresh()
  }
</script>

{#if list.state === 'error'}
  <LoadError message={t('foldertemplate.error.list', { error: list.error })} onretry={() => void list.refresh()} />
{:else if list.state !== 'ready'}
  <p class="empty-note">{t('common.loading')}</p>
{:else}
  {#if list.items.length === 0}
    <p class="empty-note">{t('foldertemplate.none')}</p>
  {/if}
  <ul aria-label={t('foldertemplate.list')}>
    {#each list.items as template (template.id)}
      {@const owned = isVaultTemplate(template)}
      <li>
        <button class="choose" onclick={() => onchoose(template)}>
          <LayoutTemplate size={16} />
          <span class="text">
            <span class="name">{template.name}</span>
            {#if template.description}<span class="description">{template.description}</span>{/if}
          </span>
          <span class="scope">{scopeLabel(template, brandName)}</span>
        </button>
        <button class="icon-btn" title={t('foldertemplate.edit')} aria-label={t('foldertemplate.edit_named', { name: template.name })} onclick={() => (editing = template)}><Pencil size={14} /></button>
        <button class="icon-btn danger" disabled={!owned} title={t(owned ? 'foldertemplate.delete' : 'foldertemplate.delete_in_workspace')} aria-label={t('foldertemplate.delete_named', { name: template.name })} onclick={() => void remove(template)}><Trash2 size={14} /></button>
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
    display: grid;
    gap: var(--space-1);
    margin: var(--space-2) 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }
  .choose {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    min-height: var(--hit);
    padding: var(--space-2);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .choose:hover {
    border-color: var(--accent);
  }
  .text {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  .name {
    color: var(--text-primary);
    font-weight: 500;
  }
  .description {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .scope {
    flex: none;
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
</style>
