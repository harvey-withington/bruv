<script lang="ts">
  import { ChevronsDownUp, ChevronsUpDown, ListCollapse, ListTree, Upload } from 'lucide-svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { dropZone, type DragItem } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END, type DropTarget } from '../lib/reorder'
  import { TreeFolding } from '../lib/treeFolding.svelte'
  import { createNode, deleteNode, dropBrand, dropProject, dropStream, editNode, type NodeKind } from '../lib/treeOps'
  import type { VaultStore } from '../lib/vault.svelte'
  import DropLine from './DropLine.svelte'
  import IconPicker from './IconPicker.svelte'
  import type { NodeChange } from './NodeEditor.svelte'
  import TreeRow from './TreeRow.svelte'

  // The vault's brands, streams and projects. Rows are created with a
  // placeholder name and go straight into rename; Escape there throws the
  // newcomer away. Rows reorder, move between parents and (with Ctrl)
  // copy by drag and drop. Brands and streams fold, one branch at a time
  // or any number (lib/treeFolding); the controls for that sit on the rule
  // above the tree, as in 1.0. A stream also offers to make a project of
  // a Trello board, beside its Add project.
  interface Props {
    vault: VaultStore
    /** The project on show. */
    selected: string | null
    onselect: (projectId: string | null) => void
    /** Import a Trello board as a new project in this stream. */
    onimport: (streamId: string) => void
  }
  let { vault, selected, onselect, onimport }: Props = $props()

  const folding = new TreeFolding()
  let editing = $state<{ id: string; fresh: boolean } | null>(null)
  /** The row whose icon is being chosen. */
  let picking = $state<{ kind: NodeKind; id: string; icon: string } | null>(null)

  const brands = $derived(vault.tree?.brands ?? [])
  const isOpen = (id: string) => folding.isOpen(id)
  const toggle = (id: string) => folding.toggle(id, vault.tree)

  function setMode(mode: 'single' | 'multi'): void {
    const path = vault.path(selected)
    folding.setMode(mode, vault.tree, path && { brandId: path.brand.id, streamId: path.stream.id })
  }

  async function add(kind: NodeKind, parentId: string): Promise<void> {
    const id = await createNode(vault, kind, parentId)
    if (!id) return
    await vault.loadTree()
    if (parentId) folding.open(parentId, vault.tree)
    editing = { id, fresh: true }
  }

  function commit(kind: NodeKind, id: string, change: NodeChange): void {
    editing = null
    if (change.name !== undefined || change.description !== undefined) void editNode(vault, kind, id, change)
  }

  // Backing out of naming something just created means it was not wanted.
  function cancel(kind: NodeKind, id: string): void {
    const fresh = editing?.id === id && editing.fresh
    editing = null
    if (fresh) void remove(kind, id)
  }

  async function remove(kind: NodeKind, id: string): Promise<void> {
    await deleteNode(vault, kind, id)
    const path = vault.path(selected)
    if (path && [path.brand.id, path.stream.id, path.project.id].includes(id)) onselect(null)
  }

  async function confirmDelete(kind: NodeKind, id: string, name: string): Promise<void> {
    const sure = await askConfirm({ title: t(`tree.delete_title.${kind}`), message: t(`tree.delete_message.${kind}`, { name }), confirmLabel: t('common.delete') })
    if (sure) await remove(kind, id)
  }

  const accepts = (kind: NodeKind) => (item: DragItem) => item.kind === kind
  const rowProps = (kind: NodeKind, id: string, name: string, icon = '') => ({
    editing: editing?.id === id,
    onedit: () => (editing = { id, fresh: false }),
    oncommit: (change: NodeChange) => commit(kind, id, change),
    oncancel: () => cancel(kind, id),
    onicon: () => (picking = { kind, id, icon }),
    ondelete: () => void confirmDelete(kind, id, name),
  })
</script>

