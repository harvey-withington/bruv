<script lang="ts">
  import { List, ListTree, Plus, TriangleAlert } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import { hasWorkspaceDrag, readWorkspaceDrag } from '../../lib/workspace/drag'
  import { asFileEntries, asFilesDisplay, buildFilesTree, mergeFileEntries, newFileEntry, replaceFileEntry, sortedFileEntries, type FileEntry, type FilesNode } from '../../lib/workspace/entries'
  import { LinkedWorkspaces, type ReadyWorkspace } from '../../lib/workspace/linked.svelte'
  import { baseName } from '../../lib/workspace/paths'
  import type { TreeNode } from '../../lib/workspace/tree.svelte'
  import type { BlockEditorProps, BlockHost } from '../blocks/types'
  import WorkspaceFilePickerDialog from './WorkspaceFilePickerDialog.svelte'
  import WorkspaceFilesRows from './WorkspaceFilesRows.svelte'

  // 1.0's Workspace Files block: the files and folders of a workspace a
  // card is about, opened in the editor from right here. Files are added
  // from the workspace of one of the card's projects, through a picker
  // that is that workspace's tree, or dragged in from the Workspace panel.
  interface Props extends BlockEditorProps {
    host: BlockHost
  }
  let { block, onchange, host }: Props = $props()

  const workspaces = untrack(() => host.vault.workspaces)
  const linked = new LinkedWorkspaces(workspaces)
  const toggled = new SvelteSet<string>()
  let picking = $state<{ from: ReadyWorkspace; replacing?: FileEntry } | null>(null)
  let finding = $state(false)
  let dragOver = $state(false)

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

  function dragover(event: DragEvent): void {
    if (!hasWorkspaceDrag(event.dataTransfer)) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
    dragOver = true
  }

  function drop(event: DragEvent): void {
    dragOver = false
    const dragged = readWorkspaceDrag(event.dataTransfer)
    if (!dragged) return
    event.preventDefault()
    onchange({ value: mergeFileEntries(entries, [newFileEntry(dragged.workspaceId, dragged.path, dragged.isDir)]) })
  }

  function open(workspaceId: string, path: string): void {
    const from = linked.ready(workspaceId)
    if (from) workspaces.open({ projectId: from.projectId, path })
    else showToast(t('block.files.workspace_gone'), 'error')
  }
</script>

<div class="wsfiles" class:drag-over={dragOver} role="presentation" ondragover={dragover} ondragleave={() => (dragOver = false)} ondrop={drop}>
  <div class="bar">
    <button class="add" disabled={finding} onclick={() => void choose()}><Plus size={12} />{t('block.files.add')}</button>
    <span class="grow"></span>
    {#if entries.length > 0}
      <div class="segmented" role="group" aria-label={t('block.files.display')}>
        <button class="seg" class:on={display === 'tree'} title={t('block.files.display_tree')} aria-label={t('block.files.display_tree')} aria-pressed={display === 'tree'} onclick={() => onchange({ meta: { display: undefined } })}><ListTree size={12} /></button>
        <button class="seg" class:on={display === 'flat'} title={t('block.files.display_flat')} aria-label={t('block.files.display_flat')} aria-pressed={display === 'flat'} onclick={() => onchange({ meta: { display: 'flat' } })}><List size={12} /></button>
      </div>
    {/if}
  </div>

  {#if linked.gone.length > 0}
    <p class="warning" role="status"><TriangleAlert size={12} /> {t('block.files.workspace_gone')}</p>
  {/if}

  {#if entries.length === 0}
    <p class="empty">{t('block.files.empty')}</p>
  {:else}
    <WorkspaceFilesRows {nodes} {linked} {toggled} showPath={display === 'flat'} onopen={open} onremove={(entry) => onchange({ value: entries.filter((other) => other.id !== entry.id) })} onrelink={(entry) => void choose(entry)} />
  {/if}
</div>

{#if picking}
  <WorkspaceFilePickerDialog vault={host.vault} projectId={picking.from.projectId} tree={picking.from.tree} card={{ id: host.cardId, title: host.cardTitle }} onpick={picked} onclose={() => (picking = null)} />
{/if}

<style>
  .wsfiles {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    border: 1px dashed transparent;
    border-radius: 6px;
    transition: border-color var(--duration-fast), background var(--duration-fast);
  }
  .wsfiles.drag-over {
    background: var(--accent-glow-2);
    border-color: var(--accent);
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 0.3rem;
  }
  .grow {
    flex: 1;
  }
  .add {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.2rem 0.5rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.74rem;
    cursor: pointer;
  }
  .add:hover,
  .add:focus-visible {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .segmented {
    display: flex;
    overflow: hidden;
    border: 1px solid var(--border-muted);
    border-radius: 4px;
  }
  .seg {
    display: flex;
    align-items: center;
    padding: 0.15rem 0.3rem;
    background: none;
    border: none;
    color: var(--text-faint);
    cursor: pointer;
  }
  .seg.on {
    background: var(--bg-elevated);
    color: var(--accent);
  }
  .seg:hover {
    color: var(--text-primary);
  }
  p {
    margin: 0;
  }
  .empty {
    padding: 0.3rem 0.35rem;
    color: var(--text-faint);
    font-size: 0.78rem;
  }
  .warning {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    color: var(--warning);
    font-size: 0.72rem;
  }
</style>
