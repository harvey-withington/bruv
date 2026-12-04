<script lang="ts">
  import { FilePlus, FolderPlus, LayoutTemplate } from 'lucide-svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { baseName } from '../../lib/workspace/paths'
  import type { TreeNode, WorkspaceTree } from '../../lib/workspace/tree.svelte'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'
  import Dialog from '../Dialog.svelte'
  import GenerateTemplateDialog from './GenerateTemplateDialog.svelte'
  import NewEntryDialog from './NewEntryDialog.svelte'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'

  // Chooses files and folders of a workspace for a card. It is the
  // workspace's tree with a box on every row, and what the card needs but
  // the folder lacks can be made right here: something made is ticked.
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
</script>

<Dialog title={t('block.files.pick_title')} {onclose} onenter={add}>
  <div class="tools" role="toolbar" aria-label={t('block.files.pick_new')}>
    <button class="icon-btn" title={t('workspace.new.file')} aria-label={t('workspace.new.file')} onclick={() => (making = { action: 'file', dir: '' })}><FilePlus size={16} /></button>
    <button class="icon-btn" title={t('workspace.new.folder')} aria-label={t('workspace.new.folder')} onclick={() => (making = { action: 'folder', dir: '' })}><FolderPlus size={16} /></button>
    <button class="icon-btn" title={t('workspace.new.template')} aria-label={t('workspace.new.template')} onclick={() => (making = { action: 'template', dir: '' })}><LayoutTemplate size={16} /></button>
  </div>
  <div class="files">
    <WorkspaceFileTree {tree} onopen={() => undefined} {selected} ontoggle={toggle} onnew={(action, dir) => (making = { action, dir })} />
  </div>
  {#snippet footer()}
    <span class="count form-hint">{picked.size > 0 ? t('block.files.pick_count', { count: picked.size }) : t('block.files.pick_hint')}</span>
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={picked.size === 0} onclick={add}>{t('common.add')}</button>
  {/snippet}
</Dialog>

{#if making}
  {#if making.action === 'template'}
    <GenerateTemplateDialog {vault} {projectId} dir={making.dir} {card} oncreated={(path) => created(path, true)} onclose={() => (making = null)} />
  {:else}
    <NewEntryDialog {vault} {projectId} kind={making.action} dir={making.dir} oncreated={(path, kind) => created(path, kind === 'folder')} onclose={() => (making = null)} />
  {/if}
{/if}

<style>
  .tools {
    display: flex;
    border-bottom: 1px solid var(--border);
  }
  .files {
    min-height: 200px;
    max-height: 50vh;
    padding: var(--space-1) 0;
    overflow: auto;
  }
  .count {
    flex: 1;
    margin: 0;
  }
</style>
