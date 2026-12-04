<script lang="ts">
  import { ChevronRight, File, Folder, Link2, TriangleAlert, X } from 'lucide-svelte'
  import type { SvelteSet } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import { isFolderNode, type FileEntry, type FilesNode } from '../../lib/workspace/entries'
  import type { LinkedWorkspaces } from '../../lib/workspace/linked.svelte'
  import { parentPath } from '../../lib/workspace/paths'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'
  import WorkspaceFilesRows from './WorkspaceFilesRows.svelte'

  // The rows of a Workspace Files block, and under each open folder the
  // same again. A file opens when pressed. A folder the card names opens
  // onto what it holds now; a folder only the paths imply holds the
  // entries under it. An entry that is no longer in its workspace says so
  // and can be chosen again; nothing is called missing on a guess.
  interface Props {
    nodes: readonly FilesNode[]
    linked: LinkedWorkspaces
    /** The rows whose folding the user has changed: an implied folder starts open, a named one closed. */
    toggled: SvelteSet<string>
    depth?: number
    /** A flat list: each row says which folder it is in. */
    showPath?: boolean
    onopen: (workspaceId: string, path: string) => void
    onremove: (entry: FileEntry) => void
    onrelink: (entry: FileEntry) => void
  }
  let { nodes, linked, toggled, depth = 0, showPath = false, onopen, onremove, onrelink }: Props = $props()

  const isOpen = (node: FilesNode) => (node.entry === undefined) !== toggled.has(node.key)

  function press(node: FilesNode): void {
    if (!isFolderNode(node)) onopen(node.workspaceId, node.path)
    else if (!toggled.delete(node.key)) toggled.add(node.key)
  }
</script>

<ul>
  {#each nodes as node (node.key)}
    {@const folder = isFolderNode(node)}
    {@const open = folder && isOpen(node)}
    {@const missing = node.entry !== undefined && linked.presence(node.entry) === 'missing'}
    {@const live = node.entry?.is_dir === true ? linked.ready(node.workspaceId) : null}
    <li>
      <div class="row" class:missing style:--depth={depth}>
        <button class="label" class:folder title={node.path} aria-expanded={folder ? open : undefined} disabled={missing} onclick={() => press(node)}>
          {#if folder}
            <span class="chevron" class:open><ChevronRight size={14} /></span>
            <Folder size={14} />
          {:else}
            <span class="chevron"></span>
            <File size={14} />
          {/if}
          <span class="name">{node.name}</span>
          {#if showPath && parentPath(node.path)}<span class="path">{parentPath(node.path)}/</span>{/if}
        </button>
        {#if missing}
          <span class="gone" title={t('block.files.missing_hint', { path: node.path })}><TriangleAlert size={14} />{t('block.files.missing')}</span>
        {/if}
        {#if node.entry}
          {@const entry = node.entry}
          <span class="actions">
            {#if missing}
              <button class="icon-btn small" title={t('block.files.relink', { name: node.name })} aria-label={t('block.files.relink', { name: node.name })} onclick={() => onrelink(entry)}><Link2 size={14} /></button>
            {/if}
            <button class="icon-btn small" title={t('block.files.remove', { name: node.name })} aria-label={t('block.files.remove', { name: node.name })} onclick={() => onremove(entry)}><X size={14} /></button>
          </span>
        {/if}
      </div>
      {#if open && !missing}
        {#if node.children.length > 0}
          <WorkspaceFilesRows nodes={node.children} {linked} {toggled} depth={depth + 1} {onopen} {onremove} {onrelink} />
        {/if}
        {#if live}
          <WorkspaceFileTree tree={live.tree} dir={node.path} depth={depth + 1} onopen={(path) => onopen(node.workspaceId, path)} />
        {/if}
      {/if}
    </li>
  {/each}
</ul>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-1);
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
  .label:disabled {
    color: var(--text-muted);
    text-decoration: line-through;
    cursor: default;
  }
  .name,
  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .path {
    flex: 1;
    color: var(--text-muted);
    font-size: var(--text-sm);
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
  .gone {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    color: var(--warning);
    font-size: var(--text-sm);
  }
  .actions {
    display: flex;
    flex: none;
  }
</style>
