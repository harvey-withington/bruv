<script lang="ts">
  import { List, ListTree, Plus, TriangleAlert } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import { asFileEntries, asFilesDisplay, buildFilesTree, mergeFileEntries, newFileEntry, replaceFileEntry, sortedFileEntries, type FileEntry, type FilesNode } from '../../lib/workspace/entries'
  import { LinkedWorkspaces, type ReadyWorkspace } from '../../lib/workspace/linked.svelte'
  import { baseName } from '../../lib/workspace/paths'
  import type { TreeNode } from '../../lib/workspace/tree.svelte'
  import type { BlockEditorProps, BlockHost } from '../blocks/types'
  import WorkspaceFilePickerDialog from './WorkspaceFilePickerDialog.svelte'
  import WorkspaceFilesRows from './WorkspaceFilesRows.svelte'

  // The Workspace Files block: the files and folders of a workspace a card
  // is about, opened in the editor from right here. Files are added from
  // the workspace of one of the card's projects, through a picker that is
  // that workspace's tree.
  interface Props extends BlockEditorProps {
    host: BlockHost
  }
  let { block, onchange, host }: Props = $props()

  const workspaces = untrack(() => host.vault.workspaces)
  const linked = new LinkedWorkspaces(workspaces)
  const toggled = new SvelteSet<string>()
  let picking = $state<{ from: ReadyWorkspace; replacing?: FileEntry } | null>(null)
  let finding = $state(false)

  const entries = $derived(asFileEntries(block.value))
  const display = $derived(asFilesDisplay(block.meta))
  const nodes = $derived<FilesNode[]>(
    display === 'tree'
      ? buildFilesTree(entries)
      : sortedFileEntries(entries).map((entry) => ({ key: entry.id, name: baseName(entry.path), path: entry.path, workspaceId: entry.workspace_id, entry, children: [] })),
  )

  $effect(() => {
    const wanted = entries
    untrack(() => void linked.ensure(wanted))
  })

  // A workspace in use changed: its folders are read again.
  let seen = -1
  $effect(() => {
    const stamp = linked.projectIds.reduce((sum, id) => sum + workspaces.revision(id), 0)
    untrack(() => {
      if (seen >= 0 && stamp !== seen) void linked.refresh()
      seen = stamp
    })
  })

  /** The projects the card is filed in, the one on show first. */
  function projectIds(): string[] {
    const filed = host.categoryIds.flatMap((id) => host.vault.categoryPath(id)?.project.id ?? [])
    const shown = host.vault.workspaces.projectId
    return shown && filed.includes(shown) ? [shown, ...filed] : filed
  }

  async function choose(replacing?: FileEntry): Promise<void> {
    finding = true
    try {
      const from = await linked.target(replacing ? entries.filter((entry) => entry.workspace_id === replacing.workspace_id) : entries, projectIds())
      if (from) picking = { from, replacing }
      else showToast(t('block.files.no_workspace'), 'error')
    } catch (error) {
      showToast(t('workspace.error.load', { error: errorMessage(error) }), 'error')
    } finally {
      finding = false
    }
  }

  function picked(chosen: TreeNode[]): void {
    if (!picking) return
    const added = chosen.map((node) => newFileEntry(picking!.from.workspaceId, node.path, node.isDir))
    const next = picking.replacing ? replaceFileEntry(entries, picking.replacing.id, added) : mergeFileEntries(entries, added)
    picking = null
    onchange({ value: next })
  }

  function open(workspaceId: string, path: string): void {
    const from = linked.ready(workspaceId)
    if (from) workspaces.open({ projectId: from.projectId, path })
    else showToast(t('block.files.workspace_gone'), 'error')
  }
</script>

<div class="bar">
  <button class="btn" disabled={finding} onclick={() => void choose()}><Plus size={14} />{t('block.files.add')}</button>
  <span class="grow"></span>
  <div class="display" role="group" aria-label={t('block.files.display')}>
    <button class="icon-btn small" title={t('block.files.display_tree')} aria-label={t('block.files.display_tree')} aria-pressed={display === 'tree'} onclick={() => onchange({ meta: { display: undefined } })}><ListTree size={14} /></button>
    <button class="icon-btn small" title={t('block.files.display_flat')} aria-label={t('block.files.display_flat')} aria-pressed={display === 'flat'} onclick={() => onchange({ meta: { display: 'flat' } })}><List size={14} /></button>
  </div>
</div>

{#if linked.gone.length > 0}
  <p class="warning" role="status"><TriangleAlert size={14} />{t('block.files.workspace_gone')}</p>
{/if}

{#if entries.length === 0}
  <p class="empty-note">{t('block.files.empty')}</p>
{:else}
  <WorkspaceFilesRows {nodes} {linked} {toggled} showPath={display === 'flat'} onopen={open} onremove={(entry) => onchange({ value: entries.filter((other) => other.id !== entry.id) })} onrelink={(entry) => void choose(entry)} />
{/if}

{#if picking}
  <WorkspaceFilePickerDialog vault={host.vault} projectId={picking.from.projectId} tree={picking.from.tree} card={{ id: host.cardId, title: host.cardTitle }} onpick={picked} onclose={() => (picking = null)} />
{/if}

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-bottom: var(--space-1);
  }
  .grow {
    flex: 1;
  }
  .display {
    display: flex;
  }
  .display [aria-pressed='true'] {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .warning {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: 0 0 var(--space-1);
    color: var(--warning);
    font-size: var(--text-sm);
  }
</style>
