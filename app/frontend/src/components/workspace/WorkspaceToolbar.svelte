<script lang="ts">
  import { ChevronsDownUp, ChevronsUpDown, FilePlus, FolderPlus, LayoutTemplate, ListCollapse, RefreshCw, Unplug } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import Spinner from '../Spinner.svelte'

  // What can be done to a workspace as a whole, above its files: make
  // something in its own folder, fold and unfold the tree, read the folder
  // again, disconnect it.
  interface Props {
    tree: WorkspaceTree
    /** The folder is being read again. */
    reindexing: boolean
    /** Makes something in the workspace's own folder. */
    onnew: (action: NewAction) => void
    onreindex: () => void
    ondetach: () => void
  }
  let { tree, reindexing, onnew, onreindex, ondetach }: Props = $props()

  const NEW = [
    { action: 'file', icon: FilePlus },
    { action: 'folder', icon: FolderPlus },
    { action: 'template', icon: LayoutTemplate },
  ] as const
</script>

<div class="toolbar" role="toolbar" aria-label={t('workspace.toolbar')}>
  {#each NEW as item (item.action)}
    <button class="icon-btn" title={t(`workspace.new.${item.action}`)} aria-label={t(`workspace.new.${item.action}`)} onclick={() => onnew(item.action)}><item.icon size={16} /></button>
  {/each}
  <span class="spacer"></span>
  <button class="icon-btn" title={t('workspace.tree.expand')} aria-label={t('workspace.tree.expand')} onclick={() => tree.expandLoaded()}><ChevronsUpDown size={16} /></button>
  <button class="icon-btn" title={t('workspace.tree.collapse')} aria-label={t('workspace.tree.collapse')} onclick={() => tree.collapseAll()}><ChevronsDownUp size={16} /></button>
  <button class="icon-btn" class:on={tree.accordion} aria-pressed={tree.accordion} title={t('workspace.tree.accordion')} aria-label={t('workspace.tree.accordion')} onclick={() => tree.setAccordion(!tree.accordion)}><ListCollapse size={16} /></button>
  <button class="icon-btn" disabled={reindexing} title={t('workspace.reindex')} aria-label={t('workspace.reindex')} onclick={onreindex}>
    {#if reindexing}<Spinner />{:else}<RefreshCw size={16} />{/if}
  </button>
  <button class="icon-btn danger" title={t('workspace.detach')} aria-label={t('workspace.detach')} onclick={ondetach}><Unplug size={16} /></button>
</div>

<style>
  .toolbar {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border-muted);
  }
  .spacer {
    flex: 1;
  }
  .on {
    background: var(--bg-subtle);
    color: var(--accent);
  }
</style>
