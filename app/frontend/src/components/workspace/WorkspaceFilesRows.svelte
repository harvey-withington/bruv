<script lang="ts">
  import { ChevronRight, FileText, Folder, Link2, TriangleAlert, X } from 'lucide-svelte'
  import type { SvelteSet } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import { isFolderNode, type FileEntry, type FilesNode } from '../../lib/workspace/entries'
  import type { LinkedWorkspaces } from '../../lib/workspace/linked.svelte'
  import { parentPath } from '../../lib/workspace/paths'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'
  import WorkspaceFilesRows from './WorkspaceFilesRows.svelte'

  // 1.0's rows of a Workspace Files block, and under each open folder the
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

<ul class:nested={depth > 0}>
  {#each nodes as node (node.key)}
    {@const folder = isFolderNode(node)}
    {@const open = folder && isOpen(node)}
    {@const missing = node.entry !== undefined && linked.presence(node.entry) === 'missing'}
    {@const live = node.entry?.is_dir === true ? linked.ready(node.workspaceId) : null}
    {@const parent = parentPath(node.path)}
    <li>
      {#if node.entry}
        {@const entry = node.entry}
        <div class="entry" class:missing class:dir={folder}>
          <button class="main" title={node.path} aria-expanded={folder ? open : undefined} disabled={missing} onclick={() => press(node)}>
            {#if folder}
              <span class="chev" class:open><ChevronRight size={12} /></span>
              <Folder size={13} />
            {:else}
              <FileText size={13} />
            {/if}
            <span class="text">
              <span class="name">{node.name}</span>
              {#if showPath && parent}<span class="path">{parent}/</span>{/if}
            </span>
            {#if missing}
              <span class="broken" title={t('block.files.missing_hint', { path: node.path })}><TriangleAlert size={12} /> {t('block.files.missing')}</span>
            {/if}
          </button>
          <span class="actions">
            {#if missing}
              <button class="mini" title={t('block.files.relink')} aria-label={t('block.files.relink')} onclick={() => onrelink(entry)}><Link2 size={12} /></button>
            {/if}
            <button class="mini danger" title={t('block.files.remove')} aria-label={t('block.files.remove')} onclick={() => onremove(entry)}><X size={12} /></button>
          </span>
        </div>
        {#if open && !missing && live}
          <!-- A folder the card names opens onto what it holds now, through the panel's own tree. -->
          <div class="subtree">
            <WorkspaceFileTree tree={live.tree} dir={node.path} depth={1} onopen={(path) => onopen(node.workspaceId, path)} />
          </div>
        {/if}
      {:else}
        <button class="implied" aria-expanded={open} onclick={() => press(node)}>
          <span class="chev" class:open><ChevronRight size={12} /></span>
          <Folder size={13} />
          <span class="name">{node.name}</span>
        </button>
      {/if}
      {#if open && !missing && node.children.length > 0}
        <WorkspaceFilesRows nodes={node.children} {linked} {toggled} depth={depth + 1} {onopen} {onremove} {onrelink} />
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
  .nested,
  .subtree {
    padding-left: 0.9rem;
  }
  .entry {
    display: flex;
    align-items: center;
    gap: 0.1rem;
    border-radius: 4px;
  }
  .entry:hover,
  .entry:focus-within {
    background: var(--accent-glow-2);
  }
  .main,
  .implied {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    min-width: 0;
    padding: 0.22rem 0.35rem;
    background: none;
    border: none;
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
  }
  .main {
    flex: 1;
    color: var(--text-body);
  }
  .main:disabled {
    cursor: default;
  }
  .entry:hover .main {
    color: var(--text-primary);
  }
  .dir .main {
    color: var(--text-primary);
    font-weight: 500;
  }
  .missing .main {
    color: var(--text-faint);
  }
  /* A folder only the paths imply: muted, as it is not on the card itself. */
  .implied {
    width: 100%;
    border-radius: 4px;
    color: var(--text-muted);
    font-weight: 500;
  }
  .implied:hover,
  .implied:focus-visible {
    background: var(--accent-glow-2);
    color: var(--text-primary);
  }
  .text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    line-height: 1.2;
  }
  .name,
  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .path {
    color: var(--text-faint);
    font-size: 0.68rem;
  }
  .broken {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    margin-left: auto;
    color: var(--warning);
    font-size: 0.68rem;
    white-space: nowrap;
  }
  .actions {
    display: none;
    padding-right: 0.15rem;
  }
  .entry:hover .actions,
  .entry:focus-within .actions {
    display: flex;
  }
  @media (pointer: coarse) {
    .actions {
      display: flex;
    }
  }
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
  .mini:hover,
  .mini:focus-visible {
    color: var(--text-primary);
  }
  .mini.danger:hover {
    color: var(--danger);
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
