<script lang="ts">
  import { ChevronsDownUp, ChevronsUpDown, ListCollapse, ListTree } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import WorkspaceStructureActions from './WorkspaceStructureActions.svelte'

  // 1.0's Files heading over the workspace's tree: the label, the
  // structure actions for the workspace's own folder, and the small boxed
  // group that folds the tree. Expanding opens only the folders already
  // read: reading the whole workspace is what reading a folder at a time
  // is there to avoid.
  interface Props {
    tree: WorkspaceTree
    /** Makes something in the workspace's own folder. */
    onnew: (action: NewAction) => void
  }
  let { tree, onnew }: Props = $props()

  const modeLabel = $derived(t(tree.accordion ? 'workspace.tree.mode_single' : 'workspace.tree.mode_multi'))
  const modeHint = $derived(t(tree.accordion ? 'workspace.tree.mode_single_hint' : 'workspace.tree.mode_multi_hint'))
</script>

<div class="section-head" role="toolbar" aria-label={t('workspace.files')}>
  <span class="label">{t('workspace.files')}</span>
  <WorkspaceStructureActions {onnew} compact />
  <div class="tree-ctrl-group">
    <button class="tree-ctrl-btn" title={t('workspace.tree.expand')} aria-label={t('workspace.tree.expand')} onclick={() => tree.expandLoaded()}><ChevronsUpDown size={12} /></button>
    <button class="tree-ctrl-btn" title={t('workspace.tree.collapse')} aria-label={t('workspace.tree.collapse')} onclick={() => tree.collapseAll()}><ChevronsDownUp size={12} /></button>
    <button class="tree-ctrl-btn" aria-label={modeLabel} title={modeHint} onclick={() => tree.setAccordion(!tree.accordion)}>
      {#if tree.accordion}<ListCollapse size={12} />{:else}<ListTree size={12} />{/if}
    </button>
  </div>
</div>

<style>
  .section-head {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }
  .label {
    flex: 1;
    color: var(--text-faint);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .tree-ctrl-group {
    display: flex;
    gap: 0.15rem;
    padding: 0 0.1rem;
    border: 1px solid var(--border-muted);
    border-radius: 4px;
  }
  .tree-ctrl-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0.1rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
    transition: color 0.12s, background 0.12s;
  }
  .tree-ctrl-btn:hover,
  .tree-ctrl-btn:focus-visible {
    background: var(--bg-elevated);
    color: var(--text-strong);
  }
</style>
