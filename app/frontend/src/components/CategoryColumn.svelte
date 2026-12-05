<script lang="ts">
  import { ChevronRight, Plus, Smile, Trash2, Upload } from 'lucide-svelte'
  import type { CardTypeInfo, CategoryView, ProjectTag } from '../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END, type DropTarget } from '../lib/reorder'
  import AcceptedTypes from './AcceptedTypes.svelte'
  import CardTile from './CardTile.svelte'
  import DescriptionField from './DescriptionField.svelte'
  import DropLine from './DropLine.svelte'
  import Icon from './Icon.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import OfflineKeepAll from './OfflineKeepAll.svelte'
  import Spinner from './Spinner.svelte'

  // One category of a project: its name and description (both edited in
  // place), its icon, the card types it takes, its cards, and the way to
  // add one. The column is dragged by
  // its header; cards are dragged by themselves.
  interface Props {
    category: CategoryView
    /** How many cards the category holds when `category.cards` is only those a search left. */
    total?: number
    tags?: readonly ProjectTag[]
    tagColors?: Readonly<Record<string, string>>
    cardTypes?: readonly CardTypeInfo[]
    /** Show the name as an editor (a category just created starts so). */
    renaming?: boolean
    /** Fold the cards away; undefined where columns do not fold. */
    folded?: boolean
    /** Whether a dragged card may land here. */
    accepts: (item: DragItem) => boolean
    onrename: (name: string) => void
    /** `escaped`: by Escape, not by leaving the name as it was. */
    oncancelrename: (escaped: boolean) => void
    onstartrename: () => void
    ondescribe: (description: string) => void
    onaccept: (types: string[]) => void
    onicon: () => void
    ondelete: () => void
    /** The project's only category: it can't be deleted. */
    last?: boolean
    /** Import a card from a file into this category. */
    onimport: () => void
    /** A card is being imported into this category. */
    importing?: boolean
    onaddcard: () => void
    onopencard: (cardId: string) => void
    ondropcard: (item: DragItem, before: DropTarget, copy: boolean) => void
    ontogglefold?: () => void
  }
  let { category, total, tags = [], tagColors = {}, cardTypes = [], renaming = false, folded, accepts, onrename, oncancelrename, onstartrename, ondescribe, onaccept, onicon, ondelete, last = false, onimport, importing = false, onaddcard, onopencard, ondropcard, ontogglefold }: Props = $props()

  let describing = $state(false)
  const zone = $derived(`cards:${category.id}`)
  const description = $derived(category.description ?? '')
</script>

<section class="column" aria-label={category.name} use:draggable={{ kind: 'category', id: category.id, zone: 'categories', disabled: renaming || describing }}>
  <header>
    {#if folded !== undefined}
      <button class="icon-btn" aria-expanded={!folded} title={t(folded ? 'category.unfold' : 'category.fold')} aria-label={t(folded ? 'category.unfold' : 'category.fold')} onclick={ontogglefold}>
        <span class="chevron" class:open={!folded}><ChevronRight size={14} /></span>
      </button>
    {/if}
    {#if category.icon}<Icon value={category.icon} size={14} />{/if}
    {#if renaming}
      <InlineEdit value={category.name} label={t('category.name')} oncommit={onrename} oncancel={oncancelrename} />
    {:else}
      <button class="name" title={t('category.rename')} onclick={onstartrename}>{category.name}</button>
      <span class="count" title={t('category.count', { count: total ?? category.cards.length })}>{total === undefined || total === category.cards.length ? category.cards.length : t('category.count_of', { shown: category.cards.length, count: total })}</span>
      <AcceptedTypes {cardTypes} accepted={category.accepted_types ?? []} onchange={onaccept} />
      <button class="icon-btn" title={t('category.icon')} aria-label={t('category.icon')} onclick={onicon}><Smile size={14} /></button>
      <OfflineKeepAll cardIds={category.cards.map((card) => card.id)} />
      <button class="icon-btn" disabled={importing} title={t(importing ? 'transfer.importing' : 'transfer.import')} aria-label={t(importing ? 'transfer.importing' : 'transfer.import')} onclick={onimport}>
        {#if importing}<Spinner />{:else}<Upload size={14} />{/if}
      </button>
      <button class="icon-btn danger" disabled={last} title={t(last ? 'category.delete_last' : 'category.delete')} aria-label={t('category.delete')} onclick={ondelete}><Trash2 size={14} /></button>
    {/if}
  </header>

  {#if !folded}
    <DescriptionField value={description} label={t('category.description')} placeholder={t('category.description_placeholder')} onsave={ondescribe} onediting={(editing) => (describing = editing)} />

    <div class="cards" use:dropZone={{ id: zone, accepts, ondrop: ondropcard }}>
      {#each category.cards as card (card.id)}
        <DropLine {zone} before={card.id} />
        <CardTile {card} categoryId={category.id} {tags} {tagColors} type={cardTypes.find((type) => type.id === card.type)} onopen={() => onopencard(card.id)} />
      {/each}
      <DropLine {zone} before={DROP_END} />
    </div>

    <button class="add" title={t('category.add_card_hint')} onclick={onaddcard}><Plus size={14} />{t('category.add_card')}</button>
  {/if}
</section>

<style>
  .column {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: var(--space-2);
    width: var(--column-width);
    max-height: 100%;
    padding: var(--space-2);
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .name {
    flex: 1;
    min-width: 0;
    min-height: var(--hit);
    padding: 0 var(--space-1);
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-strong);
    font-weight: 600;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: inherit;
  }
  .count {
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: 999px;
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .chevron {
    display: grid;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .cards {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--space-2);
    min-height: 40px;
    overflow-y: auto;
    scrollbar-gutter: stable;
  }
  .add {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    padding: 0 var(--space-2);
    background: none;
    border: none;
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    text-align: left;
    cursor: pointer;
  }
  .add:hover {
    background: var(--bg-hover);
    color: var(--text-body);
  }
</style>
