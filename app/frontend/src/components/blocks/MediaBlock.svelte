<script lang="ts">
  import { ExternalLink, Trash2 } from 'lucide-svelte'
  import { asMedia, newId, type MediaItem } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { parseAttachmentRef } from '../../lib/transfer/attachmentRefs'
  import { canOpen, isVideo, mediaKind } from '../../lib/url'
  import AddRow from '../AddRow.svelte'
  import DraftField from '../DraftField.svelte'
  import MediaUpload from './MediaUpload.svelte'
  import type { BlockEditorProps, BlockHost, UploadedFile } from './types'

  // 1.0's media block: images and videos, uploaded (as the card's
  // attachments) or each by its address, in a frame
  // with its caption under it. An image is shown small until it is
  // pressed; one is shown whole at a time. An attachment (`attachment:`)
  // is fetched for showing.
  interface Props extends BlockEditorProps {
    /** The card the block is on. Left out in a template. */
    host?: BlockHost
  }
  let { block, onchange, host }: Props = $props()

  let expanded = $state<string | null>(null)
  const items = $derived(asMedia(block.value))

  const save = (value: MediaItem[]) => onchange({ value })
  const add = (url: string) => save([...items, { id: newId('med'), url, mime: mediaKind(url) }])
  const uploaded = (uploads: UploadedFile[]) => save([...items, ...uploads.map((upload) => ({ id: newId('med'), url: upload.ref, mime: upload.mime || 'image' }))])
  const caption = (id: string, text: string) => save(items.map((item) => (item.id === id ? { ...item, caption: text || undefined } : item)))
  const shownAt = (url: string) => (host && parseAttachmentRef(url) ? host.vault.stage.mediaUrl(url) : url)
</script>

{#if items.length === 0}
  <p class="empty">{t('block.media.empty')}</p>
{:else}
  <ul>
    {#each items as item (item.id)}
      {@const src = shownAt(item.url)}
      <li>
        {#if isVideo(item.url, item.mime)}
          <div class="preview">
            <video controls preload="metadata" {src} aria-label={item.caption || t('block.media.video')}><track kind="captions" /></video>
          </div>
        {:else}
          <button class="preview" class:expanded={expanded === item.id} aria-expanded={expanded === item.id} aria-label={t(expanded === item.id ? 'block.media.shrink' : 'block.media.expand')} onclick={() => (expanded = expanded === item.id ? null : item.id)}>
            <img {src} alt={item.caption || t('block.media.image')} loading="lazy" />
          </button>
        {/if}
        <div class="meta">
          <span class="caption">
            <DraftField value={item.caption ?? ''} label={t('block.media.caption')} placeholder={t('block.media.caption_placeholder')} oncommit={(text) => caption(item.id, text)} />
          </span>
          <span class="actions">
            {#if src && canOpen(src)}
              <a class="act" href={src} target="_blank" rel="noopener noreferrer" title={t('block.media.open')} aria-label={t('block.media.open')}><ExternalLink size={12} /></a>
            {/if}
            <button class="act danger" title={t('block.media.remove')} aria-label={t('block.media.remove')} onclick={() => save(items.filter((other) => other.id !== item.id))}><Trash2 size={12} /></button>
          </span>
        </div>
      </li>
    {/each}
  </ul>
{/if}

<div class="add">
  <MediaUpload {host} accept="image/*,video/*" multiple hint={t('block.media.upload')} onuploaded={uploaded} />
  <AddRow label={t('block.media.add')} placeholder={t('block.media.placeholder')} onadd={add} singleLine />
</div>

<style>
  .empty {
    margin: 0;
    padding: 0.5rem 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-style: italic;
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    overflow: hidden;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .preview {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    max-height: 200px;
    overflow: hidden;
    padding: 0;
    background: none;
    border: none;
    cursor: pointer;
    transition: max-height var(--duration-moderate) ease;
  }
  .preview.expanded {
    max-height: none;
  }
  img,
  video {
    display: block;
    max-width: 100%;
    max-height: 200px;
    object-fit: contain;
  }
  .expanded img {
    max-height: none;
  }
  .meta {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.25rem 0.4rem;
  }
  /* 1.0's caption: a bare field that shows its edge only while typed in. */
  .caption {
    display: flex;
    flex: 1;
    min-width: 0;
  }
  .caption :global(.field) {
    min-height: 0;
    padding: 0.15rem 0.3rem;
    background: none;
    border: 1px solid transparent;
    border-radius: 3px;
    color: var(--text-body);
    font-size: 0.75rem;
  }
  .caption :global(.field:focus) {
    border-color: var(--accent);
  }
  .caption :global(.field::placeholder) {
    color: var(--text-faint);
    font-style: italic;
  }
  .actions {
    display: flex;
    flex-shrink: 0;
    gap: 0.15rem;
  }
  .act {
    display: flex;
    align-items: center;
    padding: 0.15rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    line-height: 1;
    text-decoration: none;
    cursor: pointer;
  }
  .act:hover {
    color: var(--text-primary);
  }
  .act.danger:hover {
    background: var(--danger-hover-bg);
    color: var(--danger-light);
  }
  /* 1.0's add row. */
  .add {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    margin-top: 0.4rem;
  }
  .add :global(.add-row) {
    gap: 0.4rem;
  }
  .add :global(.field) {
    flex: 1;
    min-height: 0;
    padding: 0.3rem 0.5rem;
    background: var(--bg-elevated);
    border-radius: 4px;
    font-size: 0.85rem;
  }
  .add :global(.btn) {
    min-height: 0;
    padding: 0.3rem 0.6rem;
    color: var(--text-secondary);
    font-size: 0.8rem;
    white-space: nowrap;
  }
  .add :global(.btn:disabled) {
    opacity: 1;
    cursor: pointer;
  }
  .add :global(.btn:hover) {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
</style>
