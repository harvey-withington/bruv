<script lang="ts">
  import { Calendar } from 'lucide-svelte'
  import type { CardSummary, CardTypeInfo, ProjectTag } from '../lib/api/contract.gen'
  import { draggable } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { hasTag, tagLook, type TagLook } from '../lib/tags'
  import TagChip from './TagChip.svelte'
  import OfflineMark from './OfflineMark.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // A card on the board, as in 1.0: its type and due date, its title on
  // one line, then its checklist count and up to three tags.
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
    <span class="start">
      <TypeBadge id={card.type} {type} />
      <OfflineMark cardId={card.id} />
    </span>
    {#if card.due_date}
      <span class="due"><Calendar size={11} />{card.due_date.slice(0, 10)}</span>
    {/if}
  </span>
  <span class="title">{card.title}</span>
  <span class="foot">
    {#if card.checklist_total > 0}
      <span class="checks" class:done={allDone} title={t('card.checklist_progress', { done: card.checklist_done, total: card.checklist_total })}>
        {t('card.checklist_count', { done: card.checklist_done, total: card.checklist_total })}
      </span>
    {/if}
    {#if chips.length > 0}
      <span class="tags">
        {#each chips.slice(0, MAX_TAGS) as chip (chip.name)}
          <TagChip look={chip} />
        {/each}
        {#if chips.length > MAX_TAGS}
          <span class="more">{t('card.more_tags', { count: chips.length - MAX_TAGS })}</span>
        {/if}
      </span>
    {/if}
  </span>
</button>

<style>
  /* 1.0's card tile, value for value (CardItem.svelte). */
  .tile {
    font-family: var(--font-control);
    display: flex;
    flex: none;
    flex-direction: column;
    gap: 0.35rem;
    width: 100%;
    padding: 0.6rem 0.75rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 8px;
    text-align: left;
    transition:
      border-color var(--duration-normal) var(--ease-out),
      box-shadow var(--duration-normal) var(--ease-out),
      opacity var(--duration-normal);
  }
  .tile:hover {
    border-color: var(--border-hover);
    box-shadow:
      0 2px 8px var(--shadow),
      0 0 0 1px var(--border-hover);
  }
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
  }
  .start {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    min-width: 0;
  }
  .due {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    color: var(--text-secondary);
    font-size: 0.7rem;
  }
  .title {
    overflow: hidden;
    color: var(--text-strong);
    font-size: 0.85rem;
    font-weight: 400;
    line-height: 1.3;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    min-height: 1.25rem;
  }
  .checks {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .checks.done {
    color: var(--success);
  }
  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem;
    min-width: 0;
  }
  .more {
    padding: 0.05rem 0.35rem;
    color: var(--text-muted);
    font-size: 0.6rem;
  }
</style>
