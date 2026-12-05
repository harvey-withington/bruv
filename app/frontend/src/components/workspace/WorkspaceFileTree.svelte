<script lang="ts">
  import { ChevronRight, FilePlus, FileText, Folder, FolderPlus, LayoutTemplate, Link2, Square, SquareCheck, TriangleAlert } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import { setWorkspaceDrag } from '../../lib/workspace/drag'
  import type { TreeNode, WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'

  // One folder of a workspace, and under each open folder the same again,
  // as 1.0's tree. A folder is read the first time it is opened. Pressing
  // a file opens it; with `selected` given the tree is a picker instead,
  // and every row has a box to tick. Given the workspace's id, a row drags
  // out onto a card's Workspace Files block.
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
    /** Lets the rows be dragged onto a card, as entries of this workspace. */
    workspaceId?: string
  }
  let { tree, dir = '', depth = 0, onopen, selected, ontoggle, onnew, workspaceId }: Props = $props()

  const listed = $derived(tree.dir(dir))
  const picking = $derived(selected !== undefined)
  const NEW = [
    { action: 'file', icon: FilePlus },
    { action: 'folder', icon: FolderPlus },
    { action: 'template', icon: LayoutTemplate },
  ] as const

  $effect(() => {
    void tree.ensure(dir)
  })

  function press(node: TreeNode): void {
    if (node.isDir) tree.toggle(node.path)
    else if (picking) ontoggle?.(node)
    else onopen(node.path)
  }

  function dragstart(event: DragEvent, node: TreeNode): void {
    if (workspaceId) setWorkspaceDrag(event.dataTransfer, { workspaceId, path: node.path, isDir: node.isDir })
  }
</script>

{#if listed?.status === 'loading'}
  <p class="status" class:nested={depth > 0}>{t('common.loading')}</p>
{:else if listed?.status === 'error'}
  <!-- Never "empty": a folder that couldn't be listed says so, or it reads as an empty folder on disk. -->
  <p class="status failed" class:nested={depth > 0} role="alert">
    <TriangleAlert size={12} />
    <span class="msg" title={listed.error}>{t('workspace.tree.error')}</span>
    <button class="retry" onclick={() => void tree.reload(dir)}>{t('common.retry')}</button>
  </p>
{:else if listed?.status === 'ready'}
  {#if listed.children.length === 0}
    <p class="status" class:nested={depth > 0}>{t(depth === 0 ? 'workspace.tree.empty' : 'workspace.tree.empty_folder')}</p>
  {/if}
  <ul class:nested={depth > 0} aria-label={depth === 0 ? t('workspace.files') : undefined}>
    {#each listed.children as node (node.path)}
      {@const open = node.isDir && tree.isOpen(node.path)}
      {@const ticked = selected?.has(node.path) === true}
      {@const template = node.isDir && tree.isTemplate(node.path)}
      <li>
        <div class="row" role="presentation" draggable={workspaceId !== undefined} ondragstart={(event) => dragstart(event, node)}>
          {#if picking}
            <button class="check" class:on={ticked} aria-pressed={ticked} aria-label={t('workspace.tree.select', { name: node.name })} onclick={() => ontoggle?.(node)}>
              {#if ticked}<SquareCheck size={13} />{:else}<Square size={13} />{/if}
            </button>
          {/if}
          <button class="node" class:dir={node.isDir} class:tpl={template} title={node.path} aria-expanded={node.isDir ? open : undefined} onclick={() => press(node)}>
            {#if node.isDir}
              <span class="chev" class:open><ChevronRight size={12} /></span>
              {#if template}<LayoutTemplate size={13} />{:else}<Folder size={13} />{/if}
            {:else if node.symlink}
              <Link2 size={13} />
            {:else}
              <FileText size={13} />
            {/if}
            <span class="name">{node.name}</span>
          </button>
          {#if node.isDir && onnew}
            <span class="create-actions">
              {#each NEW as item (item.action)}
                <button class="mini" title={t(`workspace.new.${item.action}`)} aria-label={t(`workspace.new.${item.action}`)} onclick={() => onnew(item.action, node.path)}><item.icon size={12} /></button>
              {/each}
            </span>
          {/if}
        </div>
        <!-- Only an open folder's rows are made, and making them is what reads it. -->
        {#if open}
          <WorkspaceFileTree {tree} dir={node.path} depth={depth + 1} {onopen} {selected} {ontoggle} {onnew} {workspaceId} />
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
  .nested {
    padding-left: 0.9rem;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 0.1rem;
    border-radius: 4px;
  }
  .row[draggable='true'] {
    cursor: grab;
  }
  .row:hover,
  .row:focus-within {
    background: var(--accent-glow-2);
  }
  .node {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.35rem;
    min-width: 0;
    padding: 0.2rem 0.35rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-body);
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
  }
  .row:hover .node,
  .node:focus-visible {
    color: var(--text-primary);
  }
  .node.dir {
    color: var(--text-primary);
    font-weight: 500;
  }
  /* A Folder Template's own folder reads as something that makes folders, not as content. */
  .node.dir.tpl,
  .row:hover .node.dir.tpl {
    color: var(--template-accent);
  }
  .row:hover .node.dir.tpl {
    filter: brightness(1.15);
  }
  .check,
  .mini {
    display: flex;
    align-items: center;
    padding: 0.15rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-faint);
    cursor: pointer;
  }
  .check.on {
    color: var(--accent);
  }
  .check:hover,
  .mini:hover,
  .mini:focus-visible {
    color: var(--text-primary);
  }
  /* Three icons on every folder at rest would drown the tree: they show on its hover and focus. */
  .create-actions {
    display: none;
    padding-right: 0.2rem;
  }
  .row:hover .create-actions,
  .row:focus-within .create-actions {
    display: flex;
  }
  @media (pointer: coarse) {
    .create-actions {
      display: flex;
    }
  }
  .status {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    margin: 0;
    padding: 0.2rem 0.35rem;
    color: var(--text-faint);
    font-size: 0.76rem;
  }
  .status.failed {
    color: var(--danger);
  }
  .msg,
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .retry {
    flex: none;
    padding: 0 0.15rem;
    background: none;
    border: none;
    color: var(--accent);
    font-size: 0.76rem;
    text-decoration: underline;
    cursor: pointer;
  }
  .chev {
    display: inline-flex;
    flex: none;
    transition: transform 120ms ease;
  }
  .chev.open {
    transform: rotate(90deg);
  }
</style>
