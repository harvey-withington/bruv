<script lang="ts">
  import { Pencil } from 'lucide-svelte'
  import { asUrlValue, urlValue } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { canOpen, withScheme } from '../../lib/url'
  import InlineEdit from '../InlineEdit.svelte'
  import type { BlockEditorProps } from './types'

  // 1.0's link block: the link (its caption, else its address) with a
  // pencil to change it; empty, "Paste a link…" to click. An address
  // typed without a scheme gets https://. The caption is 2.0's, edited
  // the same way.
  let { block, onchange }: BlockEditorProps = $props()

  type Field = 'url' | 'caption'
  let editing = $state<Field | null>(null)
  const link = $derived(asUrlValue(block.value))

  function save(field: Field, text: string): void {
    editing = null
    onchange({ value: field === 'url' ? urlValue(withScheme(text), link.caption) : urlValue(link.url, text) })
  }
</script>

{#if editing === 'url'}
  <span class="edit">
    <InlineEdit value={link.url} label={t('block.url.address')} placeholder={t('block.url.placeholder')} oncommit={(text) => save('url', text)} oncancel={() => (editing = null)} />
  </span>
{:else if editing === 'caption'}
  <span class="edit">
    <InlineEdit value={link.caption ?? ''} label={t('block.url.caption')} placeholder={t('block.url.caption_placeholder')} oncommit={(text) => save('caption', text)} oncancel={() => (editing = null)} />
  </span>
{:else if !link.url}
  <button class="empty" onclick={() => (editing = 'url')}>{t('block.url.placeholder')}</button>
{:else}
  <div class="link">
    {#if canOpen(link.url)}
      <a href={link.url} target="_blank" rel="noopener noreferrer">{link.caption || link.url}</a>
    {:else}
      <!-- Not somewhere a browser should be sent (a script, a reference): shown, never followed. -->
      <span class="unopenable">{link.caption || link.url}</span>
    {/if}
    <button class="act" title={t('block.url.edit')} aria-label={t('block.url.edit')} onclick={() => (editing = 'url')}><Pencil size={11} /></button>
    <button class="act caption" onclick={() => (editing = 'caption')}>{t(link.caption ? 'block.url.edit_caption' : 'block.url.add_caption')}</button>
  </div>
{/if}

<style>
  .link {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  a {
    min-width: 0;
    color: var(--accent-light);
    font-size: 0.85rem;
    text-decoration: none;
    word-break: break-all;
  }
  a:hover {
    text-decoration: underline;
  }
  .unopenable {
    min-width: 0;
    color: var(--text-secondary);
    font-size: 0.85rem;
    word-break: break-all;
  }
  .empty {
    display: inline-block;
    padding: 0.25rem 0;
    background: none;
    border: none;
    color: var(--text-faint);
    font-size: 0.85rem;
    cursor: text;
  }
  .empty:hover {
    color: var(--text-muted);
  }
  /* 1.0's .action-reveal--edit: shown while the link is hovered. */
  .act {
    display: flex;
    align-items: center;
    padding: 0.15rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: transparent;
    line-height: 1;
    cursor: pointer;
    transition: color var(--duration-fast), background var(--duration-fast);
  }
  .link:hover .act,
  .act:focus-visible {
    color: var(--text-muted);
  }
  .act:hover {
    background: var(--bg-elevated);
    color: var(--accent-light) !important;
  }
  .caption {
    font-size: 0.7rem;
    white-space: nowrap;
  }
  @media (pointer: coarse) {
    .act {
      color: var(--text-muted);
    }
  }
  /* 1.0's .block-url-input. */
  .edit {
    display: flex;
  }
  .edit :global(.field) {
    padding: 0.35rem 0.5rem;
    background: var(--bg-elevated);
    font-size: 0.85rem;
  }
</style>
