<script lang="ts">
  import { ExternalLink, Trash2 } from 'lucide-svelte'
  import { asMedia, newId, type MediaItem } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { canOpen, isVideo, mediaKind } from '../../lib/url'
  import AddRow from '../AddRow.svelte'
  import DraftField from '../DraftField.svelte'
  import type { BlockEditorProps } from './types'

  // Images and videos, each by its address, with a caption. An image is
  // shown small until it is pressed; one is shown whole at a time.
  let { block, onchange }: BlockEditorProps = $props()

  let expanded = $state<string | null>(null)
  const items = $derived(asMedia(block.value))

  const save = (value: MediaItem[]) => onchange({ value })
  const add = (url: string) => save([...items, { id: newId('med'), url, mime: mediaKind(url) }])
  const caption = (id: string, text: string) => save(items.map((item) => (item.id === id ? { ...item, caption: text || undefined } : item)))
</script>

{#if items.length === 0}
  <p class="empty-note">{t('block.media.empty')}</p>
{/if}

<ul>
  {#each items as item (item.id)}
    <li>
      {#if isVideo(item.url, item.mime)}
        <video controls preload="metadata" src={item.url} aria-label={item.caption || t('block.media.video')}><track kind="captions" /></video>
      {:else}
        <button class="frame" class:expanded={expanded === item.id} aria-expanded={expanded === item.id} title={t(expanded === item.id ? 'block.media.shrink' : 'block.media.expand')} aria-label={t(expanded === item.id ? 'block.media.shrink' : 'block.media.expand')} onclick={() => (expanded = expanded === item.id ? null : item.id)}>
          <img src={item.url} alt={item.caption || t('block.media.image')} loading="lazy" />
        </button>
      {/if}
      <div class="row">
        <DraftField value={item.caption ?? ''} label={t('block.media.caption')} placeholder={t('block.media.caption_placeholder')} oncommit={(text) => caption(item.id, text)} />
        {#if canOpen(item.url)}
          <a class="icon-btn small" href={item.url} target="_blank" rel="noopener noreferrer" title={t('block.media.open')} aria-label={t('block.media.open')}><ExternalLink size={14} /></a>
        {/if}
        <button class="icon-btn small danger" title={t('block.media.remove')} aria-label={t('block.media.remove')} onclick={() => save(items.filter((other) => other.id !== item.id))}><Trash2 size={14} /></button>
      </div>
    </li>
  {/each}
</ul>

<AddRow label={t('block.media.add')} placeholder={t('block.media.placeholder')} onadd={add} singleLine />

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: var(--space-1) 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-2);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  .frame {
    display: grid;
    place-items: center;
    padding: 0;
    background: none;
    border: none;
    cursor: zoom-in;
  }
  .frame.expanded {
    cursor: zoom-out;
  }
  img,
  video {
    max-width: 100%;
    max-height: 200px;
    object-fit: contain;
    border-radius: var(--radius-sm);
  }
  .expanded img {
    max-height: none;
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }
</style>
