<script lang="ts">
  import { untrack } from 'svelte'
  import { Accordion } from '../lib/accordion.svelte'
  import type { CategoryCardsFate, CategoryEdit, CategoryView } from '../lib/api/contract.gen'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { dropZone, type DragItem } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END, type DropTarget } from '../lib/reorder'
  import { CardImporter } from '../lib/transfer/importFlow.svelte'
  import { uniqueName } from '../lib/treeOps'
  import type { VaultStore } from '../lib/vault.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import CategoryColumn from './CategoryColumn.svelte'
  import CategoryStrip from './CategoryStrip.svelte'
  import DeleteCategoryDialog from './DeleteCategoryDialog.svelte'
  import DropLine from './DropLine.svelte'
  import FoldToolbar from './FoldToolbar.svelte'
  import IconPicker from './IconPicker.svelte'
  import ImportConfirmDialog from './ImportConfirmDialog.svelte'
  import LoadError from './LoadError.svelte'

  // The project on show: its categories side by side (stacked on a
  // phone), each with its cards; only the cards the top bar's search
  // leaves, while there is one. Categories fold, to a strip or, on a
  // phone, their header: many at once, or one at a time. What is
  // folded is kept on the device. A search opens them all, so nothing it
  // found is out of sight.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
  }
  let { vault, onopencard }: Props = $props()

  const phone = $derived(viewport.layout === 'phone')
  const folds = new Accordion({ modeKey: 'bruv-board-fold-mode', mode: 'multi', startsOpen: true, foldedKey: 'bruv-board-folded' })
  const ids = $derived(vault.view?.categories.map((category) => category.id) ?? [])
  let renaming = $state<{ id: string; fresh: boolean } | null>(null)
  /** The category being deleted, while its cards' fate is asked. */
  let deletingId = $state<string | null>(null)
  const deleting = $derived(vault.view?.categories.find((category) => category.id === deletingId))
  /** The category whose icon is being chosen. */
  let picking = $state<{ id: string; icon: string } | null>(null)
  /** Importing a card file into a category: what is under way, and what it is asking. */
  const importer = new CardImporter()

  const update = (id: string, edit: CategoryEdit) => void vault.attempt('error.save', (api) => api.updateCategory(id, edit))

  // One at a time holds for a project opened, or a category added elsewhere, since.
  $effect(() => {
    const shown = ids
    untrack(() => folds.settle(shown))
  })

  // A card may land in a category unless the category names the types it
  // takes and the card's isn't one. A card with no type goes anywhere.
  function accepts(category: CategoryView) {
    return (item: DragItem): boolean => {
      if (item.kind !== 'card') return false
      const allowed = category.accepted_types ?? []
      if (allowed.length === 0) return true
      const type = vault.category(item.zone ?? '')?.cards.find((card) => card.id === item.id)?.type
      return !type || allowed.includes(type)
    }
  }

  async function addCategory(): Promise<void> {
    const view = vault.view
    if (!view) return
    const name = uniqueName(t('category.new'), view.categories.map((category) => category.name))
    const created = await vault.attempt('error.create', (api) => api.createCategory(view.project.id, name))
    if (!created) return
    await vault.retryProject()
    folds.open(created.id, ids)
    renaming = { id: created.id, fresh: true }
  }

  function rename(id: string, name: string): void {
    renaming = null
    if (name) void vault.attempt('error.rename', (api) => api.updateCategory(id, { name }))
  }

  // Escape while naming a category just created means it was not wanted;
  // leaving its name as it is keeps it.
  function cancelRename(id: string, escaped: boolean): void {
    const fresh = renaming?.id === id && renaming.fresh
    renaming = null
    if (fresh && escaped) void vault.attempt('error.delete', (api) => api.deleteCategory(id, {}))
  }

  // An empty category just asks; one with cards asks what becomes of them.
  async function remove(category: CategoryView): Promise<void> {
    if (category.cards.length > 0) {
      deletingId = category.id
      return
    }
    const sure = await askConfirm({ title: t('category.delete_title'), message: t('category.delete_empty', { name: category.name }), confirmLabel: t('common.delete') })
    if (sure) removeWith(category.id, {})
  }

  function removeWith(id: string, fate: CategoryCardsFate): void {
    deletingId = null
    void vault.attempt('error.delete', (api) => api.deleteCategory(id, fate))
  }

  // The card a file made opens, as one just added does.
  async function importCard(category: CategoryView): Promise<void> {
    const id = await importer.run(vault, category)
    if (id) openFrom(category.id, id)
  }

  /** Opens a card, remembering the column it was opened from. */
  function openFrom(categoryId: string, cardId: string): void {
    vault.openedFrom = { cardId, categoryId }
    onopencard(cardId)
  }

  async function addCard(category: CategoryView): Promise<void> {
    const only = category.accepted_types?.length === 1 ? category.accepted_types[0] : undefined
    const card = await vault.attempt('error.create', (api) => api.createCard({ title: t('card.new'), category_id: category.id, type: only }))
    if (!card) return
    vault.freshCardId = card.id
    openFrom(category.id, card.id)
  }
</script>

