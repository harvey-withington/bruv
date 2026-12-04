<script lang="ts">
  import { Calendar, Check } from 'lucide-svelte'
  import type { CardSummary, ProjectTag } from '../lib/api/contract.gen'
  import { draggable } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import Icon from './Icon.svelte'

  // A card on the board. Every tile is the same three rows, so a column
  // reads as a list and no card is bigger than another.
  interface Props {
    card: CardSummary
    /** The category the tile is in: where a drag starts from. */
    categoryId: string
    /** The project's tags, for their colours and icons. */
    tags?: readonly ProjectTag[]
    onopen: () => void
  }
  let { card, categoryId, tags = [], onopen }: Props = $props()

  const MAX_TAGS = 3

  interface Chip {
    key: string
    name: string
    color?: string
    icon?: string
  }
  const chips = $derived<Chip[]>([
    ...card.project_tag_ids.flatMap((id) => {
      const tag = tags.find((candidate) => candidate.id === id)
      return tag ? [{ key: `p:${id}`, name: tag.name, color: tag.color, icon: tag.icon }] : []
    }),
    ...card.tags.map((name) => ({ key: `t:${name}`, name })),
  ])
  const allDone = $derived(card.checklist_total > 0 && card.checklist_done === card.checklist_total)
</script>

<button class="tile" title={card.title} onclick={onopen} use:draggable={{ kind: 'card', id: card.id, zone: categoryId }}>
  <span class="head">
    <span class="type">{card.type || t('card.no_type')}</span>
    {#if card.due_date}
      <span class="due"><Calendar size={11} />{card.due_date.slice(0, 10)}</span>
    {/if}
  </span>
  <span class="title">{card.title}</span>
  <span class="foot">
    {#if card.checklist_total > 0}
      <span class="checks" class:done={allDone} title={t('card.checklist_progress', { done: card.checklist_done, total: card.checklist_total })}>
        <Check size={11} />{card.checklist_done}/{card.checklist_total}
      </span>
    {/if}
    {#each chips.slice(0, MAX_TAGS) as chip (chip.key)}
      <span class="tag" class:colored={chip.color} style:--tag={chip.color}>
        {#if chip.icon}<Icon value={chip.icon} size={10} />{/if}{chip.name}
      </span>
    {/each}
    {#if chips.length > MAX_TAGS}
      <span class="more">{t('card.more_tags', { count: chips.length - MAX_TAGS })}</span>
    {/if}
  </span>
</button>

<style>
  .tile {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: var(--space-1);
    width: 100%;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    text-align: left;
  }
  .tile:hover {
    border-color: var(--border-hover);
    box-shadow: 0 2px 8px var(--shadow);
  }
  .head,
  .foot {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 1.25rem;
    font-size: var(--text-sm);
  }
  .head {
    justify-content: space-between;
  }
  /* One line, always: a tile never grows with what is on it. */
  .foot {
    overflow: hidden;
    white-space: nowrap;
  }
  .foot > * {
    flex: none;
  }
  .foot > .tag {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .type {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: 0.65rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .due,
  .checks {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    color: var(--text-secondary);
  }
  .checks.done {
    color: var(--success);
  }
  .title {
    overflow: hidden;
    color: var(--text-primary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tag {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: 0.7rem;
  }
  .tag.colored {
    background: var(--tag);
    color: var(--on-color);
  }
  .more {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
</style>
