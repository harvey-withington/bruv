<script lang="ts">
  import { Clock, Copy, GripVertical, Pencil, Presentation, Trash2 } from 'lucide-svelte'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, type DropTarget } from '../../lib/reorder'
  import { contentType } from '../../lib/slides/contentTypes'
  import { slideLabel, type DeckSlide } from '../../lib/slides/deck'
  import type { VaultStore } from '../../lib/vault.svelte'
  import DropLine from '../DropLine.svelte'

  // A deck's slides in order, as 1.0's rows: thumbnail, name, kind and
  // seconds, with edit, duplicate and delete on hover. A row's grip moves
  // it; its number (2.0's) puts that slide up.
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

<ol class="slide-list" use:dropZone={{ id: zone, accepts, ondrop: (item, before) => onmove(item.id, before) }}>
  {#each slides as slide, index (slide.id)}
    {@const called = name(slide)}
    <DropLine {zone} before={slide.id} />
    <li class="slide-row" class:current={index === current} use:draggable={{ kind: 'slide', id: slide.id, zone, handle: '.grip' }}>
      <span class="grip" title={t('slide.list.reorder')} aria-label={t('slide.list.reorder')}><GripVertical size={14} /></span>
      <button class="number" aria-current={index === current ? 'true' : undefined} title={t('slide.list.show', { number: index + 1 })} aria-label={t('slide.list.show', { number: index + 1 })} onclick={() => onshow(index)}>{index + 1}</button>
      <button class="slide-open" title={t('slide.list.edit')} onclick={() => onedit(slide)}>
        <span class="thumb">{#if slide.thumbnail}<img src={slide.thumbnail} alt="" />{:else}<Presentation size={16} />{/if}</span>
        <span class="slide-title">{called}</span>
        <span class="ct-badge">{typeName(slide)}</span>
        {#if slide.durationSec}<span class="duration"><Clock size={10} /> {t('slide.list.seconds', { count: slide.durationSec })}</span>{/if}
      </button>
      <span class="slide-actions">
        <button class="icon-btn" title={t('slide.list.edit')} aria-label={t('slide.list.edit_named', { name: called })} onclick={() => onedit(slide)}><Pencil size={13} /></button>
        <button class="icon-btn" title={t('slide.list.duplicate')} aria-label={t('slide.list.duplicate_named', { name: called })} onclick={() => onduplicate(slide)}><Copy size={13} /></button>
        <button class="icon-btn danger" title={t('common.delete')} aria-label={t('slide.list.delete_named', { name: called })} onclick={() => ondelete(slide, called)}><Trash2 size={13} /></button>
      </span>
    </li>
  {/each}
  <DropLine {zone} before={DROP_END} />
</ol>

<style>
  .slide-list {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .slide-row {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: var(--space-1) 6px;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .slide-row.current {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 6%, var(--bg-base));
  }
  /* The grip and the row's buttons show on hover, as 1.0's; always on touch. */
  .grip,
  .slide-actions {
    opacity: 0;
    transition: opacity var(--duration-fast) var(--ease-out);
  }
  .grip {
    width: auto;
    min-height: 0;
  }
  .slide-row:hover .grip,
  .slide-row:hover .slide-actions,
  .slide-row:focus-within .slide-actions {
    opacity: 1;
  }
  @media (pointer: coarse) {
    .grip,
    .slide-actions {
      opacity: 1;
    }
  }
  .number {
    flex: none;
    min-width: 1.5rem;
    padding: 1px var(--space-1);
    background: none;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
    cursor: pointer;
  }
  .number:hover {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .number[aria-current] {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .slide-open {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: 2px;
    background: none;
    border: none;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .thumb {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    overflow: hidden;
    background: var(--bg-elevated);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
  }
  .thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .slide-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ct-badge {
    flex: none;
    padding: 1px 6px;
    background: var(--bg-elevated);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: 10px;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }
  .duration {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 2px;
    color: var(--text-muted);
    font-size: 10px;
  }
  .slide-actions {
    display: flex;
    flex: none;
    gap: 2px;
  }
  .slide-actions .icon-btn {
    width: auto;
    height: auto;
    padding: 3px;
  }
</style>
