<script lang="ts">
  import { ChevronRight, Smile, Trash2, Upload } from 'lucide-svelte'
  import type { CardTypeInfo, CategoryView, ProjectTag } from '../lib/api/contract.gen'
  import { devicePreferences } from '../lib/devicePreferences.svelte'
  import { drag, draggable, dropZone, type DragItem } from '../lib/dnd.svelte'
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
  import TypeBadge from './TypeBadge.svelte'

  // One category of a project: its name and description (both edited in
  // place), its icon, the card types it takes, its cards, and the way to
  // add one. The column is dragged by its header; cards are dragged by
  // themselves. It is laid out as 1.0's column (Column.svelte): the name
  // and count, actions that show when the header is pointed at, the
  // description, a bar in the colours of the types it takes, the cards,
  // and Add a card with Import beside it at the foot.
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
  /** The types the category takes, for the bar or the names under its header. */
  const accepted = $derived((category.accepted_types ?? []).map((id) => ({ id, type: cardTypes.find((type) => type.id === id) ?? null })))
</script>

<section class="column" aria-label={category.name} use:draggable={{ kind: 'category', id: category.id, zone: 'categories', disabled: renaming || describing }}>
  <!-- Folded, the header takes the cards dropped on the category, at its end. -->
  <header class:target={folded && drag.target?.zone === `${zone}:folded`} use:dropZone={{ id: `${zone}:folded`, accepts: (item) => folded === true && accepts(item), ondrop: (item, _before, copy) => ondropcard(item, DROP_END, copy) }}>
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
      <span class="actions">
        <button class="icon-btn pick" title={t('category.icon')} aria-label={t('category.icon')} onclick={onicon}><Smile size={13} /></button>
        <OfflineKeepAll cardIds={category.cards.map((card) => card.id)} />
        <AcceptedTypes {cardTypes} accepted={category.accepted_types ?? []} onchange={onaccept} />
        <button class="icon-btn danger" disabled={last} title={t(last ? 'category.delete_last' : 'category.delete')} aria-label={t('category.delete')} onclick={ondelete}><Trash2 size={13} /></button>
      </span>
    {/if}
  </header>

  {#if !folded}
    <div class="about">
      <DescriptionField value={description} label={t('category.description')} placeholder={t('category.description_placeholder')} onsave={ondescribe} onediting={(editing) => (describing = editing)} />
    </div>

    {#if accepted.length > 0 && devicePreferences.typeBadgeDisplay === 'color'}
      <div class="type-bar" aria-hidden="true">
        {#each accepted as entry (entry.id)}
          <span style:--type={entry.type?.color ?? 'var(--text-muted)'}></span>
        {/each}
      </div>
    {:else if accepted.length > 0 && devicePreferences.typeBadgeDisplay === 'text'}
      <div class="type-names">
        {#each accepted as entry (entry.id)}
          <TypeBadge id={entry.id} type={entry.type} />
        {/each}
      </div>
    {/if}

    <div class="cards" use:dropZone={{ id: zone, accepts, ondrop: ondropcard }}>
      {#each category.cards as card (card.id)}
        <DropLine {zone} before={card.id} />
        <CardTile {card} categoryId={category.id} {tags} {tagColors} type={cardTypes.find((type) => type.id === card.type)} onopen={() => onopencard(card.id)} />
      {/each}
      <DropLine {zone} before={DROP_END} />
    </div>

    <footer>
      <button class="add" title={t('category.add_card_hint')} onclick={onaddcard}>{t('category.add_card')}</button>
      <button class="import" disabled={importing} title={t(importing ? 'transfer.importing' : 'transfer.import')} aria-label={t(importing ? 'transfer.importing' : 'transfer.import')} onclick={onimport}>
        {#if importing}<Spinner />{:else}<Upload size={14} />{/if}
      </button>
    </footer>
  {/if}
</section>

<style>
  .column {
    position: relative;
    display: flex;
    flex: none;
    flex-direction: column;
    width: var(--column-width);
    max-height: 100%;
    overflow: hidden;
    background: var(--bg-surface);
    border-radius: 10px;
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.6rem 0.75rem;
    color: var(--text-muted);
  }
  header.target {
    box-shadow: inset 0 0 0 1px var(--accent);
    border-radius: 10px;
  }
  .name {
    flex: 1;
    min-width: 0;
    padding: 0.05rem 0.2rem;
    overflow: hidden;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-strong);
    font-size: 0.85rem;
    font-weight: 600;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .name:hover {
    color: var(--accent);
  }
  .count {
    padding: 0.1rem 0.4rem;
    background: var(--bg-elevated);
    border-radius: 10px;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  /* The actions wait out of sight until the header is pointed at, or one of them has the keyboard. */
  .actions {
    display: flex;
    align-items: center;
  }
  .actions :global(.icon-btn) {
    width: auto;
    height: auto;
    padding: 0.15rem;
    background: none;
    border-radius: 4px;
    color: var(--text-faint);
    opacity: 0;
    transition:
      opacity var(--duration-normal),
      color var(--duration-normal);
  }
  header:hover .actions :global(.icon-btn),
  .actions :global(.icon-btn:focus-visible),
  .actions :global(.icon-btn[aria-expanded='true']) {
    opacity: 1;
  }
  .actions :global(.icon-btn:hover:not(:disabled)) {
    background: none;
    color: var(--accent);
  }
  .actions :global(.icon-btn.pick:hover) {
    color: var(--icon-picker-accent);
  }
  .actions :global(.icon-btn.danger:hover:not(:disabled)) {
    color: var(--danger);
  }
  @media (pointer: coarse) {
    .actions :global(.icon-btn) {
      padding: var(--space-2);
      opacity: 1;
    }
  }
  .chevron {
    display: grid;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .about {
    padding: 0 0.75rem 0.3rem;
  }
  .type-bar {
    display: flex;
    flex: none;
    height: 3px;
    margin: 0 0.5rem 0.3rem;
    overflow: hidden;
    border-radius: 2px;
  }
  .type-bar span {
    flex: 1;
    background: var(--type);
  }
  .type-names {
    display: flex;
    flex-wrap: wrap;
    gap: 0.2rem;
    padding: 0 0.75rem 0.3rem;
  }
  .cards {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.5rem;
    min-height: 40px;
    padding: 0 0.5rem;
    overflow-y: auto;
    scrollbar-gutter: stable;
  }
  footer {
    display: flex;
    align-items: stretch;
    gap: 0.25rem;
    padding: 0.5rem;
  }
  .add,
  .import {
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      background var(--duration-fast),
      color var(--duration-fast);
  }
  .add {
    font-family: var(--font-control);
    flex: 1;
    padding: 0.4rem 0.5rem;
    font-size: 0.85rem;
    text-align: left;
  }
  .import {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0 0.5rem;
  }
  .add:hover,
  .import:hover:not(:disabled) {
    background: var(--bg-elevated);
    color: var(--text-body);
  }
  .import:disabled {
    cursor: default;
  }
</style>
