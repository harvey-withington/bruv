<script lang="ts">
  import { ExternalLink, Pencil } from 'lucide-svelte'
  import { asUrlValue, urlValue } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { canOpen, withScheme } from '../../lib/url'
  import InlineEdit from '../InlineEdit.svelte'
  import type { BlockEditorProps } from './types'

  // A link: where it goes, and optionally what to call it. Both are
  // edited in place; an address typed without a scheme gets https://.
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
  <InlineEdit value={link.url} label={t('block.url.address')} placeholder={t('block.url.placeholder')} oncommit={(text) => save('url', text)} oncancel={() => (editing = null)} />
{:else if editing === 'caption'}
  <InlineEdit value={link.caption ?? ''} label={t('block.url.caption')} placeholder={t('block.url.caption_placeholder')} oncommit={(text) => save('caption', text)} oncancel={() => (editing = null)} />
{:else if !link.url}
  <button class="empty" onclick={() => (editing = 'url')}>{t('block.url.placeholder')}</button>
{:else}
  <div class="link">
    {#if canOpen(link.url)}
      <a href={link.url} target="_blank" rel="noopener noreferrer"><ExternalLink size={14} />{link.caption || link.url}</a>
    {:else}
      <!-- Not somewhere a browser should be sent (a script, a reference): shown, never followed. -->
      <span class="unopenable">{link.caption || link.url}</span>
    {/if}
    <button class="icon-btn small" title={t('block.url.edit')} aria-label={t('block.url.edit')} onclick={() => (editing = 'url')}><Pencil size={14} /></button>
    <button class="caption" onclick={() => (editing = 'caption')}>{t(link.caption ? 'block.url.edit_caption' : 'block.url.add_caption')}</button>
  </div>
{/if}

<style>
  .link {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  a {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    color: var(--link);
    overflow-wrap: anywhere;
  }
  .unopenable {
    min-width: 0;
    color: var(--text-secondary);
    overflow-wrap: anywhere;
  }
  .empty,
  .caption {
    padding: var(--space-1);
    background: none;
    border: none;
    color: var(--text-faint);
    cursor: pointer;
  }
  .empty {
    font-style: italic;
    cursor: text;
  }
  .caption {
    font-size: var(--text-sm);
  }
  .empty:hover,
  .caption:hover {
    color: var(--text-primary);
  }
</style>