{#snippet adder(kind: NodeKind, parentId: string, depth: number, parentName = '')}
  <li class="adder">
    <button class="add" class:nested={kind === 'project'} style:--depth={depth} title={t(`tree.add_hint.${kind}`)} onclick={() => void add(kind, parentId)}>{t(`tree.add.${kind}`)}</button>
    {#if kind === 'project'}
      <button class="import" title={t('trello.open')} aria-label={t('trello.open_in', { name: parentName })} onclick={() => onimport(parentId)}><Upload size={12} /></button>
    {/if}
  </li>
{/snippet}

<nav class="tree" aria-label={t('tree.label')}>
  {#if vault.treeState === 'loading'}
    <p class="note">{t('common.loading')}</p>
  {:else if vault.treeState === 'error'}
    <p class="note" role="alert">{t('tree.error', { error: vault.treeError })}</p>
    <button class="btn" onclick={() => void vault.loadTree()}>{t('common.retry')}</button>
  {:else}
    <div class="controls" role="toolbar" aria-label={t('tree.controls')}>
      <button title={t('tree.expand_all')} aria-label={t('tree.expand_all')} onclick={() => folding.expandAll()}><ChevronsUpDown size={12} /></button>
      <button title={t('tree.collapse_all')} aria-label={t('tree.collapse_all')} onclick={() => folding.collapseAll(vault.tree)}><ChevronsDownUp size={12} /></button>
      {#if folding.mode === 'single'}
        <button title={t('tree.mode_single_hint')} aria-label={t('tree.mode_single')} aria-pressed="true" onclick={() => setMode('multi')}><ListCollapse size={12} /></button>
      {:else}
        <button title={t('tree.mode_multi_hint')} aria-label={t('tree.mode_single')} aria-pressed="false" onclick={() => setMode('single')}><ListTree size={12} /></button>
      {/if}
    </div>
    <ul class="rows" use:dropZone={{ id: 'brands', accepts: accepts('brand'), ondrop: (item, before, copy) => void dropBrand(vault, item, before, copy) }}>
      {#each brands as brand (brand.id)}
        <DropLine zone="brands" before={brand.id} />
        <li>
          <TreeRow name={brand.name} description={brand.description} icon={brand.icon} depth={0} expanded={isOpen(brand.id)} drag={{ kind: 'brand', id: brand.id, zone: 'brands' }} onactivate={() => toggle(brand.id)} {...rowProps('brand', brand.id, brand.name, brand.icon)} />
          {#if isOpen(brand.id)}
            {@const streamZone = `streams:${brand.id}`}
            <ul use:dropZone={{ id: streamZone, accepts: accepts('stream'), ondrop: (item, before: DropTarget, copy) => void dropStream(vault, brand.id, item, before, copy) }}>
              {#each brand.streams as stream (stream.id)}
                <DropLine zone={streamZone} before={stream.id} />
                <li>
                  <TreeRow name={stream.name} description={stream.description} icon={stream.icon} depth={1} expanded={isOpen(stream.id)} drag={{ kind: 'stream', id: stream.id, zone: brand.id }} onactivate={() => toggle(stream.id)} {...rowProps('stream', stream.id, stream.name, stream.icon)} />
                  {#if isOpen(stream.id)}
                    {@const projectZone = `projects:${stream.id}`}
                    <ul use:dropZone={{ id: projectZone, accepts: accepts('project'), ondrop: (item, before: DropTarget, copy) => void dropProject(vault, stream.id, item, before, copy) }}>
                      {#each stream.projects as project (project.id)}
                        <DropLine zone={projectZone} before={project.id} />
                        <li>
                          <TreeRow name={project.name} description={project.description} icon={project.icon} depth={2} selected={project.id === selected} drag={{ kind: 'project', id: project.id, zone: stream.id }} onactivate={() => onselect(project.id)} {...rowProps('project', project.id, project.name, project.icon)} />
                        </li>
                      {/each}
                      <DropLine zone={projectZone} before={DROP_END} />
                      {@render adder('project', stream.id, 2, stream.name)}
                    </ul>
                  {/if}
                </li>
              {/each}
              <DropLine zone={streamZone} before={DROP_END} />
              {@render adder('stream', brand.id, 1)}
            </ul>
          {/if}
        </li>
      {/each}
      <DropLine zone="brands" before={DROP_END} />
      {#if brands.length === 0}
        <li class="note">{t('tree.empty')}</li>
      {/if}
      {@render adder('brand', '', 0)}
    </ul>
  {/if}
</nav>

{#if picking}
  {@const row = picking}
  <IconPicker value={row.icon} onapply={(icon) => void editNode(vault, row.kind, row.id, { icon })} onclose={() => (picking = null)} />
{/if}

<style>
  /* 1.0's tree. The rows scroll; the controls sit over the rule above them. */
  .tree {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    font-size: 0.85rem;
  }
  .controls {
    position: absolute;
    top: 0;
    right: 0.5rem;
    z-index: 1;
    display: flex;
    gap: 0.15rem;
    padding: 0 0.1rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    transform: translateY(-50%);
  }
  .controls button {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0.1rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-fast),
      background var(--duration-fast);
  }
  .controls button:hover {
    background: var(--bg-elevated);
    color: var(--text-strong);
  }
  ul {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .rows {
    flex: 1;
    min-height: 0;
    margin-top: 0.25rem;
    padding: 0.5rem 0;
    overflow-y: auto;
  }
  .note {
    margin: 0;
    padding: 1rem;
    color: var(--text-faint);
    font-size: 0.8rem;
    text-align: center;
  }
  .adder {
    display: flex;
    align-items: center;
  }
  .add {
    font-family: var(--font-control);
    flex: 1;
    min-width: 0;
    padding: 0.3rem 0.75rem 0.3rem calc(var(--depth) * 1rem + 0.75rem);
    background: none;
    border: none;
    color: var(--text-faint);
    font-size: 0.8rem;
    text-align: left;
    cursor: pointer;
    transition: color var(--duration-fast);
  }
  .add.nested {
    padding-left: calc(var(--depth) * 1rem + 2rem);
  }
  .add:hover {
    color: var(--text-secondary);
  }
  /* Importing a Trello board: beside Add project, once the row is pointed at. */
  .import {
    display: flex;
    flex: none;
    align-items: center;
    margin-right: 0.25rem;
    padding: 0.25rem 0.5rem;
    background: none;
    border: none;
    color: var(--text-muted);
    opacity: 0;
    cursor: pointer;
    transition: opacity var(--duration-fast);
  }
  .import:hover {
    color: var(--text-strong);
  }
  .adder:hover .import,
  .import:focus-visible {
    opacity: 1;
  }
  @media (pointer: coarse) {
    .add {
      min-height: var(--hit);
    }
    .import {
      opacity: 1;
    }
  }
</style>
