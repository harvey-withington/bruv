<script lang="ts">
  import { Clock, Copy, GripVertical, Pencil, Trash2 } from 'lucide-svelte'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, type DropTarget } from '../../lib/reorder'
  import { contentType } from '../../lib/slides/contentTypes'
  import { slideLabel, type DeckSlide } from '../../lib/slides/deck'
  import type { VaultStore } from '../../lib/vault.svelte'
  import DropLine from '../DropLine.svelte'

  // A deck's slides in order. A row's number puts that slide up; its
  // name opens it to edit; its grip moves it.
  interface Props {
    vault: VaultStore
    /** The deck's block, which names the list for drag and drop. */
    blockId: string
    slides: readonly DeckSlide[]
    /** The index of the slide that is up. */
    current: number
    onshow: (index: number) => void
    onedit: (slide: DeckSlide) => void
    onduplicate: (slide: DeckSlide) => void
    ondelete: (slide: DeckSlide, name: string) => void
    onmove: (id: string, before: DropTarget) => void
  }
  let { vault, blockId, slides, current, onshow, onedit, onduplicate, ondelete, onmove }: Props = $props()

  const zone = $derived(`slides:${blockId}`)
  const accepts = (item: DragItem): boolean => item.kind === 'slide' && item.zone === zone

  const typeName = (slide: DeckSlide): string => (contentType(slide.contentTypeId) ? t(`slide.type.${slide.contentTypeId}`) : slide.contentTypeId)
  // A slide that shows a card is called what the card is called now, unless it was given a name of its own.
  const name = (slide: DeckSlide): string => slideLabel(slide, slide.cardId ? vault.labels.get(slide.cardId)?.title : undefined) ?? typeName(slide)
</script>

<ol use:dropZone={{ id: zone, accepts, ondrop: (item, before) => onmove(item.id, before) }}>
  {#each slides as slide, index (slide.id)}
    {@const called = name(slide)}
    <DropLine {zone} before={slide.id} />
    <li class:current={index === current} use:draggable={{ kind: 'slide', id: slide.id, zone, handle: '.grip' }}>
      <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
      <button class="number" aria-current={index === current ? 'true' : undefined} title={t('slide.list.show', { number: index + 1 })} aria-label={t('slide.list.show', { number: index + 1 })} onclick={() => onshow(index)}>{index + 1}</button>
      <button class="open" title={t('slide.list.edit')} onclick={() => onedit(slide)}>
        {#if slide.thumbnail}<img src={slide.thumbnail} alt="" />{/if}
        <span class="name">{called}</span>
        <span class="type">{typeName(slide)}</span>
        {#if slide.durationSec}<span class="duration"><Clock size={10} />{t('slide.list.seconds', { count: slide.durationSec })}</span>{/if}
      </button>
      <button class="icon-btn small" title={t('slide.list.edit')} aria-label={t('slide.list.edit_named', { name: called })} onclick={() => onedit(slide)}><Pencil size={13} /></button>
      <button class="icon-btn small" title={t('slide.list.duplicate')} aria-label={t('slide.list.duplicate_named', { name: called })} onclick={() => onduplicate(slide)}><Copy size={13} /></button>
      <button class="icon-btn small danger" title={t('common.delete')} aria-label={t('slide.list.delete_named', { name: called })} onclick={() => ondelete(slide, called)}><Trash2 size={13} /></button>
    </li>
  {/each}
  <DropLine {zone} before={DROP_END} />
</ol>

<style>
  ol {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin: 0 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
    border-radius: var(--radius-sm);
  }
  li:hover {
    background: var(--bg-subtle);
  }
  li.current {
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }
  .number {
    flex: none;
    min-width: 1.75rem;
    height: 1.75rem;
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
    font-variant-numeric: tabular-nums;
    cursor: pointer;
  }
  .number:hover {
    border-color: var(--accent);
  }
  .number[aria-current] {
    background: var(--accent);
    color: var(--on-color);
  }
  .open {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1);
    background: none;
    border: 0;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }
  img {
    flex: none;
    width: 2.5rem;
    height: 1.5rem;
    border-radius: 2px;
    object-fit: cover;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .type,
  .duration {
    flex: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .duration {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }
  @media (max-width: 600px) {
    .type {
      display: none;
    }
  }
</style>
