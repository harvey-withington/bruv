<script lang="ts">
  import { FolderSearch } from 'lucide-svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { baseName } from '../../lib/workspace/paths'
  import type { TreeNode, WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import CompactDialog from './CompactDialog.svelte'
  import GenerateTemplateDialog from './GenerateTemplateDialog.svelte'
  import NewEntryDialog from './NewEntryDialog.svelte'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'
  import WorkspaceStructureActions from './WorkspaceStructureActions.svelte'

  // 1.0's picker for a card's Workspace Files: the workspace's tree with a
  // box on every row, and the structure actions above it, so what the
  // card needs but the folder lacks can be made right here. Something
  // made is ticked: the reason to make it from a card is to link it.
  interface Props {
    vault: VaultStore
    projectId: string
    tree: WorkspaceTree
    /** The card the files are for. */
    card: { id: string; title: string }
    onpick: (nodes: TreeNode[]) => void
    onclose: () => void
  }
  let { vault, projectId, tree, card, onpick, onclose }: Props = $props()

  const picked = new SvelteMap<string, TreeNode>()
  const selected = $derived(new Set(picked.keys()))
  let making = $state<{ action: NewAction; dir: string } | null>(null)

  function toggle(node: TreeNode): void {
    if (!picked.delete(node.path)) picked.set(node.path, node)
  }

  function created(path: string, isDir: boolean): void {
    making = null
    picked.set(path, { path, name: baseName(path), isDir, symlink: false })
    void tree.reveal(path, isDir)
  }

  function add(): void {
    if (picked.size > 0) onpick([...picked.values()])
  }

  // Ctrl+Enter adds, as 1.0's did; a plain Enter is the tree's.
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    add()
  }
</script>

<CompactDialog title={t('block.files.pick_title')} icon={FolderSearch} note={vault.path(projectId)?.project.name ?? ''} size="fit" {onclose} {onenter}>
  <div class="picker">
    <div class="toolbar">
      <WorkspaceStructureActions onnew={(action) => (making = { action, dir: '' })} />
    </div>
    <div class="tree-scroll">
      <WorkspaceFileTree {tree} onopen={() => undefined} {selected} ontoggle={toggle} onnew={(action, dir) => (making = { action, dir })} />
    </div>
    <footer>
      <span class="count">{picked.size > 0 ? t('block.files.pick_count', { count: picked.size }) : t('block.files.pick_hint')}</span>
      <button class="btn subtle" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" disabled={picked.size === 0} onclick={add}>{t('common.add')}</button>
    </footer>
  </div>
</CompactDialog>

{#if making}
  {#if making.action === 'template'}
    <GenerateTemplateDialog {vault} {projectId} dir={making.dir} {card} oncreated={(path) => created(path, true)} onclose={() => (making = null)} />
  {:else}
    <NewEntryDialog {vault} {projectId} kind={making.action} dir={making.dir} oncreated={(path, kind) => created(path, kind === 'folder')} onclose={() => (making = null)} />
  {/if}
{/if}

<style>
  .picker {
    display: flex;
    flex-direction: column;
    width: min(520px, 92vw);
    height: min(70vh, 640px);
  }
  .toolbar {
    display: flex;
    padding: 0.35rem 0.6rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .tree-scroll {
    flex: 1;
    padding: 0.4rem 0.6rem;
    overflow: auto;
    background: var(--bg-surface);
  }
  footer {
    align-items: center;
    padding: 0.6rem 0.85rem;
    border-top: 1px solid var(--border-muted);
  }
  .count {
    flex: 1;
    color: var(--text-muted);
    font-size: 0.74rem;
  }
</style>