{#if vault.viewState === 'idle'}
  <p class="note">{t('board.none')}</p>
{:else if vault.viewState === 'loading'}
  <p class="note">{t('common.loading')}</p>
{:else if vault.viewState === 'error' || !vault.view}
  <LoadError message={t('board.error', { error: vault.viewError })} onretry={() => void vault.retryProject()} />
{:else}
  {@const view = vault.view}
  {@const context = { cardTypes: vault.cardTypes, tags: view.tags }}
  <div class="stage" class:phone>
    {#if ids.length > 1}
      <div class="tools">
        <FoldToolbar
          label={t('board.folds')}
          expandLabel={t('tree.expand_all')}
          collapseLabel={t('tree.collapse_all')}
          single={folds.single}
          modeLabel={t('tree.mode_single')}
          modeHint={t(folds.single ? 'tree.mode_single_hint' : 'tree.mode_multi_hint')}
          onexpand={() => folds.expandAll(ids)}
          oncollapse={() => folds.collapseAll(ids)}
          ontogglemode={() => folds.toggleMode(ids)}
        />
      </div>
    {/if}
    <div class="board" class:phone use:dropZone={{ id: 'categories', axis: phone ? 'y' : 'x', accepts: (item) => item.kind === 'category', ondrop: (item, before) => void vault.placeCategory(item.id, before) }}>
      {#each view.categories as category (category.id)}
        {@const open = boardFilter.active || folds.isOpen(category.id)}
        {@const dropCard = (item: DragItem, before: DropTarget, copy: boolean) => void vault.placeCard(item.id, item.zone ?? '', category.id, before, copy)}
        <DropLine zone="categories" before={category.id} axis={phone ? 'y' : 'x'} />
        {#if !open && !phone}
          <CategoryStrip {category} accepts={accepts(category)} ondropcard={dropCard} ontogglefold={() => folds.open(category.id, ids)} />
        {:else}
          <CategoryColumn
            category={boardFilter.active ? { ...category, cards: category.cards.filter((card) => boardFilter.matches(card, context)) } : category}
            total={category.cards.length}
            tags={view.tags}
            tagColors={vault.tagColors}
            cardTypes={vault.cardTypes}
            renaming={renaming?.id === category.id}
            folded={boardFilter.active ? undefined : !open}
            accepts={accepts(category)}
            onstartrename={() => (renaming = { id: category.id, fresh: false })}
            onrename={(name) => rename(category.id, name)}
            oncancelrename={(escaped) => cancelRename(category.id, escaped)}
            ondescribe={(description) => update(category.id, { description })}
            onaccept={(accepted_types) => update(category.id, { accepted_types })}
            onicon={() => (picking = { id: category.id, icon: category.icon ?? '' })}
            ondelete={() => void remove(category)}
            last={view.categories.length === 1}
            importing={importer.busyCategoryId === category.id}
            onimport={() => void importCard(category)}
            onaddcard={() => void addCard(category)}
            onopencard={(cardId) => openFrom(category.id, cardId)}
            ondropcard={dropCard}
            ontogglefold={() => folds.toggle(category.id, ids)}
          />
        {/if}
      {/each}
      <DropLine zone="categories" before={DROP_END} axis={phone ? 'y' : 'x'} />
      <button class="add" title={t('board.add_category_hint')} onclick={() => void addCategory()}>
        {t(view.categories.length === 0 ? 'board.add_first_category' : 'board.add_category')}
      </button>
    </div>
  </div>
{/if}

{#if deleting}
  <DeleteCategoryDialog category={deleting} others={vault.view?.categories.filter((category) => category.id !== deleting.id) ?? []} ondelete={(fate) => removeWith(deleting.id, fate)} onclose={() => (deletingId = null)} />
{/if}

{#if importer.question}
  <ImportConfirmDialog {...importer.question} />
{/if}

{#if picking}
  {@const target = picking}
  <IconPicker value={target.icon} onapply={(icon) => update(target.id, { icon })} onclose={() => (picking = null)} />
{/if}

<style>
  .note {
    display: grid;
    place-content: center;
    height: 100%;
    margin: 0;
    padding: var(--space-6);
    color: var(--text-muted);
    text-align: center;
  }
  .stage {
    position: relative;
    height: 100%;
  }
  .stage.phone {
    height: auto;
  }
  /* The fold controls, in the room above the columns. */
  .tools {
    position: absolute;
    top: 0.75rem;
    right: 0;
    left: 0;
    height: 0;
  }
  .board {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    height: 100%;
    padding: 1.5rem 1rem 1rem;
    overflow-x: auto;
    overflow-y: hidden;
  }
  .board.phone {
    --column-width: 100%;
    flex-direction: column;
    align-items: stretch;
    height: auto;
    padding: 2rem var(--space-3) var(--space-3);
    overflow-x: visible;
  }
  .add {
    font-family: var(--font-control);
    flex: none;
    width: var(--column-width);
    padding: 0.6rem 0.75rem;
    background: var(--bg-subtle);
    border: none;
    border-radius: 10px;
    color: var(--text-secondary);
    font-size: 0.85rem;
    text-align: left;
    cursor: pointer;
    transition: background var(--duration-normal);
  }
  .add:hover {
    background: var(--bg-subtle-hover);
  }
</style>
