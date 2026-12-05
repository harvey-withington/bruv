<script lang="ts">
  import { Calendar, Check } from 'lucide-svelte'
  import type { CardSummary, CardTypeInfo, ProjectTag } from '../lib/api/contract.gen'
  import { draggable } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { hasTag, tagLook, type TagLook } from '../lib/tags'
  import TagChip from './TagChip.svelte'
  import OfflineMark from './OfflineMark.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // A card on the board. Every tile is the same three rows, so a column
  // reads as a list and no card is bigger than another.
  interface Props {
    card: CardSummary
    /** The category the tile is in: where a drag starts from. */
    categoryId: string
    /** The project's tags, for their colours and icons. */
    tags?: readonly ProjectTag[]
    /** The colour each tag name has across the vault. */
    tagColors?: Readonly<Record<string, string>>
    /** The card's type, when the vault knows it. */
    type?: CardTypeInfo | null
    onopen: () => void
  }
  let { card, categoryId, tags = [], tagColors = {}, type = null, onopen }: Props = $props()

  const MAX_TAGS = 3

  // Tags a Trello import filed by id come first, then the card's own. An
  // imported card names the same tag both ways: it shows once.
  const chips = $derived.by<TagLook[]>(() => {
    const filed = card.project_tag_ids.flatMap((id) => {
      const tag = tags.find((candidate) => candidate.id === id)
      return tag ? [{ name: tag.name, color: tag.color || undefined, icon: tag.icon }] : []
    })
    const own = card.tags.filter((name) => !hasTag(filed.map((chip) => chip.name), name))
    return [...filed, ...own.map((name) => tagLook(name, tags, tagColors))]
  })
  const allDone = $derived(card.checklist_total > 0 && card.checklist_done === card.checklist_total)
</script>

<button class="tile" title={card.title} onclick={onopen} use:draggable={{ kind: 'card', id: card.id, zone: categoryId }}>
  <span class="head">
    <TypeBadge id={card.type} {type} />
    <OfflineMark cardId={card.id} />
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
    {#each chips.slice(0, MAX_TAGS) as chip (chip.name)}
      <TagChip look={chip} />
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
  .foot > :global(.tag-chip) {
    flex: 0 1 auto;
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
  .more {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
</style>
