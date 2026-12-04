<script lang="ts">
  import { ChevronRight, File, FilePlus, Folder, FolderPlus, LayoutTemplate, Link2, Square, SquareCheck, TriangleAlert } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { TreeNode, WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'

  // One folder of a workspace, and under each open folder the same again.
  // A folder is read the first time it is opened. Pressing a file opens
  // it; with `selected` given the tree is a picker instead, and every row
  // has a box to tick.
  interface Props {
    tree: WorkspaceTree
    /** The folder listed; '' is the workspace's own. */
    dir?: string
    depth?: number
    /** A file was pressed. */
    onopen: (path: string) => void
    /** The paths ticked: makes the tree a picker. */
    selected?: ReadonlySet<string>
    ontoggle?: (node: TreeNode) => void
    /** Makes something inside a folder; left out, the rows have no such buttons. */
    onnew?: (action: NewAction, dir: string) => void
  }
  let { tree, dir = '', depth = 0, onopen, selected, ontoggle, onnew }: Props = $props()

  const listed = $derived(tree.dir(dir))
  const picking = $derived(selected !== undefined)

  $effect(() => {
    void tree.ensure(dir)
  })

  function press(node: TreeNode): void {
    if (node.isDir) tree.toggle(node.path)
    else if (picking) ontoggle?.(node)
    else onopen(node.path)
  }
</script>

{#if listed?.status === 'loading'}
  <p class="status" style:--depth={depth}>{t('common.loading')}</p>
{:else if listed?.status === 'error'}
  <p class="status failed" style:--depth={depth} role="alert" title={listed.error}>
    <TriangleAlert size={14} />
    <span>{t('workspace.tree.error')}</span>
    <button class="retry" onclick={() => void tree.reload(dir)}>{t('common.retry')}</button>
  </p>
{:else if listed?.status === 'ready'}
  {#if listed.children.length === 0}
    <p class="status" style:--depth={depth}>{t(depth === 0 ? 'workspace.tree.empty' : 'workspace.tree.empty_folder')}</p>
  {/if}
  <ul aria-label={depth === 0 ? t('workspace.files') : undefined}>
    {#each listed.children as node (node.path)}
      {@const open = node.isDir && tree.isOpen(node.path)}
      {@const ticked = selected?.has(node.path) === true}
      <li>
        <div class="row" style:--depth={depth}>
          {#if picking}
            <button class="icon-btn small" aria-pressed={ticked} aria-label={t('workspace.tree.select', { name: node.name })} onclick={() => ontoggle?.(node)}>
              {#if ticked}<SquareCheck size={14} />{:else}<Square size={14} />{/if}
            </button>
          {/if}
          <button class="label" class:folder={node.isDir} title={node.path} aria-expanded={node.isDir ? open : undefined} onclick={() => press(node)}>
            {#if node.isDir}
              <span class="chevron" class:open><ChevronRight size={14} /></span>
              {#if tree.isTemplate(node.path)}<span class="template"><LayoutTemplate size={14} /></span>{:else}<Folder size={14} />{/if}
            {:else}
              <span class="chevron"></span>
              {#if node.symlink}<Link2 size={14} />{:else}<File size={14} />{/if}
            {/if}
            <span class="name">{node.name}</span>
          </button>
          {#if node.isDir && onnew}
            <span class="actions">
              <button class="icon-btn small" title={t('workspace.new.file_in', { dir: node.name })} aria-label={t('workspace.new.file_in', { dir: node.name })} onclick={() => onnew('file', node.path)}><FilePlus size={14} /></button>
              <button class="icon-btn small" title={t('workspace.new.folder_in', { dir: node.name })} aria-label={t('workspace.new.folder_in', { dir: node.name })} onclick={() => onnew('folder', node.path)}><FolderPlus size={14} /></button>
              <button class="icon-btn small" title={t('workspace.new.template_in', { dir: node.name })} aria-label={t('workspace.new.template_in', { dir: node.name })} onclick={() => onnew('template', node.path)}><LayoutTemplate size={14} /></button>
            </span>
          {/if}
        </div>
        {#if open}
          <WorkspaceFileTree {tree} dir={node.path} depth={depth + 1} {onopen} {selected} {ontoggle} {onnew} />
        {/if}
      </li>
    {/each}
  </ul>
{/if}

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row {
    display: flex;
    align-items: center;
    padding-left: calc(var(--depth) * var(--space-4));
    border-radius: var(--radius-sm);
  }
  .row:hover,
  .row:focus-within {
    background: var(--bg-hover);
  }
  .label {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    min-height: var(--hit);
    padding: 0 var(--space-1);
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .label.folder {
    color: var(--text-primary);
    font-weight: 500;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chevron {
    display: grid;
    flex: none;
    width: 14px;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .template {
    display: grid;
    color: var(--info);
  }
  .actions {
    display: flex;
    flex: none;
    opacity: 0;
  }
  .row:hover .actions,
  .row:focus-within .actions {
    opacity: 1;
  }
  @media (pointer: coarse) {
    .actions {
      opacity: 1;
    }
  }
  .status {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: 0;
    padding: var(--space-1) var(--space-2) var(--space-1) calc(var(--depth) * var(--space-4) + var(--space-2));
    color: var(--text-faint);
    font-size: var(--text-sm);
  }
  .status.failed {
    color: var(--danger-text);
  }
  .retry {
    padding: 0;
    background: none;
    border: none;
    color: inherit;
    text-decoration: underline;
    cursor: pointer;
  }
</style>
