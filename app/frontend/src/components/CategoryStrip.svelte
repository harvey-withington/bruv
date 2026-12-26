<script lang="ts">
  import { ChevronRight } from 'lucide-svelte'
  import type { CategoryView } from '../lib/api/contract.gen'
  import { drag, draggable, dropZone, type DragItem } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END, type DropTarget } from '../lib/reorder'
  import Icon from './Icon.svelte'

  // A category folded where the columns are side by side: a slim strip
  // with its name on end and how many cards it holds. A press opens it. It
  // is dragged among the columns as they are, and a card dropped on it
  // goes to the end of the category.
  interface Props {
    category: CategoryView
    accepts: (item: DragItem) => boolean
    ondropcard: (item: DragItem, before: DropTarget, copy: boolean) => void
    ontogglefold: () => void
  }
  let { category, accepts, ondropcard, ontogglefold }: Props = $props()

  const zone = $derived(`cards:${category.id}`)
</script>

<section aria-label={category.name} use:draggable={{ kind: 'category', id: category.id, zone: 'categories' }}>
  <div use:dropZone={{ id: zone, accepts, ondrop: (item, _before, copy) => ondropcard(item, DROP_END, copy) }}>
    <button class:target={drag.target?.zone === zone} aria-expanded="false" title={t('category.unfold')} aria-label={t('category.unfold')} onclick={ontogglefold}>
      <ChevronRight size={14} />
      <span class="count">{category.cards.length}</span>
      {#if category.icon}<Icon value={category.icon} size={14} />{/if}
      <span class="name">{category.name}</span>
    </button>
  </div>
</section>

<style>
  section {
    flex: none;
    max-height: 100%;
  }
  button {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    width: 2.5rem;
    min-height: 12rem;
    padding: 0.7rem 0;
    background: var(--bg-surface);
    border: 1px solid transparent;
    border-radius: 10px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      background var(--duration-fast),
      border-color var(--duration-fast);
  }
  button:hover,
  button:focus-visible {
    background: var(--bg-elevated);
  }
  button.target {
    border-color: var(--accent);
  }
  .count {
    padding: 0.1rem 0.4rem;
    background: var(--bg-elevated);
    border-radius: 10px;
    font-size: 0.7rem;
  }
  .name {
    max-height: 18rem;
    overflow: hidden;
    color: var(--text-strong);
    font-size: 0.85rem;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
    writing-mode: vertical-rl;
  }
</style>
